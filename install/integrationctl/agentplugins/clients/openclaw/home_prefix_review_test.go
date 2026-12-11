package openclaw

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
)

func TestWindowsHomePrefixesFollowSelectedHome(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(root, "home")
	for _, tc := range []struct {
		env  map[string]string
		want string
	}{
		{map[string]string{"OPENCLAW_STATE_DIR": "~\\state"}, filepath.Join(home, "state")},
		{map[string]string{"OPENCLAW_HOME": "~\\profile"}, filepath.Join(home, "profile", ".openclaw")},
		{map[string]string{"OPENCLAW_CONFIG_PATH": "~\\openclaw.json"}, home},
	} {
		h := clients.NewHost(clients.HostProbes{HomeDir: home, WorkingDir: root, GOOS: "windows", Environment: tc.env, Lstat: os.Lstat, EvalSymlinks: filepath.EvalSymlinks})
		got := New().DetectSurfaces(h)
		if got.Err != nil || got.ConfigRoot != tc.want {
			t.Fatalf("%v: got %q %v want %q", tc.env, got.ConfigRoot, got.Err, tc.want)
		}
	}
	h := clients.NewHost(clients.HostProbes{HomeDir: home, WorkingDir: root, GOOS: "windows", Environment: map[string]string{"OPENCLAW_STATE_DIR": "state"}, Lstat: os.Lstat, EvalSymlinks: filepath.EvalSymlinks})
	if got := New().DetectSurfaces(h); got.Err == nil {
		t.Fatal("relative override accepted")
	}
}
