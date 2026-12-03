package qwen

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
)

// The comment, $version and the foreign server are user-owned; Qwen Code
// 0.29.3 itself adds "$version" when it loads a settings file.
const foreignSettings = `{
  // keep this comment
  "mcpServers": {
    "foreign": {"command": "keep", "args": ["&&", "<x>"]}
  },
  "$version": 4
}
`

type fixture struct {
	home, active, data, project string
	env                         clients.Env
	envelope                    domain.PackageEnvelope
}

func newFixture(t *testing.T, scope domain.InstallScope) fixture {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	f := fixture{home: filepath.Join(root, "home", ".qwen"), active: filepath.Join(root, "managed", "clients", "qwen", "demo-0123456789ab"),
		data: filepath.Join(root, "data"), project: filepath.Join(root, "project"), env: clients.Env{NativeConfig: nativeconfig.New()}}
	if scope == domain.ScopeProject {
		f.active = filepath.Join(f.project, ".uap", "managed", "clients", "qwen", "demo-0123456789ab")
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
			"local":  {Name: "local", Type: "stdio", Decoded: map[string]any{"type": "stdio", "command": "node", "args": []any{"${PLUGIN_ROOT}/server.js"}}},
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

func jsonText(t *testing.T, value string) string {
	t.Helper()
	body, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func read(t *testing.T, path string) string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func (f fixture) plan(scope domain.InstallScope) domain.DeliveryPlan {
	plan := domain.DeliveryPlan{ClientID: domain.ClientQwen, Scope: domain.ScopeUser, Status: domain.PlanReady,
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
		plan.Scope, plan.NativeRegistryRoot = scope, filepath.Join(f.project, ".qwen")
		plan.TargetContext = domain.TargetContext{Scope: scope, ProjectRoot: f.project, UserConfigRoot: f.home}
	}
	return plan
}

func (f fixture) install(t *testing.T, plan domain.DeliveryPlan) (domain.ActivationOutcome, []domain.NativeObjectOwnership, error) {
	t.Helper()
	objects, err := New().Project(context.Background(), clients.ProjectionInput{StagingPath: f.active, Envelope: f.envelope, Plan: plan, PluginDataPath: f.data})
	if err != nil {
		t.Fatal(err)
	}
	outcome, err := New().Activate(context.Background(), f.env, domain.ActivationRequest{
		Client: domain.DetectedClient{ClientID: domain.ClientQwen, ConfigRoot: f.home}, Plan: plan,
		Delivery: domain.StagedDelivery{ClientID: domain.ClientQwen, ActivePath: f.active, NativeObjects: objects},
	})
	return outcome, objects, err
}

func (f fixture) remove(objects []domain.NativeObjectOwnership, target domain.TargetContext) error {
	root := f.home
	if target.Scope == domain.ScopeProject {
		root = filepath.Join(f.project, ".qwen")
	}
	_, err := New().Deactivate(context.Background(), f.env, domain.DeactivationRequest{
		Client: domain.DetectedClient{ClientID: domain.ClientQwen, ConfigRoot: f.home}, TargetContext: target,
		NativeRegistryRoot: root, Confirmed: true, NativeObjects: objects, ManagedArtifactPath: f.active,
	})
	return err
}

// User settings keep foreign entries, comments and escaping; our entries use
// the Qwen Code dialect and removal takes back exactly what was written.
func TestUserLifecyclePreservesForeignSettings(t *testing.T) {
	f := newFixture(t, domain.ScopeUser)
	settings := filepath.Join(f.home, "settings.json")
	write(t, settings, foreignSettings)
	outcome, objects, err := f.install(t, f.plan(domain.ScopeUser))
	if err != nil || outcome.Activation != domain.ActivationActive || outcome.Verification != domain.VerificationInstalled {
		t.Fatalf("install: %+v %v", outcome, err)
	}
	body := read(t, settings)
	for _, want := range []string{"// keep this comment", `"$version": 4`, `"args": ["&&", "<x>"]`,
		`"remote":{"httpUrl":"https://example.test/mcp"}`, `"events":{"url":"https://example.test/sse"}`, `"PLUGIN_DATA":` + jsonText(t, f.data),
		jsonText(t, f.active+"/server.js")} {
		if !strings.Contains(body, want) {
			t.Fatalf("settings lack %q:\n%s", want, body)
		}
	}
	if read(t, filepath.Join(f.home, "skills", "docs", "SKILL.md")) != read(t, filepath.Join(f.active, "skills", "docs", "SKILL.md")) {
		t.Fatal("skill was not copied into the Qwen Code home")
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
	taken := `{"mcpServers": {"local": {"command": "mine"}}}` + "\n"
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

// Project files land in <project>/.qwen; MCP stays Prepared until the user
// approves it in Qwen Code, and nothing is written to the user home.
func TestProjectScopeWritesWorkspaceAndAwaitsApproval(t *testing.T) {
	f := newFixture(t, domain.ScopeProject)
	outcome, objects, err := f.install(t, f.plan(domain.ScopeProject))
	if err != nil || outcome.Activation != domain.ActivationPrepared || outcome.Verification != domain.VerificationInstalled {
		t.Fatalf("project install: %+v %v", outcome, err)
	}
	if !strings.Contains(strings.Join(outcome.UserActions, "\n"), "qwen mcp approve") {
		t.Fatalf("project MCP approval action missing: %v", outcome.UserActions)
	}
	for _, object := range objects {
		if !strings.HasPrefix(object.Path, filepath.Join(f.project, ".qwen")+string(filepath.Separator)) || !strings.HasPrefix(object.Kind, "qwen_project_") {
			t.Fatalf("project object outside the workspace .qwen: %+v", object)
		}
	}
	if entries, err := os.ReadDir(f.home); err != nil || len(entries) != 0 {
		t.Fatalf("project install touched the user home: %v %v", entries, err)
	}
	if err := f.remove(objects, f.plan(domain.ScopeProject).TargetContext); err != nil {
		t.Fatal(err)
	}
	if body := read(t, filepath.Join(f.project, ".qwen", "settings.json")); strings.Contains(body, "example.test") {
		t.Fatalf("project removal left owned entries: %s", body)
	}
}

func TestDetectedHomeFollowsQwenHome(t *testing.T) {
	home := filepath.Join(t.TempDir(), "me")
	absolute := filepath.Join(t.TempDir(), "profiles", "qwen")
	for value, want := range map[string]string{
		"":        filepath.Join(home, ".qwen"),
		absolute:  absolute,
		"~/alt-q": filepath.Join(home, "alt-q"),
	} {
		got, err := detectedHome(clients.NewHost(clients.HostProbes{HomeDir: home, Environment: map[string]string{homeEnv: value},
			Lstat: func(string) (fs.FileInfo, error) { return nil, fs.ErrNotExist }}))
		if err != nil || got != want {
			t.Errorf("QWEN_HOME=%q resolved to %q, %v; want %q", value, got, err, want)
		}
	}
	if _, err := detectedHome(clients.NewHost(clients.HostProbes{HomeDir: home, Environment: map[string]string{homeEnv: "relative"}})); err == nil {
		t.Fatal("relative QWEN_HOME was guessed instead of refused")
	}
}
