package openclaw

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
)

// The selected directory must be the one OpenClaw reads its config and
// managed Skills from, or owned entries land where OpenClaw never looks.
func TestOpenClawConfigDirectoryFollowsOpenClaw(t *testing.T) {
	t.Parallel()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	home, alt := filepath.Join(root, "home"), filepath.Join(root, "alt")
	for _, tc := range []struct {
		name string
		env  map[string]string
		want string
	}{
		{"default", nil, filepath.Join(home, ".openclaw")},
		{"named profile", map[string]string{"OPENCLAW_PROFILE": "work"}, filepath.Join(home, ".openclaw-work")},
		{"default profile name", map[string]string{"OPENCLAW_PROFILE": "Default"}, filepath.Join(home, ".openclaw")},
		{"invalid profile is ignored", map[string]string{"OPENCLAW_PROFILE": "../x"}, filepath.Join(home, ".openclaw")},
		{"OPENCLAW_HOME", map[string]string{"OPENCLAW_HOME": alt, "OPENCLAW_PROFILE": "work"}, filepath.Join(alt, ".openclaw-work")},
		{"OPENCLAW_HOME null is unset", map[string]string{"OPENCLAW_HOME": "null"}, filepath.Join(home, ".openclaw")},
		{"state dir wins", map[string]string{"OPENCLAW_STATE_DIR": filepath.Join(alt, "state"), "OPENCLAW_PROFILE": "work"}, filepath.Join(alt, "state")},
		{"state dir tilde uses OPENCLAW_HOME", map[string]string{"OPENCLAW_HOME": alt, "OPENCLAW_STATE_DIR": "~/s"}, filepath.Join(alt, "s")},
		{"config path directory", map[string]string{"OPENCLAW_CONFIG_PATH": filepath.Join(alt, "cfg", "openclaw.json")}, filepath.Join(alt, "cfg")},
		{"matching state dir and config path", map[string]string{"OPENCLAW_STATE_DIR": alt, "OPENCLAW_CONFIG_PATH": filepath.Join(alt, "openclaw.json")}, alt},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := New().DetectSurfaces(host(home, root, tc.env))
			if got.Err != nil || got.ConfigRoot != tc.want || got.ExecutablePath != filepath.Join(root, "bin", "openclaw") {
				t.Fatalf("config root = %q executable %q, error %v; want %q", got.ConfigRoot, got.ExecutablePath, got.Err, tc.want)
			}
		})
	}
	for name, env := range map[string]map[string]string{
		"config elsewhere":        {"OPENCLAW_STATE_DIR": alt, "OPENCLAW_CONFIG_PATH": filepath.Join(root, "other", "openclaw.json")},
		"config named otherwise":  {"OPENCLAW_CONFIG_PATH": filepath.Join(alt, "config.json5")},
		"relative state dir":      {"OPENCLAW_STATE_DIR": "state"},
		"read-only config":        {"OPENCLAW_CONFIG_READONLY": "1"},
		"Nix-managed config":      {"OPENCLAW_NIX_MODE": "1"},
		"relative OPENCLAW_HOME":  {"OPENCLAW_HOME": "svc"},
		"filesystem root as home": {"OPENCLAW_STATE_DIR": "/"},
	} {
		if got := New().DetectSurfaces(host(home, root, env)); got.Err == nil {
			t.Fatalf("%s selected %q", name, got.ConfigRoot)
		}
	}
}

func host(home, root string, env map[string]string) clients.Host {
	return clients.NewHost(clients.HostProbes{
		HomeDir: home, WorkingDir: root, GOOS: "linux", Environment: env,
		Lstat: os.Lstat, EvalSymlinks: filepath.EvalSymlinks,
		LookPath: func(string) (string, error) { return filepath.Join(root, "bin", "openclaw"), nil },
	})
}
