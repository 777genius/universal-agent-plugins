// Package qwen is the client adapter for Qwen Code. It writes portable Skills
// into a native skills directory and MCP servers into settings.json, at User
// scope in the Qwen Code home ($QWEN_HOME, default ~/.qwen) and at Project
// scope in <project>/.qwen, through the shared ownership-aware component kernel.
package qwen

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

const (
	userSkillKind    = "qwen_user_skill_directory"
	userMCPKind      = "qwen_user_mcp_server"
	projectSkillKind = "qwen_project_skill_directory"
	projectMCPKind   = "qwen_project_mcp_server"
	// homeEnv relocates the Qwen Code home itself (not its parent), as
	// Storage.getGlobalQwenDir does in Qwen Code 0.29.3.
	homeEnv        = "QWEN_HOME"
	configDirName  = ".qwen"
	executableName = "qwen"
)

// Adapter implements the client contract for Qwen Code. Planning,
// inspection and the lifecycle come from the embedded shared settings body.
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
func (*Adapter) ID() domain.ClientID { return domain.ClientQwen }

// DetectSurfaces probes the qwen executable and the Qwen Code home.
func (*Adapter) DetectSurfaces(host clients.Host) clients.Detection {
	root, err := detectedHome(host)
	if err != nil {
		return clients.Detection{Err: err}
	}
	executable := host.LookPath(executableName)
	return clients.Detection{
		ConfigRoot:     root,
		ExecutablePath: executable,
		Surfaces: []domain.ClientSurface{
			host.ResolvedBinarySurface("qwen_cli", executable),
			host.DirectorySurface("qwen_config", root),
		},
	}
}

// detectedHome follows Qwen Code's own resolution: an absolute or ~-prefixed
// QWEN_HOME, otherwise <home>/.qwen. A relative QWEN_HOME depends on the cwd
// Qwen Code is later started from, so it is refused instead of guessed.
func detectedHome(host clients.Host) (string, error) {
	root := host.Env(homeEnv)
	switch {
	case root == "":
		root = filepath.Join(host.HomeDir(), configDirName)
	case root == "~":
		root = host.HomeDir()
	case strings.HasPrefix(root, "~/") || strings.HasPrefix(root, `~\`):
		root = filepath.Join(host.HomeDir(), root[2:])
	case !filepath.IsAbs(root):
		return "", fmt.Errorf("relative %s is not supported; set an absolute path", homeEnv)
	}
	root = filepath.Clean(root)
	if err := profileSpelling(root); err != nil {
		return "", err
	}
	canonical, err := host.CanonicalDirectory(root)
	if err != nil {
		return "", err
	}
	return canonical, profileSpelling(canonical)
}

func profileSpelling(root string) error {
	if root == "" || strings.TrimSpace(root) != root || strings.ContainsAny(root, "\x00\r\n") ||
		!utf8.ValidString(root) || !filepath.IsAbs(root) || filepath.Clean(root) != root || filepath.Dir(root) == root {
		return fmt.Errorf("qwen code home must be an explicit clean absolute directory")
	}
	return nil
}

// ResolveProfileRoot canonicalizes an explicit Qwen Code home. Ambiguous
// spelling is refused before aliases are followed; nothing is created.
func (*Adapter) ResolveProfileRoot(root string) (string, error) {
	if err := profileSpelling(root); err != nil {
		return "", err
	}
	canonical, err := clients.CanonicalDirectory(root, os.Lstat, filepath.EvalSymlinks)
	if err != nil {
		return "", err
	}
	return canonical, profileSpelling(canonical)
}
