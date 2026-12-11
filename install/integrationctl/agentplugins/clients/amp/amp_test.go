package amp

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tailscale/hujson"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/managedstdio"
)

// The comment, the foreign setting and the foreign server are user-owned.
// Amp reads this file with comments and trailing commas.
const foreignSettings = `{
  // keep this comment
  "amp.updates.mode": "warn",
  "amp.mcpServers": {
    "foreign": {"command": "keep", "args": ["&&", "<x>"]}
  },
}
`

type fixture struct {
	home, active, data, project string
	env                         clients.Env
	envelope                    domain.PackageEnvelope
}

// inertLauncher stands in for the trusted launcher copy; it is never run.
type inertLauncher struct{}

func (inertLauncher) Deliver(root string) error {
	path := filepath.Join(root, filepath.FromSlash(managedstdio.RelativeDirectory), managedstdio.ExecutableName)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, []byte("inert; never executed"), 0o700)
}

func newFixture(t *testing.T, scope domain.InstallScope) fixture {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	f := fixture{home: filepath.Join(root, "home", ".config", "amp"), active: filepath.Join(root, "managed", "clients", "amp", "demo-0123456789ab"),
		data: filepath.Join(root, "data"), project: filepath.Join(root, "project"), env: clients.Env{NativeConfig: nativeconfig.New()}}
	if scope == domain.ScopeProject {
		f.active = filepath.Join(f.project, ".uap", "managed", "clients", "amp", "demo-0123456789ab")
	}
	write(t, filepath.Join(f.active, "skills", "docs", "SKILL.md"), "---\nname: docs\ndescription: Docs\n---\nUse it.\n")
	for _, dir := range []string{f.home, f.data, f.project} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	f.envelope = domain.PackageEnvelope{
		Manifest: domain.PluginManifest{Name: "demo", Version: "1.0.0"},
		Skills:   map[string]domain.Skill{"docs": {Name: "docs", RelativePath: "skills/docs/SKILL.md"}},
		MCP: domain.MCPComponent{Present: true, Enabled: true, Servers: map[string]domain.MCPServer{
			"local":  {Name: "local", Type: "stdio", Decoded: map[string]any{"type": "stdio", "command": "node", "args": []any{"${PLUGIN_ROOT}/server.js", "${API_KEY}"}}},
			"remote": {Name: "remote", Type: "streamable-http", Decoded: map[string]any{"type": "streamable-http", "url": "https://example.test/mcp"}},
			"events": {Name: "events", Type: "sse", Decoded: map[string]any{"type": "sse", "url": "https://example.test/sse"}},
		}},
	}
	return f
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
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

// servers decodes the "amp.mcpServers" member the way Amp reads the file.
func servers(t *testing.T, path string) map[string]map[string]any {
	t.Helper()
	standard, err := hujson.Standardize([]byte(read(t, path)))
	if err != nil {
		t.Fatal(err)
	}
	var document struct {
		Servers map[string]map[string]any `json:"amp.mcpServers"`
	}
	if err := json.Unmarshal(standard, &document); err != nil {
		t.Fatal(err)
	}
	return document.Servers
}

func (f fixture) plan(scope domain.InstallScope) domain.DeliveryPlan {
	plan := domain.DeliveryPlan{ClientID: domain.ClientAmp, Scope: domain.ScopeUser, Status: domain.PlanReady,
		InstallIntent: domain.InstallIntentAutomatic, NativeRegistryRoot: f.home, PhysicalArtifactID: "demo-0123456789ab",
		ActivePath: f.active, TargetRoot: filepath.Dir(f.active), DeclaredName: "demo",
		TargetContext: domain.TargetContext{Scope: domain.ScopeUser},
		Components: []domain.ComponentDecision{
			{Kind: domain.ComponentSkill, Name: "docs", Support: domain.SupportNative},
			{Kind: domain.ComponentMCPServer, Name: "local", Support: domain.SupportNative},
			{Kind: domain.ComponentMCPServer, Name: "remote", Support: domain.SupportNative},
			{Kind: domain.ComponentMCPServer, Name: "events", Support: domain.SupportNative},
		}}
	if scope == domain.ScopeProject {
		plan.Scope, plan.NativeRegistryRoot = scope, filepath.Join(f.project, configDirName)
		plan.TargetContext = domain.TargetContext{Scope: scope, ProjectRoot: f.project, UserConfigRoot: f.home}
		// Amp Project Skills are not delivered; the planner marks them so.
		plan.Components[0].Support = domain.SupportUnsupported
	}
	return plan
}

func (f fixture) stage(plan domain.DeliveryPlan) ([]domain.NativeObjectOwnership, error) {
	return New().Project(context.Background(), clients.ProjectionInput{StagingPath: f.active, Envelope: f.envelope, Plan: plan,
		PluginDataPath: f.data, Launcher: inertLauncher{}})
}

func (f fixture) install(t *testing.T, plan domain.DeliveryPlan) (domain.ActivationOutcome, []domain.NativeObjectOwnership, error) {
	t.Helper()
	objects, err := f.stage(plan)
	if err != nil {
		t.Fatal(err)
	}
	outcome, err := New().Activate(context.Background(), f.env, domain.ActivationRequest{
		Client: domain.DetectedClient{ClientID: domain.ClientAmp, ConfigRoot: f.home}, Plan: plan,
		Delivery: domain.StagedDelivery{ClientID: domain.ClientAmp, ActivePath: f.active, NativeObjects: objects},
	})
	return outcome, objects, err
}

func (f fixture) remove(objects []domain.NativeObjectOwnership, target domain.TargetContext) error {
	root := f.home
	if target.Scope == domain.ScopeProject {
		root = filepath.Join(f.project, configDirName)
	}
	_, err := New().Deactivate(context.Background(), f.env, domain.DeactivationRequest{
		Client: domain.DetectedClient{ClientID: domain.ClientAmp, ConfigRoot: f.home}, TargetContext: target,
		NativeRegistryRoot: root, Confirmed: true, NativeObjects: objects, ManagedArtifactPath: f.active,
	})
	return err
}

// User settings keep foreign entries and comments; a stdio server starts
// through the launcher with ${NAME} left for Amp to expand, a remote one is a
// bare url, and removal takes back exactly what was written.
func TestUserLifecyclePreservesForeignJSONCAndBindsTheLauncher(t *testing.T) {
	f := newFixture(t, domain.ScopeUser)
	settings := filepath.Join(f.home, "settings.json")
	write(t, settings, foreignSettings)
	outcome, objects, err := f.install(t, f.plan(domain.ScopeUser))
	if err != nil || outcome.Activation != domain.ActivationActive || outcome.Verification != domain.VerificationInstalled {
		t.Fatalf("install: %+v %v", outcome, err)
	}
	if body := read(t, settings); !strings.Contains(body, "// keep this comment") || !strings.Contains(body, `"amp.updates.mode": "warn"`) {
		t.Fatalf("foreign settings lost:\n%s", body)
	}
	got := servers(t, settings)
	launcher := filepath.Join(f.active, filepath.FromSlash(managedstdio.RelativeDirectory), managedstdio.ExecutableName)
	local := got["local"]
	args, _ := local["args"].([]any)
	if local["command"] != launcher || len(args) < 3 || args[0] != managedstdio.Mode || args[1] != f.active || args[2] != f.data ||
		!slices.Equal(args[len(args)-4:], []any{"--", "node", f.active + "/server.js", "${API_KEY}"}) || local["cwd"] != nil || local["type"] != nil {
		t.Fatalf("stdio entry is not bound to the launcher: %#v", local)
	}
	if len(got["remote"]) != 1 || got["remote"]["url"] != "https://example.test/mcp" || len(got["events"]) != 1 || got["events"]["url"] != "https://example.test/sse" {
		t.Fatalf("remote entries are not bare urls: %#v %#v", got["remote"], got["events"])
	}
	if read(t, filepath.Join(f.home, "skills", "docs", "SKILL.md")) != read(t, filepath.Join(f.active, "skills", "docs", "SKILL.md")) {
		t.Fatal("skill was not copied into ~/.config/amp/skills")
	}
	if err := f.remove(objects, domain.TargetContext{Scope: domain.ScopeUser}); err != nil {
		t.Fatal(err)
	}
	if got := read(t, settings); got != foreignSettings {
		t.Fatalf("removal changed foreign settings:\n%s", got)
	}
	if _, err := os.Lstat(filepath.Join(f.home, "skills", "docs")); !os.IsNotExist(err) {
		t.Fatal("owned skill survived removal", err)
	}
}

// A same-name foreign entry is never overwritten, and an owned entry edited by
// the user is not removed.
func TestUserLifecycleRefusesForeignAndEditedEntries(t *testing.T) {
	f := newFixture(t, domain.ScopeUser)
	settings := filepath.Join(f.home, "settings.json")
	taken := `{"amp.mcpServers": {"local": {"command": "mine"}}}` + "\n"
	write(t, settings, taken)
	if _, _, err := f.install(t, f.plan(domain.ScopeUser)); err == nil {
		t.Fatal("foreign same-name MCP entry was overwritten")
	}
	if read(t, settings) != taken {
		t.Fatal("refused install changed settings")
	}
	if _, err := os.Lstat(filepath.Join(f.home, "skills", "docs")); !os.IsNotExist(err) {
		t.Fatal("refused install left a skill behind", err)
	}
	write(t, settings, "{}\n")
	_, objects, err := f.install(t, f.plan(domain.ScopeUser))
	if err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(read(t, settings), `"https://example.test/mcp"`, `"https://example.test/edited"`, 1)
	write(t, settings, edited)
	if err := f.remove(objects, domain.TargetContext{Scope: domain.ScopeUser}); err == nil {
		t.Fatal("removal deleted a user-edited entry")
	}
	if read(t, settings) != edited {
		t.Fatal("refused removal changed settings")
	}
}

// Amp reads settings.jsonc when settings.json is absent, so the entries and
// their receipts go there instead of creating a settings.json Amp would prefer.
func TestUserLifecycleWritesTheSettingsJSONCAmpReads(t *testing.T) {
	f := newFixture(t, domain.ScopeUser)
	jsonc := filepath.Join(f.home, "settings.jsonc")
	write(t, jsonc, "{\n  // mine\n}\n")
	_, objects, err := f.install(t, f.plan(domain.ScopeUser))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(f.home, "settings.json")); !os.IsNotExist(err) {
		t.Fatal("install created settings.json next to settings.jsonc", err)
	}
	for _, object := range objects {
		if object.Kind == userMCPKind && object.Path != jsonc {
			t.Fatalf("MCP receipt binds %s, want %s", object.Path, jsonc)
		}
	}
	if len(servers(t, jsonc)) != 3 {
		t.Fatalf("settings.jsonc lacks the servers:\n%s", read(t, jsonc))
	}
}

