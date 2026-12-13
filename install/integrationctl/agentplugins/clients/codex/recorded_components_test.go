package codex

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

func TestRecordedCodexProjectComponentsRefuseMissingSkill(t *testing.T) {
	env, request, runner := projectDiscoveryFixture(t)
	request.Plan.PhysicalArtifactID = "demo-managed"
	adapter := New()
	if _, err := adapter.Activate(t.Context(), env, request); err != nil {
		t.Fatal(err)
	}
	plan := request.Plan
	binding := domain.ClientBinding{
		ClientID: string(domain.ClientCodex), Scope: string(domain.ScopeProject),
		NativeProfileRoot: plan.NativeRegistryRoot, TargetLocator: plan.ActivePath,
		PhysicalArtifact: plan.PhysicalArtifactID, NativeObjects: request.Delivery.NativeObjects,
	}
	runner.called = false
	if err := adapter.VerifyRecordedComponents(t.Context(), request.Client, plan, binding); err != nil {
		t.Fatalf("intact project projection refused: %v", err)
	}
	if err := os.RemoveAll(filepath.Join(plan.NativeRegistryRoot, ".agents", "skills", "first")); err != nil {
		t.Fatal(err)
	}
	finding, err := adapter.InspectNativeRegistry(t.Context(), env, request.Client, plan, &binding)
	if err != nil || finding != clients.RegistryExpected {
		t.Fatalf("repair collision inspection changed: finding=%v err=%v", finding, err)
	}
	if err := adapter.VerifyRecordedComponents(t.Context(), request.Client, plan, binding); err == nil {
		t.Fatal("continuation accepted a missing recorded Codex project Skill")
	}
	if runner.called {
		t.Fatal("read-only recorded component proof started native discovery")
	}
}
