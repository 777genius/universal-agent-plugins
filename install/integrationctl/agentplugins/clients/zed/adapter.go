// Package zed installs MCP servers for the Zed editor. They are
// ownership-checked context_servers entries in Zed's User settings.json, which
// keeps every foreign setting, comment and trailing comma. A stdio server
// starts through the managed launcher, because Zed has no working directory
// field. Zed reads Skills only from the shared ~/.agents/skills, so this
// adapter delivers none.
package zed

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// reloadAction is both the plan notice and the completed-activation step.
const reloadAction = "Zed reloads settings.json while running and starts the installed MCP servers; " +
	"check Agent settings, MCP Servers: a green dot means the server is active"

type Adapter struct{}

func New() *Adapter                  { return &Adapter{} }
func (*Adapter) ID() domain.ClientID { return domain.ClientZed }

var (
	_ clients.Adapter                 = (*Adapter)(nil)
	_ clients.HostDetector            = (*Adapter)(nil)
	_ clients.ProfileResolver         = (*Adapter)(nil)
	_ clients.ProfileBindingValidator = (*Adapter)(nil)
	_ clients.PlanRefiner             = (*Adapter)(nil)
)

// DetectSurfaces selects Zed by its config directory. A `zed` executable on
// PATH proves nothing: the ZFS event daemon has the same name, the macOS app
// does not install the CLI by default, and nothing here runs it.
func (*Adapter) DetectSurfaces(host clients.Host) clients.Detection {
	root := configRoot(host)
	if !cleanRoot(root) {
		return clients.Detection{Err: fmt.Errorf("zed config directory must be a clean absolute path")}
	}
	canonical, err := host.CanonicalDirectory(root)
	if err != nil {
		return clients.Detection{Err: err}
	}
	return clients.Detection{
		ConfigRoot: canonical,
		Surfaces:   []domain.ClientSurface{host.DirectorySurface("zed_config", canonical)},
	}
}

// configRoot mirrors paths::config_dir in Zed 1.31: %APPDATA%\Zed on Windows,
// $XDG_CONFIG_HOME/zed (default ~/.config/zed) on Linux, and always
// ~/.config/zed on macOS. Flatpak Zed reads FLATPAK_XDG_CONFIG_HOME first;
// that is not handled here. A --user-data-dir run keeps its settings
// elsewhere; that directory is selected as an explicit profile root.
func configRoot(host clients.Host) string {
	switch host.GOOS() {
	case "windows":
		appData := host.Env("APPDATA")
		if !filepath.IsAbs(appData) {
			appData = filepath.Join(host.HomeDir(), "AppData", "Roaming")
		}
		return filepath.Join(appData, "Zed")
	case "darwin":
		return filepath.Join(host.HomeDir(), ".config", "zed")
	}
	if root := host.Env("XDG_CONFIG_HOME"); filepath.IsAbs(root) {
		return filepath.Join(root, "zed")
	}
	return filepath.Join(host.HomeDir(), ".config", "zed")
}

func cleanRoot(path string) bool {
	return path != "" && filepath.IsAbs(path) && filepath.Clean(path) == path &&
		filepath.Dir(path) != path && strings.TrimSpace(path) == path &&
		utf8.ValidString(path) && strings.IndexFunc(path, unicode.IsControl) < 0
}

func (*Adapter) ResolveProfileRoot(root string) (string, error) {
	if !cleanRoot(root) {
		return "", fmt.Errorf("zed profile root is not a clean absolute directory")
	}
	canonical, err := clients.CanonicalDirectory(root, os.Lstat, filepath.EvalSymlinks)
	if err != nil {
		return "", err
	}
	if !cleanRoot(canonical) {
		return "", fmt.Errorf("zed canonical profile root is invalid")
	}
	return canonical, nil
}

// ValidateBindingProfile refuses a recorded binding that names another client,
// another config directory, a Project scope or an object Zed would not read.
func (adapter *Adapter) ValidateBindingProfile(root string, binding domain.ClientBinding) error {
	if binding.ClientID != string(domain.ClientZed) || domain.InstallScope(binding.Scope) != domain.ScopeUser {
		return fmt.Errorf("zed binding has a different client or scope")
	}
	selected, err := adapter.ResolveProfileRoot(root)
	if err != nil {
		return err
	}
	if selected != root || binding.NativeProfileRoot != root {
		return fmt.Errorf("zed binding has no exact native profile proof")
	}
	for _, item := range binding.NativeObjects {
		switch item.Kind {
		case managedPackageKind:
		case mcpKind:
			if item.Path != filepath.Join(root, settingsFile) {
				return fmt.Errorf("zed binding owns a path outside the selected config directory")
			}
		default:
			return fmt.Errorf("zed binding contains foreign native ownership")
		}
	}
	return nil
}

func (*Adapter) RefinePlan(ctx context.Context, _ clients.PlanInput, plan *domain.DeliveryPlan) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if plan.Status == domain.PlanUnsupported {
		return nil
	}
	if !cleanRoot(plan.NativeRegistryRoot) {
		return fmt.Errorf("zed config directory is unavailable")
	}
	onlyMCP := shared.OnlyNativeComponents(plan.Components) && !shared.ComponentKindPresent(plan.Components, domain.ComponentSkill)
	shared.PromoteNativeReady(plan, plan.NativeRegistryRoot, onlyMCP)
	plan.Activation = domain.ActivationPrepared
	plan.UserActions = shared.AppendUnique(plan.UserActions, reloadAction)
	return nil
}
