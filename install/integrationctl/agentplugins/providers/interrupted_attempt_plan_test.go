package providers_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/statev2"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/cline"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/gemini"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/providers"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/providerstest"
)

type geminiCrash struct {
	root, skillPath, settings string
	skill, mcp                domain.NativeObjectOwnership
	server                    nativeconfig.Server
	request                   domain.ActivationRequest
}

// newGeminiCrash lays out a real user Gemini profile and the plan a killed
// `add` recorded: one skill and one MCP server, both absent before it began.
func newGeminiCrash(t *testing.T) geminiCrash {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	c := geminiCrash{root: filepath.Join(base, ".gemini"), server: nativeconfig.Server{Type: "remote", URL: "https://fixture.invalid/mcp", RemoteTransport: "streamable-http"}}
	c.skillPath, c.settings = filepath.Join(c.root, "skills", "guide"), filepath.Join(c.root, "settings.json")
	writeCrashFile(t, c.settings, `{"mcpServers":{"foreign":{"httpUrl":"https://foreign.invalid/mcp"}}}`+"\n")
	source := filepath.Join(base, "package", "skills", "guide")
	writeCrashFile(t, filepath.Join(source, "SKILL.md"), "---\nname: guide\ndescription: crash fixture\n---\n")
	digest, err := shared.DigestSkillDirectory(source)
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := nativeconfig.DesiredReceipt(c.settings, nativeconfig.CodecGemini, "guide-mcp", c.server, nativeconfig.Placeholders{})
	if err != nil {
		t.Fatal(err)
	}
	c.skill = domain.NativeObjectOwnership{ObjectID: "gemini-skill:guide", Kind: gemini.GeminiSkillObjectKind, LogicalName: "guide", Path: c.skillPath, ManagedDigest: digest, ProtectionClass: "managed"}
	c.mcp = domain.NativeObjectOwnership{ObjectID: "gemini-mcp:guide-mcp", Kind: gemini.GeminiMCPObjectKind, LogicalName: "guide-mcp", Path: c.settings, ManagedDigest: receipt.Digest, ProtectionClass: "managed"}
	pkg := domain.NativeObjectOwnership{ObjectID: "package:gemini:guide", Kind: "managed_package_directory", LogicalName: "guide", Path: filepath.Join(base, "package"), ManagedDigest: "sha256:package", ProtectionClass: "managed"}
	user := domain.TargetContext{Scope: domain.ScopeUser, UserConfigRoot: c.root}
	c.request = domain.ActivationRequest{
		Client:                domain.DetectedClient{ClientID: domain.ClientGemini, ConfigRoot: c.root},
		Plan:                  domain.DeliveryPlan{ClientID: domain.ClientGemini, Scope: domain.ScopeUser, TargetContext: user, NativeRegistryRoot: c.root},
		Delivery:              domain.StagedDelivery{ClientID: domain.ClientGemini},
		PreviousNativeObjects: []domain.NativeObjectOwnership{pkg}, Replacing: true, VerifyOnly: true,
		InterruptedPlan: &domain.NativeAttemptPlan{Version: domain.NativeAttemptPlanVersion, AttemptID: "op-crash", InstallationID: "i", BindingID: "b", ClientID: "gemini", Scope: "user",
			Planned: []domain.NativeObjectOwnership{c.skill, c.mcp}, AbsentBefore: []string{c.skill.ObjectID, c.mcp.ObjectID}},
	}
	return c
}

func writeCrashFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func (c geminiCrash) swapSkill(t *testing.T) {
	writeCrashFile(t, filepath.Join(c.skillPath, "SKILL.md"), "---\nname: guide\ndescription: crash fixture\n---\n")
}

func (c geminiCrash) writeMCP(t *testing.T) {
	if _, err := nativeconfig.New().Apply(nativeconfig.Request{Paths: gemini.GeminiConfigPaths(c.root), Codec: nativeconfig.CodecGemini, Action: nativeconfig.ActionAdd, Name: "guide-mcp", Server: c.server}); err != nil {
		t.Fatal(err)
	}
}

