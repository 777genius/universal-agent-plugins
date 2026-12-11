package zed

import (
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/managedstdio"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/pathcontract"
)

// Zed's own initial settings.json: comments and trailing commas. The foreign
// context server and every other byte are user-owned.
const foreignSettings = `// Zed settings
//
// For information on how to configure Zed, see the Zed
// documentation: https://zed.dev/docs/configuring-zed
{
  "ui_font_size": 16,
  "context_servers": {
    "foreign": {"command": "keep", "args": ["&&", "<x>"]},
  },
  "theme": {
    "mode": "system",
    "light": "One Light",
    "dark": "One Dark",
  },
}
`

type fixture struct {
	config, active, data string
	env                  clients.Env
	envelope             domain.PackageEnvelope
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	f := fixture{config: filepath.Join(root, "home", ".config", "zed"), active: filepath.Join(root, "managed", "clients", "zed", "demo-0123456789ab"),
		data: filepath.Join(root, "data"), env: clients.Env{NativeConfig: nativeconfig.New()}}
	for _, dir := range []string{f.config, f.active, f.data} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	f.envelope = domain.PackageEnvelope{
		Manifest: domain.PluginManifest{Name: "demo", Version: "1.0.0"},
		MCP: domain.MCPComponent{Present: true, Enabled: true, Servers: map[string]domain.MCPServer{
			"local": {Name: "local", Type: "stdio", Decoded: map[string]any{"type": "stdio", "command": "node",
				"args": []any{"${PLUGIN_ROOT}/server.js"}, "env": map[string]any{"MODE": "test"}}},
			"remote": {Name: "remote", Type: "streamable-http", Decoded: map[string]any{"type": "streamable-http",
				"url": "https://example.test/mcp", "headers": map[string]any{"X-Team": "docs"}}},
		}},
	}
	return f
}

func (f fixture) plan() domain.DeliveryPlan {
	return domain.DeliveryPlan{ClientID: domain.ClientZed, Scope: domain.ScopeUser, Status: domain.PlanReady,
		InstallIntent: domain.InstallIntentAutomatic, NativeRegistryRoot: f.config, PhysicalArtifactID: "demo-0123456789ab",
		ActivePath: f.active, TargetRoot: filepath.Dir(f.active), DeclaredName: "demo",
		TargetContext: domain.TargetContext{Scope: domain.ScopeUser, UserConfigRoot: f.config},
		Components: []domain.ComponentDecision{
			{Kind: domain.ComponentMCPServer, Name: "local", Support: domain.SupportNative},
			{Kind: domain.ComponentMCPServer, Name: "remote", Support: domain.SupportNative},
		}}
}

// inertLauncher stands in for the managed stdio launcher, which is never run.
type inertLauncher struct{}

func (inertLauncher) Deliver(root string) error {
	path := filepath.Join(root, filepath.FromSlash(managedstdio.RelativeDirectory), managedstdio.ExecutableName)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, []byte("inert; never executed"), 0o700)
}

func (f fixture) project(plan domain.DeliveryPlan) ([]domain.NativeObjectOwnership, error) {
	return New().Project(context.Background(), clients.ProjectionInput{StagingPath: f.active, Envelope: f.envelope, Plan: plan,
		PluginDataPath: f.data, Launcher: inertLauncher{}})
}

// launcherEntry is the context_servers prefix of a stdio server that runs
// command and args in cwd through the managed launcher.
func (f fixture) launcherEntry(t *testing.T, cwd string, anchor pathcontract.Anchor, command string, args ...string) string {
	t.Helper()
	encodedArgs, err := json.Marshal(managedstdio.EncodedArguments(f.active, f.data, cwd, anchor, command, args))
	if err != nil {
		t.Fatal(err)
	}
	launcher, err := json.Marshal(filepath.Join(f.active, filepath.FromSlash(managedstdio.RelativeDirectory), managedstdio.ExecutableName))
	if err != nil {
		t.Fatal(err)
	}
	return `{"args":` + string(encodedArgs) + `,"command":` + string(launcher) + `,"env":{`
}

func (f fixture) install(t *testing.T) ([]domain.NativeObjectOwnership, error) {
	t.Helper()
	plan := f.plan()
	objects, err := f.project(plan)
	if err != nil {
		t.Fatal(err)
	}
	outcome, err := New().Activate(context.Background(), f.env, domain.ActivationRequest{
		Client: domain.DetectedClient{ClientID: domain.ClientZed, ConfigRoot: f.config}, Plan: plan,
		Delivery: domain.StagedDelivery{ClientID: domain.ClientZed, ActivePath: f.active, NativeObjects: objects},
	})
	if err == nil && (outcome.Verification != domain.VerificationInstalled || outcome.Activation != domain.ActivationPrepared) {
		t.Fatalf("install outcome: %+v", outcome)
	}
	return objects, err
}

