// Package goose installs User Skills and MCP extensions for Block's Goose.
// Extensions are ownership-checked entries in Goose's config.yaml that keep
// every foreign setting, comment and order; Skills live in the config
// directory, which Goose reads only for itself.
package goose

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/pathpolicy"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

type Adapter struct{}

func New() *Adapter                  { return &Adapter{} }
func (*Adapter) ID() domain.ClientID { return domain.ClientGoose }

var (
	_ clients.Adapter                 = (*Adapter)(nil)
	_ clients.HostDetector            = (*Adapter)(nil)
	_ clients.ProfileResolver         = (*Adapter)(nil)
	_ clients.ProfileBindingValidator = (*Adapter)(nil)
	_ clients.PlanQualifier           = (*Adapter)(nil)
	_ clients.PlanRefiner             = (*Adapter)(nil)
)

// DetectSurfaces selects Goose by the config directory its CLI and Desktop
// share. A `goose` executable on PATH proves nothing: the same name belongs to
// an unrelated database migration tool, and nothing here runs it.
func (*Adapter) DetectSurfaces(host clients.Host) clients.Detection {
	root := configRoot(host)
	if !cleanRoot(root) {
		return clients.Detection{Err: fmt.Errorf("goose config directory must be a clean absolute path")}
	}
	canonical, err := host.CanonicalDirectory(root)
	if err != nil {
		return clients.Detection{Err: err}
	}
	return clients.Detection{
		ConfigRoot: canonical,
		Surfaces:   []domain.ClientSurface{host.DirectorySurface("goose_config", canonical)},
	}
}

// configRoot mirrors Goose's Paths::config_dir: an absolute GOOSE_PATH_ROOT
// wins, then the etcetera app strategy for author "Block" and app "goose".
func configRoot(host clients.Host) string {
	if root := host.Env("GOOSE_PATH_ROOT"); filepath.IsAbs(root) {
		return filepath.Join(root, "config")
	}
	if host.GOOS() == "windows" {
		appData := host.Env("APPDATA")
		if !filepath.IsAbs(appData) {
			appData = filepath.Join(host.HomeDir(), "AppData", "Roaming")
		}
		return filepath.Join(appData, "Block", "goose", "config")
	}
	if root := host.Env("XDG_CONFIG_HOME"); filepath.IsAbs(root) {
		return filepath.Join(root, "goose")
	}
	return filepath.Join(host.HomeDir(), ".config", "goose")
}

func cleanRoot(path string) bool {
	return path != "" && filepath.IsAbs(path) && filepath.Clean(path) == path &&
		filepath.Dir(path) != path && strings.TrimSpace(path) == path &&
		utf8.ValidString(path) && strings.IndexFunc(path, unicode.IsControl) < 0
}

func (*Adapter) ResolveProfileRoot(root string) (string, error) {
	if !cleanRoot(root) {
		return "", fmt.Errorf("goose profile root is not a clean absolute directory")
	}
	canonical, err := clients.CanonicalDirectory(root, os.Lstat, filepath.EvalSymlinks)
	if err != nil {
		return "", err
	}
	if !cleanRoot(canonical) {
		return "", fmt.Errorf("goose canonical profile root is invalid")
	}
	return canonical, nil
}

// ValidateBindingProfile refuses a recorded binding that names another client,
// another config directory, a Project scope or a path Goose would not read.
func (adapter *Adapter) ValidateBindingProfile(root string, binding domain.ClientBinding) error {
	if binding.ClientID != string(domain.ClientGoose) || domain.InstallScope(binding.Scope) != domain.ScopeUser {
		return fmt.Errorf("goose binding has a different client or scope")
	}
	selected, err := adapter.ResolveProfileRoot(root)
	if err != nil {
		return err
	}
	if selected != root || binding.NativeProfileRoot != root {
		return fmt.Errorf("goose binding has no exact native profile proof")
	}
	for _, item := range binding.NativeObjects {
		var expected string
		switch item.Kind {
		case "managed_package_directory":
			continue
		case skillKind:
			if err := pathpolicy.ValidateLeafID(item.LogicalName); err != nil {
				return err
			}
			expected = filepath.Join(root, "skills", item.LogicalName)
		case mcpKind:
			expected = filepath.Join(root, configFile)
		default:
			return fmt.Errorf("goose binding contains foreign native ownership")
		}
		if item.Path != expected {
			return fmt.Errorf("goose binding owns a path outside the selected config directory")
		}
	}
	return nil
}

// QualifyPlan refuses a package whose other components would silently be
// dropped; SSE servers arrive here unsupported because Goose no longer loads
// them.
func (*Adapter) QualifyPlan(_ clients.PlanInput, plan *domain.DeliveryPlan) error {
	if plan.Status == domain.PlanUnsupported {
		return nil
	}
	for _, component := range plan.Components {
		native := component.Kind == domain.ComponentSkill || component.Kind == domain.ComponentMCPServer
		if !native || component.Support == domain.SupportUnsupported {
			plan.Status = domain.PlanUnsupported
			plan.Warnings = shared.AppendUnique(plan.Warnings, "Goose takes User Skills and stdio or streamable HTTP MCP extensions; other package components cannot be redirected or discarded")
			return nil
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
		return fmt.Errorf("goose config directory is unavailable")
	}
	shared.PromoteNativeReady(plan, plan.NativeRegistryRoot, shared.OnlyNativeComponents(plan.Components))
	plan.Activation = domain.ActivationPrepared
	plan.UserActions = shared.AppendUnique(plan.UserActions, "Start a new Goose session to load the installed extensions and Skills; running sessions keep what they started with")
	return nil
}