// The shared confirmer runs against the real Gemini adapter and real files,
// in the states a SIGKILL leaves: it adopts exactly what the plan proves, and
// refuses an object it would have to guess about or an attempt without a plan.
func TestSharedConfirmerSettlesKilledGeminiAttempt(t *testing.T) {
	activator := providerstest.NewActivator(providers.Activator{})
	if !activator.RecoversFromAttemptPlan(domain.ClientGemini, domain.ScopeUser) || activator.RecoversFromAttemptPlan(domain.ClientGemini, domain.ScopeProject) ||
		activator.RecoversFromAttemptPlan(domain.ClientClaude, domain.ScopeProject) || activator.RecoversFromAttemptPlan(domain.ClientVSCode, domain.ScopeProject) ||
		!activator.RecoversFromAttemptPlan(domain.ClientCline, domain.ScopeUser) || activator.RecoversFromAttemptPlan(domain.ClientKimi, domain.ScopeUser) {
		t.Fatal("plan-based recovery covers the wrong client scopes")
	}
	t.Run("roll forward: skill swapped, MCP not yet written", func(t *testing.T) {
		c := newGeminiCrash(t)
		c.swapSkill(t)
		outcome, err := activator.ConfirmInterruptedAttempt(context.Background(), c.request)
		if err != nil || outcome.NativeEffect != domain.NativeEffectCommitted || len(outcome.NativeObjects) != 1 || outcome.NativeObjects[0] != c.skill || outcome.Activation != domain.ActivationFailed {
			t.Fatalf("partial crash was not settled to the swapped skill: %+v, %v", outcome, err)
		}
	})
	t.Run("roll forward: every write landed", func(t *testing.T) {
		c := newGeminiCrash(t)
		c.swapSkill(t)
		c.writeMCP(t)
		outcome, err := activator.ConfirmInterruptedAttempt(context.Background(), c.request)
		if err != nil || len(outcome.NativeObjects) != 2 {
			t.Fatalf("complete crash was not adopted: %+v, %v", outcome, err)
		}
	})
	t.Run("not ours: identical skill present before the attempt", func(t *testing.T) {
		c := newGeminiCrash(t)
		c.swapSkill(t)
		c.request.InterruptedPlan.AbsentBefore = []string{c.mcp.ObjectID}
		outcome, err := activator.ConfirmInterruptedAttempt(context.Background(), c.request)
		if err == nil || !strings.Contains(err.Error(), "not proven absent") || outcome.NativeEffect != domain.NativeEffectUncertain || len(outcome.NativeObjects) != 1 {
			t.Fatalf("a copy that predates the attempt was adopted: %+v, %v", outcome, err)
		}
	})
	t.Run("not ours: foreign MCP entry under the planned name", func(t *testing.T) {
		c := newGeminiCrash(t)
		writeCrashFile(t, c.settings, `{"mcpServers":{"guide-mcp":{"httpUrl":"https://foreign.invalid/mcp"}}}`+"\n")
		if _, err := activator.ConfirmInterruptedAttempt(context.Background(), c.request); err == nil || !strings.Contains(err.Error(), "did not plan") {
			t.Fatalf("a foreign entry was adopted: %v", err)
		}
	})
	t.Run("old state: attempt without a plan stays manual", func(t *testing.T) {
		c := newGeminiCrash(t)
		c.swapSkill(t)
		c.request.InterruptedPlan = nil
		if _, err := activator.ConfirmInterruptedAttempt(context.Background(), c.request); err == nil || !strings.Contains(err.Error(), "no recorded plan") {
			t.Fatalf("an attempt without a plan was settled: %v", err)
		}
	})
}

// Plans live beside the state, are strict, and are bound to their attempt.
func TestAttemptPlansRoundTrip(t *testing.T) {
	c := newGeminiCrash(t)
	plans := statev2.AttemptPlans{Dir: filepath.Join(filepath.Dir(c.root), "plans")}
	if _, found, err := plans.LoadAttemptPlan("op-crash"); found || err != nil {
		t.Fatalf("missing plan reported %v %v", found, err)
	}
	if err := plans.SaveAttemptPlan(*c.request.InterruptedPlan); err != nil {
		t.Fatal(err)
	}
	if plan, found, err := plans.LoadAttemptPlan("op-crash"); !found || err != nil || plan.AttemptID != "op-crash" || len(plan.Planned) != 2 {
		t.Fatalf("plan did not round trip: %+v %v %v", plan, found, err)
	}
	writeCrashFile(t, filepath.Join(plans.Dir, "op-other.json"), `{"version":1,"attempt_id":"op-crash","extra":true}`)
	if _, _, err := plans.LoadAttemptPlan("op-other"); err == nil {
		t.Fatal("a plan with unknown fields or another attempt was accepted")
	}
	if _, _, err := plans.LoadAttemptPlan("../escape"); err == nil {
		t.Fatal("an unsafe attempt id was accepted")
	}
	if err := plans.DeleteAttemptPlan("op-crash"); err != nil {
		t.Fatal(err)
	}
	if _, found, _ := plans.LoadAttemptPlan("op-crash"); found {
		t.Fatal("deleted plan is still found")
	}
}