func (f fixture) remove(objects []domain.NativeObjectOwnership) error {
	_, err := New().Deactivate(context.Background(), f.env, domain.DeactivationRequest{
		Client: domain.DetectedClient{ClientID: domain.ClientZed, ConfigRoot: f.config}, TargetContext: f.plan().TargetContext,
		NativeRegistryRoot: f.config, Confirmed: true, NativeObjects: objects, ManagedArtifactPath: f.active,
	})
	return err
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

// Owned entries use Zed's context_servers shape, Zed's own comments and
// trailing commas survive, and removal restores the file byte for byte.
func TestLifecyclePreservesZedSettings(t *testing.T) {
	f := newFixture(t)
	settings := filepath.Join(f.config, settingsFile)
	write(t, settings, foreignSettings)
	objects, err := f.install(t)
	if err != nil {
		t.Fatal(err)
	}
	body := read(t, settings)
	for _, want := range []string{"// Zed settings", `"args": ["&&", "<x>"]},`, `"dark": "One Dark",`,
		`"local":` + f.launcherEntry(t, f.active, pathcontract.Plugin, "node", filepath.Join(f.active, "server.js")) + `"MODE":"test"`,
		`"remote":{"headers":{"X-Team":"docs"},"url":"https://example.test/mcp"}`} {
		if !strings.Contains(body, want) {
			t.Fatalf("settings lack %q:\n%s", want, body)
		}
	}
	if strings.Contains(body, `"type"`) || strings.Contains(body, `"cwd"`) {
		t.Fatalf("owned entries carry fields Zed does not read:\n%s", body)
	}
	if err := f.remove(objects); err != nil {
		t.Fatal(err)
	}
	if got := read(t, settings); got != foreignSettings {
		t.Fatalf("removal changed foreign settings:\n%s", got)
	}
}

// Zed's initial settings.json has no context_servers and ends with a trailing
// comma. The install creates context_servers and removal takes it out again,
// so a file without one returns to its bytes. An object whose closing brace
// shares a line with its last member, or an empty one, comes back with that
// brace on its own line: the root {} or {"a":1}, and an existing empty
// context_servers. A settings.json the install created stays as {}.
func TestRemovalLeavesFreshSettingsAsTheyWere(t *testing.T) {
	initial := "// Zed settings\n{\n  \"ui_font_size\": 16,\n  \"theme\": {\n    \"mode\": \"system\",\n" +
		"    \"light\": \"One Light\",\n    \"dark\": \"One Dark\",\n  },\n}\n"
	for _, tc := range []struct {
		name, before, after string
		missing             bool
	}{
		{name: "Zed's initial file", before: initial, after: initial},
		{name: "no trailing comma", before: "{\n  \"vim_mode\": true\n}\n", after: "{\n  \"vim_mode\": true\n}\n"},
		{name: "empty object", before: "{}\n", after: "{\n}\n"},
		{name: "one-line object", before: "{\"a\":1}\n", after: "{\"a\":1\n}\n"},
		{name: "empty context_servers", before: "{\n  \"context_servers\": {}\n}\n", after: "{\n  \"context_servers\": {\n}\n}\n"},
		{name: "no settings.json", missing: true, after: "{\n}\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			settings := filepath.Join(f.config, settingsFile)
			if !tc.missing {
				write(t, settings, tc.before)
			}
			objects, err := f.install(t)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(read(t, settings), `"local":{`) {
				t.Fatalf("install did not add the server to context_servers:\n%s", read(t, settings))
			}
			if err := f.remove(objects); err != nil {
				t.Fatal(err)
			}
			if got := read(t, settings); got != tc.after {
				t.Fatalf("after removal = %q, want %q", got, tc.after)
			}
		})
	}
}

// A same-name foreign entry is never overwritten, and an owned entry the user
// changed in Zed (here switched off) is not removed.
func TestLifecycleRefusesForeignAndEditedEntries(t *testing.T) {
	f := newFixture(t)
	settings := filepath.Join(f.config, settingsFile)
	taken := `{"context_servers": {"remote": {"url": "https://mine.test/mcp"}}}` + "\n"
	write(t, settings, taken)
	if _, err := f.install(t); err == nil {
		t.Fatal("foreign same-name context server was overwritten")
	}
	if read(t, settings) != taken {
		t.Fatal("refused install changed settings")
	}
	write(t, settings, "{}\n")
	objects, err := f.install(t)
	if err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(read(t, settings), `"url":"https://example.test/mcp"`, `"url":"https://example.test/mcp","enabled":false`, 1)
	write(t, settings, edited)
	if err := f.remove(objects); err == nil {
		t.Fatal("removal deleted a user-edited entry")
	}
	if read(t, settings) != edited {
		t.Fatal("refused removal changed settings")
	}
}