// Project MCP lands in <project>/.amp/settings.json and stays Prepared until
// the user approves it in Amp; no Skill and nothing in the user home is written.
func TestProjectScopeWritesWorkspaceMCPAndAwaitsApproval(t *testing.T) {
	f := newFixture(t, domain.ScopeProject)
	plan := f.plan(domain.ScopeProject)
	outcome, objects, err := f.install(t, plan)
	if err != nil || outcome.Activation != domain.ActivationPrepared || outcome.Verification != domain.VerificationInstalled {
		t.Fatalf("project install: %+v %v", outcome, err)
	}
	if !strings.Contains(strings.Join(outcome.UserActions, "\n"), "amp mcp approve") {
		t.Fatalf("project MCP approval action missing: %v", outcome.UserActions)
	}
	settings := filepath.Join(f.project, configDirName, "settings.json")
	for _, object := range objects {
		if object.Path != settings || object.Kind != projectMCPKind {
			t.Fatalf("project object is not a workspace MCP entry: %+v", object)
		}
	}
	if entries, err := os.ReadDir(f.home); err != nil || len(entries) != 0 {
		t.Fatalf("project install touched the user home: %v %v", entries, err)
	}
	if err := f.remove(objects, plan.TargetContext); err != nil {
		t.Fatal(err)
	}
	if body := read(t, settings); strings.Contains(body, "example.test") {
		t.Fatalf("project removal left owned entries: %s", body)
	}
	plan.Components[0].Support = domain.SupportNative
	if _, err := f.stage(plan); err == nil {
		t.Fatal("a project Skill was projected into a directory other clients own")
	}
}

