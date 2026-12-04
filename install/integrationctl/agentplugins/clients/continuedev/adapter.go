// Package continuedev installs User Skills and MCP servers for Continue: the
// cn CLI and the VS Code and JetBrains extensions share one home directory.
// MCP servers are ownership-checked items of the mcpServers list in its
// config.yaml that keep every foreign setting, comment and order; Skills live
// in its skills directory. The package is not named continue, a Go keyword.
package continuedev

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

const (
	skillKind  = "continue_user_skill"
	mcpKind    = "continue_user_mcp"
	configFile = "config.yaml"
	// globalDirEnv relocates the Continue home itself, as getContinueGlobalPath
	// (core/util/paths.ts) and env.continueHome (cn 1.5.47) do.
	globalDirEnv = "CONTINUE_GLOBAL_DIR"
	nextSession  = "Start a new cn session, or reload Continue in your editor, to "
)

// Adapter is the shared User config directory contract plus Continue
// detection and its config.yaml precondition.
type Adapter struct{ shared.UserConfigDirectory }

func New() *Adapter {
	return &Adapter{UserConfigDirectory: shared.UserConfigDirectory{
		Client: domain.ClientContinue, SkillKind: skillKind, MCPKind: mcpKind,
		ConfigFile: configFile, Codec: nativeconfig.CodecContinue, Preflight: requireConfig,
		Text: shared.UserConfigDirectoryText{
			Name:              "Continue",
			Unsupported:       "Continue takes User Skills and stdio, streamable HTTP or SSE MCP servers; other package components cannot be redirected or discarded",
			PlanAction:        nextSession + "load the installed MCP servers and Skills; running sessions keep what they started with",
			UnavailableAction: "Select automatic installation for owned Continue MCP servers and Skills",
			RepairAction:      "Repair UAP-managed Continue MCP servers and Skills",
			RetryAction:       "Retry the Continue installation after restoring ownership",
			CompletedAction:   nextSession + "load the installed MCP servers and Skills",
			RemovalNotice:     "Only exact-owned Continue MCP servers and Skills will be removed; foreign config.yaml settings remain unchanged",
			RemovedAction:     nextSession + "stop using the removed MCP servers and Skills",
		},
	}}
}

func (*Adapter) ID() domain.ClientID { return domain.ClientContinue }

var (
	_ clients.Adapter                 = (*Adapter)(nil)
	_ clients.HostDetector            = (*Adapter)(nil)
	_ clients.ProfileResolver         = (*Adapter)(nil)
	_ clients.ProfileBindingValidator = (*Adapter)(nil)
	_ clients.PlanQualifier           = (*Adapter)(nil)
	_ clients.PlanRefiner             = (*Adapter)(nil)
	_ clients.Projector               = (*Adapter)(nil)
	_ clients.ActiveNativeProjector   = (*Adapter)(nil)
	_ clients.ReadOnlyVerifier        = (*Adapter)(nil)
	_ clients.Lifecycle               = (*Adapter)(nil)
	_ clients.AutomaticActivator      = (*Adapter)(nil)
	_ clients.ActivationPreflighter   = (*Adapter)(nil)
	_ clients.RegistryInspector       = (*Adapter)(nil)
)

// DetectSurfaces selects Continue by its home directory, which the CLI and
// the editor extensions create on first start. A `cn` executable is not
// probed: the name is short and generic, and nothing here runs it.
func (*Adapter) DetectSurfaces(host clients.Host) clients.Detection {
	root, err := homeDirectory(host)
	if err != nil {
		return clients.Detection{Err: err}
	}
	canonical, err := host.CanonicalDirectory(root)
	if err != nil {
		return clients.Detection{Err: err}
	}
	return clients.Detection{
		ConfigRoot: canonical,
		Surfaces:   []domain.ClientSurface{host.DirectorySurface("continue_config", canonical)},
	}
}

// homeDirectory mirrors Continue: a set CONTINUE_GLOBAL_DIR wins, otherwise
// <home>/.continue (%USERPROFILE%\.continue on Windows). Continue resolves a
// relative value against the directory it is later started from, so a
// relative value is refused instead of guessed.
func homeDirectory(host clients.Host) (string, error) {
	root := host.Env(globalDirEnv)
	if root == "" {
		root = filepath.Join(host.HomeDir(), ".continue")
	} else if !filepath.IsAbs(root) {
		return "", fmt.Errorf("relative %s is not supported; set an absolute path", globalDirEnv)
	}
	root = filepath.Clean(root)
	if !shared.CleanUserConfigRoot(root) {
		return "", errors.New("continue home directory must be a clean absolute path")
	}
	return root, nil
}

// requireConfig refuses MCP servers until Continue has written config.yaml
// itself. The file needs Continue's own name and version, and cn switches
// from its default configuration to a local file as soon as one exists, so
// the installer must not create it.
func requireConfig(layout shared.ProjectComponents, plan domain.DeliveryPlan) error {
	if !shared.HasSupportedMCP(plan.Components) {
		return nil
	}
	info, err := os.Lstat(layout.ConfigPaths.JSON)
	if os.IsNotExist(err) || (err == nil && info.Mode().IsRegular() && info.Size() == 0) {
		return fmt.Errorf("continue has not created %s yet; start cn or open Continue in your editor once, then retry", layout.ConfigPaths.JSON)
	}
	return err
}
