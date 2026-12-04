package agentpluginscli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/statev2"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/providers"
)

// killedNativeActivator stands in for a run killed during its client writes:
// the writes land or not, and no effect is recorded, so the bare attempt and
// its plan stay as a SIGKILL leaves them.
type killedNativeActivator struct {
	providers.Activator
	landed bool
}

func (a killedNativeActivator) Activate(ctx context.Context, request domain.ActivationRequest) (domain.ActivationOutcome, error) {
	outcome := domain.ActivationOutcome{Activation: domain.ActivationFailed, Verification: domain.VerificationFailed}
	if a.landed {
		outcome, _ = a.Activator.Activate(ctx, request)
	}
	outcome.NativeEffect = domain.NativeEffectUncertain
	return outcome, errors.New("killed during the client write")
}

// planRecoveryFixture is a CLI whose lifecycle records attempt plans beside
// its state file, as the production composition does.
func planRecoveryFixture(t *testing.T, id domain.ClientID) (cliFixture, domain.DetectedClient, providers.Activator) {
	t.Helper()
	t.Setenv("CLINE_MCP_SETTINGS_PATH", "")
	t.Setenv("CLINE_DATA_DIR", "")
	client := fixtureClient(t, id)
	fixture := newCLIFixture(t, []domain.DetectedClient{client})
	fixture.app.Lifecycle.AttemptPlans = statev2.AttemptPlansIn(filepath.Dir(fixture.store.Path))
	return fixture, client, fixture.app.Lifecycle.Activator.(providers.Activator)
}

// killedAdd runs add with the kill stand-in and returns the open attempt.
func (fixture *cliFixture) killedAdd(t *testing.T, live providers.Activator, landed bool, plugin, target string) string {
	t.Helper()
	fixture.app.Lifecycle.Activator = killedNativeActivator{Activator: live, landed: landed}
	_, _, err := fixture.execute(false, "add", plugin, "--target", target, "--format", "json")
	fixture.app.Lifecycle.Activator = live
	if err == nil {
		t.Fatal("the killed add reported success")
	}
	state, err := fixture.store.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, installation := range state.Installations {
		for _, binding := range installation.Clients {
			if binding.NativeActivationAttempt != "" {
				return binding.NativeActivationAttempt
			}
		}
	}
	t.Fatal("the killed add left no open attempt")
	return ""
}

// writePlanRecoveryPlugin writes a package with one skill and the remote MCP
// server context7, the same for every package.
func writePlanRecoveryPlugin(t *testing.T, name, skill string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "skills", skill), 0o755); err != nil {
		t.Fatal(err)
	}
	dependencyWrite(t, filepath.Join(root, "plugin.json"), `{"$schema":"https://agent-plugins.org/schemas/1.0.0/plugin.schema.json","name":"`+name+`","version":"1.0.0","description":"Plan recovery fixture"}`)
	dependencyWrite(t, filepath.Join(root, "skills", skill, "SKILL.md"), "---\nname: "+skill+"\ndescription: Plan recovery fixture\n---\n")
	dependencyWrite(t, filepath.Join(root, "mcp.json"), `{"$schema":"https://agent-plugins.org/schemas/1.0.0/mcp.schema.json","mcpServers":{"context7":{"type":"streamable-http","url":"https://mcp.context7.test/mcp"}}}`)
	return root
}

// A Gemini CLI add killed after its writes: doctor names repair --yes and no
// removal to finish, falls back to manual recovery without a usable plan, and
// repair --yes settles the attempt from its plan and finishes the install.
func TestGeminiKilledAddIsSettledByRepairFromItsPlan(t *testing.T) {
	fixture, client, live := planRecoveryFixture(t, domain.ClientGemini)
	attempt := fixture.killedAdd(t, live, true, writePlanRecoveryPlugin(t, "demo", "docs"), "gemini")
	plan := filepath.Join(filepath.Dir(fixture.store.Path), statev2.AttemptPlansDirName, attempt+".json")
	doctor, _, _ := fixture.execute(false, "doctor", "--target", "gemini", "--format", "json")
	if !strings.Contains(doctor, "--target gemini --yes") || !strings.Contains(doctor, "recorded plan") || strings.Contains(doctor, "finish a removal") {
		t.Fatalf("doctor does not name the plan-based repair:\n%s", doctor)
	}
	if err := os.Rename(plan, plan+".away"); err != nil {
		t.Fatal(err)
	}
	doctor, _, _ = fixture.execute(false, "doctor", "--target", "gemini", "--format", "json")
	if !strings.Contains(doctor, "no usable recorded plan") || !strings.Contains(doctor, "the save failed") || strings.Contains(doctor, "--target gemini --yes") {
		t.Fatalf("doctor does not keep a planless attempt manual:\n%s", doctor)
	}
	if err := os.Rename(plan+".away", plan); err != nil {
		t.Fatal(err)
	}
	if out, stderr, err := fixture.execute(false, "repair", "demo", "--target", "gemini", "--yes", "--format", "json"); err != nil {
		t.Fatalf("repair did not settle the killed add: %v\n%s%s", err, out, stderr)
	}
	if _, err := os.Stat(plan); !os.IsNotExist(err) {
		t.Fatalf("the settled attempt kept its plan: %v", err)
	}
	settings, err := os.ReadFile(filepath.Join(client.ConfigRoot, "settings.json"))
	if err != nil || !strings.Contains(string(settings), "https://mcp.context7.test/mcp") {
		t.Fatalf("Gemini MCP entry after repair: %v\n%s", err, settings)
	}
	doctor, _, err = fixture.execute(false, "doctor", "--target", "gemini", "--format", "json")
	if err != nil || !strings.Contains(doctor, `"open_operation_count":0`) || strings.Contains(doctor, "native_attempt_unresolved") {
		t.Fatalf("doctor still reports the attempt: %v\n%s", err, doctor)
	}
}

// A Cline add killed before its writes planned context7 as absent. Another
// installation then writes the identical entry and owns it. Repair of the
// killed add must not take that entry too, or removing either installation
// would delete the other's server; it refuses and names the owner.
func TestClineKilledAddDoesNotAdoptAnotherInstallationsObject(t *testing.T) {
	fixture, client, live := planRecoveryFixture(t, domain.ClientCline)
	attempt := fixture.killedAdd(t, live, false, writePlanRecoveryPlugin(t, "alpha", "alpha-docs"), "cline")
	if out, stderr, err := fixture.execute(false, "add", writePlanRecoveryPlugin(t, "beta", "beta-docs"), "--target", "cline", "--format", "json"); err != nil {
		t.Fatalf("the second package was not installed: %v\n%s%s", err, out, stderr)
	}
	out, stderr, err := fixture.execute(false, "repair", "alpha", "--target", "cline", "--yes", "--format", "json")
	if err == nil || !strings.Contains(out+stderr+err.Error(), `"context7"`) || !strings.Contains(out+stderr+err.Error(), "installation beta") {
		t.Fatalf("repair adopted an object another installation owns: %v\n%s%s", err, out, stderr)
	}
	state, err := fixture.store.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, installation := range state.Installations {
		for _, binding := range installation.Clients {
			if installation.DeclaredName == "alpha" && binding.NativeActivationAttempt != attempt {
				t.Fatalf("the refused repair changed attempt %q to %q", attempt, binding.NativeActivationAttempt)
			}
		}
	}
	settings, err := os.ReadFile(filepath.Join(client.ConfigRoot, "data", "settings", "cline_mcp_settings.json"))
	if err != nil || !strings.Contains(string(settings), "context7") {
		t.Fatalf("the other installation lost its entry: %v\n%s", err, settings)
	}
}