// Amp keeps its Skills in ~/.config/amp/skills whatever XDG_CONFIG_HOME or
// AMP_SETTINGS_FILE says about its settings, so a relocated settings file is
// refused for a present Amp rather than splitting one installation over two
// directories. A machine without Amp is not refused for those variables.
func TestDetectionRefusesRelocatedSettings(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(root, "me")
	detect := func(env map[string]string) clients.Detection {
		return New().DetectSurfaces(clients.NewHost(clients.HostProbes{HomeDir: home, WorkingDir: root, GOOS: "linux", Environment: env,
			Lstat: os.Lstat, EvalSymlinks: filepath.EvalSymlinks, LookPath: func(string) (string, error) { return "", os.ErrNotExist }}))
	}
	want := filepath.Join(home, ".config", "amp")
	relocated := []map[string]string{{"XDG_CONFIG_HOME": filepath.Join(root, "xdg")}, {settingsFileEnv: filepath.Join(root, "amp.json")}}
	// Without Amp the variables belong to other programs: nothing is refused.
	for _, env := range relocated {
		if got := detect(env); got.Err != nil {
			t.Fatalf("%v: absent Amp reported %v", env, got.Err)
		}
	}
	if err := os.MkdirAll(want, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, env := range []map[string]string{nil, {"XDG_CONFIG_HOME": filepath.Join(home, ".config")}, {"XDG_CONFIG_HOME": filepath.Join(home, ".config") + "/"}} {
		if got := detect(env); got.Err != nil || got.ConfigRoot != want {
			t.Fatalf("%v: config root %q, %v; want %q", env, got.ConfigRoot, got.Err, want)
		}
	}
	for _, env := range relocated {
		if got := detect(env); !errors.Is(got.Err, domain.ErrClientSettingsRelocated) || got.ConfigRoot != "" {
			t.Fatalf("%v: missing typed refusal or retained profile: %q %v", env, got.ConfigRoot, got.Err)
		}
	}
}
