// Package openclaw installs User Skills and MCP servers for OpenClaw, the
// personal assistant CLI formerly called Clawdbot and Moltbot. MCP servers are
// ownership-checked entries of mcp.servers in openclaw.json that keep every
// foreign setting and comment; Skills live in the skills directory beside it,
// which OpenClaw loads as its managed Skills. There is no Project scope.
package openclaw

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

const (
	skillKind      = "openclaw_user_skill"
	mcpKind        = "openclaw_user_mcp"
	configFile     = "openclaw.json"
	executableName = "openclaw"
	nextSession    = "Start a new OpenClaw session to "
)

// profileName is OpenClaw's PROFILE_NAME_RE (src/cli/profile-utils.ts); a name
// that does not match is ignored by OpenClaw and therefore here.
var profileName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)

// Adapter is the shared User config directory contract plus OpenClaw
// detection.
type Adapter struct{ shared.UserConfigDirectory }

func New() *Adapter {
	return &Adapter{UserConfigDirectory: shared.UserConfigDirectory{
		Client: domain.ClientOpenClaw, SkillKind: skillKind, MCPKind: mcpKind,
		ConfigFile: configFile, Codec: nativeconfig.CodecOpenClaw,
		Text: shared.UserConfigDirectoryText{
			Name:              "OpenClaw",
			Unsupported:       "OpenClaw takes User Skills and stdio, streamable HTTP or SSE MCP servers; other package components cannot be redirected or discarded",
			PlanAction:        nextSession + "load the installed MCP servers and Skills; running sessions keep the Skills they started with",
			UnavailableAction: "Select automatic installation for owned OpenClaw MCP servers and Skills",
			RepairAction:      "Repair UAP-managed OpenClaw MCP servers and Skills",
			RetryAction:       "Retry the OpenClaw installation after restoring ownership",
			CompletedAction:   nextSession + "load the installed MCP servers and Skills",
			RemovalNotice:     "Only exact-owned OpenClaw MCP servers and Skills will be removed; foreign openclaw.json settings remain unchanged",
			RemovedAction:     nextSession + "stop using the removed MCP servers and Skills",
		},
	}}
}

func (*Adapter) ID() domain.ClientID { return domain.ClientOpenClaw }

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

// DetectSurfaces probes the openclaw executable and the OpenClaw config
// directory. Nothing here runs the executable.
func (*Adapter) DetectSurfaces(host clients.Host) clients.Detection {
	root, err := configDirectory(host)
	if err != nil {
		return clients.Detection{Err: err}
	}
	canonical, err := host.CanonicalDirectory(root)
	if err != nil {
		return clients.Detection{Err: err}
	}
	executable := host.LookPath(executableName)
	return clients.Detection{
		ConfigRoot: canonical, ExecutablePath: executable,
		Surfaces: []domain.ClientSurface{
			host.ResolvedBinarySurface("openclaw_cli", executable),
			host.DirectorySurface("openclaw_config", canonical),
		},
	}
}

// configDirectory mirrors resolveConfigDir of OpenClaw 2026.12.2
// (src/infra/config-dir.ts, src/config/state-dir.ts), where its managed Skills
// live: OPENCLAW_STATE_DIR, else the directory of OPENCLAW_CONFIG_PATH, else
// <home>/.openclaw-<profile> for a named OPENCLAW_PROFILE, else <home>/.openclaw,
// with home taken from OPENCLAW_HOME before the user's home. A config file
// anywhere but openclaw.json in that directory, a relative path and a
// read-only config are refused instead of half-installed.
func configDirectory(host clients.Host) (string, error) {
	for _, name := range []string{"OPENCLAW_CONFIG_READONLY", "OPENCLAW_NIX_MODE"} {
		if host.Env(name) == "1" {
			return "", fmt.Errorf("%s=1 makes openclaw.json immutable for OpenClaw; change it in its source instead of installing for OpenClaw", name)
		}
	}
	home, err := openClawHome(host)
	if err != nil {
		return "", err
	}
	state, err := explicitPath(host, "OPENCLAW_STATE_DIR", home)
	if err != nil {
		return "", err
	}
	config, err := explicitPath(host, "OPENCLAW_CONFIG_PATH", home)
	if err != nil {
		return "", err
	}
	root := state
	switch {
	case root == "" && config != "":
		root = filepath.Dir(config)
	case root == "":
		root = filepath.Join(home, ".openclaw"+profileSuffix(host.Env("OPENCLAW_PROFILE")))
	}
	if config != "" && config != filepath.Join(root, configFile) {
		return "", fmt.Errorf("OPENCLAW_CONFIG_PATH moves the OpenClaw config away from %s, where its managed Skills live; unset it to install for OpenClaw", filepath.Join(root, configFile))
	}
	if !shared.CleanUserConfigRoot(root) {
		return "", errors.New("openclaw config directory must be a clean absolute path")
	}
	return root, nil
}

// openClawHome is OPENCLAW_HOME, whose leading ~ is the user's home, or the
// user's home. OpenClaw treats blank, "undefined" and "null" as unset.
func openClawHome(host clients.Host) (string, error) {
	value := strings.TrimSpace(host.Env("OPENCLAW_HOME"))
	if value == "" || value == "undefined" || value == "null" {
		return host.HomeDir(), nil
	}
	return absolute("OPENCLAW_HOME", expandHome(value, host.HomeDir(), host.GOOS()))
}

func explicitPath(host clients.Host, name, home string) (string, error) {
	value := strings.TrimSpace(host.Env(name))
	if value == "" {
		return "", nil
	}
	return absolute(name, expandHome(value, home, host.GOOS()))
}

func expandHome(value, home, goos string) string {
	if value == "~" {
		return home
	}
	if goos == "windows" && strings.HasPrefix(value, "~\\") {
		return filepath.Join(home, value[2:])
	}
	if rest, ok := strings.CutPrefix(value, "~/"); ok {
		return filepath.Join(home, rest)
	}
	return value
}

// absolute refuses a relative path: OpenClaw resolves it against the
// directory it is later started from, which is not known here.
func absolute(name, value string) (string, error) {
	if !filepath.IsAbs(value) {
		return "", fmt.Errorf("relative %s is not supported; set an absolute path", name)
	}
	return filepath.Clean(value), nil
}

// profileSuffix follows normalizeProfileName: blank, "default" and invalid
// names select the default directory.
func profileSuffix(value string) string {
	name := strings.TrimSpace(value)
	if name == "" || strings.EqualFold(name, "default") || !profileName.MatchString(name) {
		return ""
	}
	return "-" + name
}
