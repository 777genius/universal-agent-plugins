// Package goose installs User Skills and MCP extensions for Block's Goose.
// Extensions are ownership-checked entries in Goose's config.yaml that keep
// every foreign setting, comment and order; Skills live in the config
// directory, which Goose reads only for itself.
package goose

import (
	"fmt"
	"path/filepath"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

const (
	skillKind  = "goose_user_skill"
	mcpKind    = "goose_user_mcp"
	configFile = "config.yaml"
)

// Adapter is the shared User config directory contract plus Goose detection.
type Adapter struct{ shared.UserConfigDirectory }

func New() *Adapter {
	return &Adapter{UserConfigDirectory: shared.UserConfigDirectory{
		Client: domain.ClientGoose, SkillKind: skillKind, MCPKind: mcpKind,
		ConfigFile: configFile, Codec: nativeconfig.CodecGoose,
		Text: shared.UserConfigDirectoryText{
			Name: "Goose",
			// SSE servers arrive unsupported because Goose no longer loads them.
			Unsupported:       "Goose takes User Skills and stdio or streamable HTTP MCP extensions; other package components cannot be redirected or discarded",
			PlanAction:        "Start a new Goose session to load the installed extensions and Skills; running sessions keep what they started with",
			UnavailableAction: "Select automatic installation for owned Goose extensions and Skills",
			RepairAction:      "Repair UAP-managed Goose extensions and Skills",
			RetryAction:       "Retry the Goose installation after restoring ownership",
			CompletedAction:   "Start a new Goose session to load the installed extensions and Skills",
			RemovalNotice:     "Only exact-owned Goose extensions and Skills will be removed; foreign config.yaml settings remain unchanged",
			RemovedAction:     "Start a new Goose session to stop using the removed extensions and Skills",
		},
	}}
}

func (*Adapter) ID() domain.ClientID { return domain.ClientGoose }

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

// DetectSurfaces selects Goose by the config directory its CLI and Desktop
// share. A `goose` executable on PATH proves nothing: the same name belongs to
// an unrelated database migration tool, and nothing here runs it.
func (*Adapter) DetectSurfaces(host clients.Host) clients.Detection {
	root := configRoot(host)
	if !shared.CleanUserConfigRoot(root) {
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
