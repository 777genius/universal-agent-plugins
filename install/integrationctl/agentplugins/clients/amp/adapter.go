// Package amp is the client adapter for Sourcegraph's Amp CLI. It writes
// portable Skills into ~/.config/amp/skills and MCP servers into the flat
// "amp.mcpServers" key of Amp's settings, at User scope in ~/.config/amp and
// at Project scope (MCP only) in <project>/.amp, through the shared
// ownership-aware component kernel. Amp ignores a stdio cwd, so stdio servers
// start through the managed launcher, which establishes the package cwd.
package amp

import (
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

const (
	userSkillKind  = "amp_user_skill_directory"
	userMCPKind    = "amp_user_mcp_server"
	projectMCPKind = "amp_project_mcp_server"
	// projectSkillKind is never written: Amp reads Project Skills only from
	// .agents/skills and .claude/skills, which other clients own here.
	projectSkillKind = "amp_project_skill_directory"
	configDirName    = ".amp"
	executableName   = "amp"
	// settingsFileEnv points Amp at another User settings file while Skills
	// stay in ~/.config/amp/skills (Amp CLI 0.0.1796371240).
	settingsFileEnv = "AMP_SETTINGS_FILE"
)

// Adapter implements the client contract for Amp. Planning, inspection and
// the lifecycle come from the embedded shared settings body.
type Adapter struct{ shared.SettingsClient }

// New builds the adapter. The composition root registers it in clients/all.
func New() *Adapter { return &Adapter{SettingsClient: settings} }

var (
	_ clients.Adapter               = (*Adapter)(nil)
	_ clients.HostDetector          = (*Adapter)(nil)
	_ clients.ProfileResolver       = (*Adapter)(nil)
	_ clients.NativeRegistryLayout  = (*Adapter)(nil)
	_ clients.ProjectTargetLayout   = (*Adapter)(nil)
	_ clients.PlanPrecondition      = (*Adapter)(nil)
	_ clients.PlanRefiner           = (*Adapter)(nil)
	_ clients.Projector             = (*Adapter)(nil)
	_ clients.ActiveNativeProjector = (*Adapter)(nil)
	_ clients.RegistryInspector     = (*Adapter)(nil)
	_ clients.Lifecycle             = (*Adapter)(nil)
	_ clients.ActivationPreflighter = (*Adapter)(nil)
	_ clients.AutomaticActivator    = (*Adapter)(nil)
	_ clients.ReadOnlyVerifier      = (*Adapter)(nil)
)

// ID reports the client this adapter serves.
func (*Adapter) ID() domain.ClientID { return domain.ClientAmp }

// DetectSurfaces probes the amp executable and the Amp settings directory.
// Nothing here runs the executable.
func (*Adapter) DetectSurfaces(host clients.Host) clients.Detection {
	root, err := userRoot(host)
	if err != nil {
		return clients.Detection{Err: err}
	}
	executable := host.LookPath(executableName)
	return clients.Detection{
		ConfigRoot:     root,
		ExecutablePath: executable,
		Surfaces: []domain.ClientSurface{
			host.ResolvedBinarySurface("amp_cli", executable),
			host.DirectorySurface("amp_config", root),
		},
	}
}

// userRoot is ~/.config/amp, where Amp keeps both its User settings and its
// own Skills directory. Amp reads settings from $XDG_CONFIG_HOME/amp or from
// AMP_SETTINGS_FILE but keeps reading Skills from ~/.config/amp/skills, so a
// relocated settings file would split one installation over two roots; that
// is refused instead of half-installed.
func userRoot(host clients.Host) (string, error) {
	home := filepath.Join(host.HomeDir(), ".config")
	if value := host.Env(settingsFileEnv); value != "" {
		return "", fmt.Errorf("%s moves the Amp settings away from its Skills in %s; unset it to install for Amp", settingsFileEnv, filepath.Join(home, "amp"))
	}
	if value := host.Env("XDG_CONFIG_HOME"); value != "" && filepath.Clean(value) != home {
		return "", fmt.Errorf("XDG_CONFIG_HOME moves the Amp settings away from its Skills in %s; unset it or set it to %s to install for Amp", filepath.Join(home, "amp"), home)
	}
	root := filepath.Join(home, "amp")
	if err := rootSpelling(root); err != nil {
		return "", err
	}
	canonical, err := host.CanonicalDirectory(root)
	if err != nil {
		return "", err
	}
	return canonical, rootSpelling(canonical)
}

func rootSpelling(root string) error {
	if root == "" || strings.TrimSpace(root) != root || strings.IndexFunc(root, unicode.IsControl) >= 0 ||
		!utf8.ValidString(root) || !filepath.IsAbs(root) || filepath.Clean(root) != root || filepath.Dir(root) == root {
		return fmt.Errorf("amp settings directory must be an explicit clean absolute directory")
	}
	return nil
}

// ResolveProfileRoot canonicalizes an explicit Amp settings directory.
// Ambiguous spelling is refused before aliases are followed; nothing is created.
func (*Adapter) ResolveProfileRoot(root string) (string, error) {
	if err := rootSpelling(root); err != nil {
		return "", err
	}
	canonical, err := clients.CanonicalDirectory(root, os.Lstat, filepath.EvalSymlinks)
	if err != nil {
		return "", err
	}
	return canonical, rootSpelling(canonical)
}
