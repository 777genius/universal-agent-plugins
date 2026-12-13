package continuedev

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// The selected directory must be the one cn and the editor extensions read,
// or owned servers land in a file Continue never opens.
func TestContinueHomeFollowsContinueGlobalDir(t *testing.T) {
	t.Parallel()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(root, "home")
	for _, tc := range []struct {
		name string
		goos string
		env  map[string]string
		want string
	}{
		{"default", "linux", nil, filepath.Join(home, ".continue")},
		{"macOS ignores XDG", "darwin", map[string]string{"XDG_CONFIG_HOME": filepath.Join(root, "xdg")}, filepath.Join(home, ".continue")},
		{"Windows profile", "windows", map[string]string{"APPDATA": filepath.Join(root, "roaming")}, filepath.Join(home, ".continue")},
		{"CONTINUE_GLOBAL_DIR wins", "linux", map[string]string{"CONTINUE_GLOBAL_DIR": filepath.Join(root, "cg")}, filepath.Join(root, "cg")},
		{"unclean CONTINUE_GLOBAL_DIR is cleaned", "darwin", map[string]string{"CONTINUE_GLOBAL_DIR": filepath.Join(root, "cg") + "/."}, filepath.Join(root, "cg")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := New().DetectSurfaces(host(home, root, tc.goos, tc.env))
			if got.Err != nil || got.ConfigRoot != tc.want || got.ExecutablePath != "" {
				t.Fatalf("config root = %q executable %q, error %v; want %q", got.ConfigRoot, got.ExecutablePath, got.Err, tc.want)
			}
		})
	}
	// Continue would resolve a relative value against its own working directory.
	if got := New().DetectSurfaces(host(home, root, "linux", map[string]string{"CONTINUE_GLOBAL_DIR": "cg"})); got.Err == nil {
		t.Fatalf("relative CONTINUE_GLOBAL_DIR selected %q", got.ConfigRoot)
	}
}

func host(home, root, goos string, env map[string]string) clients.Host {
	return clients.NewHost(clients.HostProbes{
		HomeDir: home, WorkingDir: root, GOOS: goos, Environment: env,
		Lstat: os.Lstat, EvalSymlinks: filepath.EvalSymlinks,
		LookPath: func(string) (string, error) { return filepath.Join(root, "bin", "cn"), nil },
	})
}

// cn uses its default configuration until config.yaml exists, and Continue
// requires its own name and version in that file, so MCP servers wait for
// Continue to create it; Skills alone never touch it.
func TestContinuePreflightRequiresTheConfigContinueCreated(t *testing.T) {
	t.Parallel()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	adapter := New()
	skill := domain.ComponentDecision{Kind: domain.ComponentSkill, Name: "review", Support: domain.SupportNative}
	server := domain.ComponentDecision{Kind: domain.ComponentMCPServer, Name: "docs", Support: domain.SupportNative}
	plan := domain.DeliveryPlan{ClientID: domain.ClientContinue, Scope: domain.ScopeUser, NativeRegistryRoot: root}
	layout, err := adapter.Layout(plan, "")
	if err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(root, configFile)
	if layout.ConfigPaths.JSON != config || layout.SkillsRoot != filepath.Join(root, "skills") {
		t.Fatalf("layout = %+v", layout)
	}
	plan.Components = []domain.ComponentDecision{skill}
	if err := requireConfig(layout, plan); err != nil {
		t.Fatalf("Skills alone need no config.yaml: %v", err)
	}
	plan.Components = append(plan.Components, server)
	if err := requireConfig(layout, plan); err == nil || !strings.Contains(err.Error(), "has not created") {
		t.Fatalf("missing config.yaml accepted an MCP server: %v", err)
	}
	if err := os.WriteFile(config, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := requireConfig(layout, plan); err == nil {
		t.Fatal("empty config.yaml accepted an MCP server")
	}
	if err := os.WriteFile(config, []byte("name: Local Config\nversion: 1.0.0\nschema: v1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := requireConfig(layout, plan); err != nil {
		t.Fatalf("config.yaml written by Continue refused: %v", err)
	}
}
