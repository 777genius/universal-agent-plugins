package goose

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// The selected directory must be the one Goose 1.61 itself reads, or owned
// extensions land in a file Goose never opens.
func TestGooseConfigDirectoryFollowsGoosePaths(t *testing.T) {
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
		{"default", "linux", nil, filepath.Join(home, ".config", "goose")},
		{"macOS uses XDG too", "darwin", nil, filepath.Join(home, ".config", "goose")},
		{"absolute XDG_CONFIG_HOME", "darwin", map[string]string{"XDG_CONFIG_HOME": filepath.Join(root, "xdg")}, filepath.Join(root, "xdg", "goose")},
		{"relative XDG_CONFIG_HOME is ignored", "linux", map[string]string{"XDG_CONFIG_HOME": "xdg"}, filepath.Join(home, ".config", "goose")},
		{"Windows APPDATA", "windows", map[string]string{"APPDATA": filepath.Join(root, "roaming")}, filepath.Join(root, "roaming", "Block", "goose", "config")},
		{"Windows without APPDATA", "windows", nil, filepath.Join(home, "AppData", "Roaming", "Block", "goose", "config")},
		{"GOOSE_PATH_ROOT wins", "windows", map[string]string{"GOOSE_PATH_ROOT": filepath.Join(root, "gpr"), "APPDATA": root}, filepath.Join(root, "gpr", "config")},
		{"relative GOOSE_PATH_ROOT is ignored", "linux", map[string]string{"GOOSE_PATH_ROOT": "gpr"}, filepath.Join(home, ".config", "goose")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			host := clients.NewHost(clients.HostProbes{
				HomeDir: home, WorkingDir: root, GOOS: tc.goos, Environment: tc.env,
				Lstat: os.Lstat, EvalSymlinks: filepath.EvalSymlinks,
				// The pressly/goose migration tool shares the executable name.
				LookPath: func(string) (string, error) { return filepath.Join(root, "bin", "goose"), nil },
			})
			got := New().DetectSurfaces(host)
			if got.Err != nil || got.ConfigRoot != tc.want || got.ExecutablePath != "" {
				t.Fatalf("config root = %q executable %q, error %v; want %q", got.ConfigRoot, got.ExecutablePath, got.Err, tc.want)
			}
			for _, surface := range got.Surfaces {
				if surface.Detected {
					t.Fatalf("a goose executable without a config directory selected Goose: %+v", surface)
				}
			}
		})
	}
}

func TestGooseBindingRefusesForeignAuthority(t *testing.T) {
	t.Parallel()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	binding := func(objects ...domain.NativeObjectOwnership) domain.ClientBinding {
		return domain.ClientBinding{ClientID: string(domain.ClientGoose), Scope: string(domain.ScopeUser), NativeProfileRoot: root, NativeObjects: objects}
	}
	skill := domain.NativeObjectOwnership{Kind: skillKind, LogicalName: "review", Path: filepath.Join(root, "skills", "review")}
	extension := domain.NativeObjectOwnership{Kind: mcpKind, LogicalName: "docs", Path: filepath.Join(root, configFile)}
	if err := New().ValidateBindingProfile(root, binding(skill, extension)); err != nil {
		t.Fatalf("exact binding refused: %v", err)
	}
	project := binding(skill)
	project.Scope = string(domain.ScopeProject)
	other := binding(skill)
	other.NativeProfileRoot = filepath.Join(root, "other")
	for name, refused := range map[string]domain.ClientBinding{
		"project scope":       project,
		"other profile":       other,
		"foreign kind":        binding(domain.NativeObjectOwnership{Kind: "hermes_user_skill", LogicalName: "review", Path: skill.Path}),
		"skill elsewhere":     binding(domain.NativeObjectOwnership{Kind: skillKind, LogicalName: "review", Path: filepath.Join(root, "review")}),
		"nested skill name":   binding(domain.NativeObjectOwnership{Kind: skillKind, LogicalName: "a/b", Path: filepath.Join(root, "skills", "a", "b")}),
		"extension elsewhere": binding(domain.NativeObjectOwnership{Kind: mcpKind, LogicalName: "docs", Path: filepath.Join(root, "custom.yaml")}),
	} {
		if err := New().ValidateBindingProfile(root, refused); err == nil {
			t.Fatalf("%s: foreign binding accepted", name)
		}
	}
}