// Cline uses the same shared confirmer through its own probe: a swapped skill
// with a recorded absence proof is adopted, a foreign MCP entry is not.
func TestSharedConfirmerSettlesKilledClineAttempt(t *testing.T) {
	t.Setenv("CLINE_MCP_SETTINGS_PATH", "")
	t.Setenv("CLINE_DATA_DIR", "")
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(base, ".cline")
	settings := cline.ClineMCPSettingsPath(root)
	writeCrashFile(t, settings, `{"mcpServers":{}}`+"\n")
	source := filepath.Join(base, "package", "skills", "guide")
	writeCrashFile(t, filepath.Join(source, "SKILL.md"), "---\nname: guide\ndescription: crash fixture\n---\n")
	digest, err := shared.DigestSkillDirectory(source)
	if err != nil {
		t.Fatal(err)
	}
	server := nativeconfig.Server{Type: "remote", URL: "https://fixture.invalid/mcp", RemoteTransport: "streamable-http"}
	receipt, err := nativeconfig.DesiredReceipt(settings, nativeconfig.CodecCline, "guide-mcp", server, nativeconfig.Placeholders{})
	if err != nil {
		t.Fatal(err)
	}
	skill := domain.NativeObjectOwnership{ObjectID: "cline-skill:guide", Kind: cline.ClineSkillObjectKind, LogicalName: "guide", Path: filepath.Join(root, "skills", "guide"), ManagedDigest: digest, ProtectionClass: "managed"}
	mcp := domain.NativeObjectOwnership{ObjectID: "cline-mcp:guide-mcp", Kind: cline.ClineMCPObjectKind, LogicalName: "guide-mcp", Path: settings, ManagedDigest: receipt.Digest, ProtectionClass: "managed"}
	request := domain.ActivationRequest{
		Client: domain.DetectedClient{ClientID: domain.ClientCline, ConfigRoot: root}, Delivery: domain.StagedDelivery{ClientID: domain.ClientCline},
		Plan:      domain.DeliveryPlan{ClientID: domain.ClientCline, Scope: domain.ScopeUser, TargetContext: domain.TargetContext{Scope: domain.ScopeUser}, NativeRegistryRoot: root},
		Replacing: true, VerifyOnly: true,
		InterruptedPlan: &domain.NativeAttemptPlan{Version: domain.NativeAttemptPlanVersion, AttemptID: "op-crash", InstallationID: "i", BindingID: "b", ClientID: "cline", Scope: "user", Planned: []domain.NativeObjectOwnership{skill, mcp}, AbsentBefore: []string{skill.ObjectID, mcp.ObjectID}},
	}
	activator := providerstest.NewActivator(providers.Activator{})
	writeCrashFile(t, filepath.Join(skill.Path, "SKILL.md"), "---\nname: guide\ndescription: crash fixture\n---\n")
	outcome, err := activator.ConfirmInterruptedAttempt(context.Background(), request)
	if err != nil || outcome.NativeEffect != domain.NativeEffectCommitted || len(outcome.NativeObjects) != 1 || outcome.NativeObjects[0] != skill {
		t.Fatalf("partial Cline crash was not settled to the swapped skill: %+v, %v", outcome, err)
	}
	writeCrashFile(t, settings, `{"mcpServers":{"guide-mcp":{"url":"https://foreign.invalid/mcp"}}}`+"\n")
	if _, err := activator.ConfirmInterruptedAttempt(context.Background(), request); err == nil || !strings.Contains(err.Error(), "did not plan") {
		t.Fatalf("a foreign Cline entry was adopted: %v", err)
	}
}