// Zed reads only context_servers, so no Skill is ever projected.
func TestZedTakesNoSkills(t *testing.T) {
	f := newFixture(t)
	f.envelope.Skills = map[string]domain.Skill{"docs": {Name: "docs", RelativePath: "skills/docs/SKILL.md"}}
	plan := f.plan()
	plan.Components = append(plan.Components, domain.ComponentDecision{Kind: domain.ComponentSkill, Name: "docs", Support: domain.SupportNative})
	if _, err := f.project(plan); err == nil {
		t.Fatal("a Skill was projected for Zed")
	}
}

// Zed's stdio entry has no working directory field and Zed runs it through the
// user's shell, so the authored cwd reaches the launcher instead and the child
// argv is encoded. Without a launcher, nothing is staged as runnable.
func TestStdioCWDGoesThroughTheLauncher(t *testing.T) {
	f := newFixture(t)
	server := f.envelope.MCP.Servers["local"]
	server.Decoded["cwd"] = "${PLUGIN_DATA}"
	f.envelope.MCP.Servers["local"] = server
	settings := filepath.Join(f.config, settingsFile)
	write(t, settings, "{}\n")
	if _, err := f.install(t); err != nil {
		t.Fatal(err)
	}
	body := read(t, settings)
	want := `"local":` + f.launcherEntry(t, f.data, pathcontract.Data, "node", filepath.Join(f.active, "server.js"))
	if !strings.Contains(body, want) || strings.Contains(body, `"cwd"`) {
		t.Fatalf("stdio server is not bound to the launcher with its cwd:\n%s", body)
	}
	if _, err := New().Project(context.Background(), clients.ProjectionInput{StagingPath: f.active, Envelope: f.envelope, Plan: f.plan(), PluginDataPath: f.data}); err == nil {
		t.Fatal("a stdio server was staged without the managed launcher")
	}
}

// The selected directory must be the one Zed 1.31 itself reads
// (paths::config_dir), or owned entries land in a file Zed never opens.
func TestConfigDirectoryFollowsZedPaths(t *testing.T) {
	t.Parallel()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(root, "home")
	for _, tc := range []struct {
		name, goos string
		env        map[string]string
		want       string
	}{
		{"macOS", "darwin", nil, filepath.Join(home, ".config", "zed")},
		{"macOS ignores XDG_CONFIG_HOME", "darwin", map[string]string{"XDG_CONFIG_HOME": filepath.Join(root, "xdg")}, filepath.Join(home, ".config", "zed")},
		{"Linux default", "linux", nil, filepath.Join(home, ".config", "zed")},
		{"Linux XDG_CONFIG_HOME", "linux", map[string]string{"XDG_CONFIG_HOME": filepath.Join(root, "xdg")}, filepath.Join(root, "xdg", "zed")},
		{"relative XDG_CONFIG_HOME is ignored", "linux", map[string]string{"XDG_CONFIG_HOME": "xdg"}, filepath.Join(home, ".config", "zed")},
		{"Windows APPDATA", "windows", map[string]string{"APPDATA": filepath.Join(root, "roaming")}, filepath.Join(root, "roaming", "Zed")},
		{"Windows without APPDATA", "windows", nil, filepath.Join(home, "AppData", "Roaming", "Zed")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			host := clients.NewHost(clients.HostProbes{
				HomeDir: home, WorkingDir: root, GOOS: tc.goos, Environment: tc.env,
				Lstat: func(string) (fs.FileInfo, error) { return nil, fs.ErrNotExist }, EvalSymlinks: filepath.EvalSymlinks,
				// The ZFS event daemon shares the executable name.
				LookPath: func(string) (string, error) { return filepath.Join(root, "sbin", "zed"), nil },
			})
			got := New().DetectSurfaces(host)
			if got.Err != nil || got.ConfigRoot != tc.want || got.ExecutablePath != "" {
				t.Fatalf("config root = %q executable %q, error %v; want %q", got.ConfigRoot, got.ExecutablePath, got.Err, tc.want)
			}
			for _, surface := range got.Surfaces {
				if surface.Detected {
					t.Fatalf("a zed executable without a config directory selected Zed: %+v", surface)
				}
			}
		})
	}
}
