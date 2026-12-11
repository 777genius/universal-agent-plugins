package qwen

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

func TestRecordedComponentsRefuseMissingSkillDespiteIntactMCP(t *testing.T) {
	for _, scope := range []domain.InstallScope{domain.ScopeUser, domain.ScopeProject} {
		t.Run(string(scope), func(t *testing.T) {
			f := newFixture(t, scope)
			plan := f.plan(scope)
			_, objects, err := f.install(t, plan)
			if err != nil {
				t.Fatal(err)
			}
			client := domain.DetectedClient{ClientID: domain.ClientQwen, ConfigRoot: f.home}
			binding := domain.ClientBinding{
				ClientID: string(domain.ClientQwen), Scope: string(scope), NativeProfileRoot: plan.NativeRegistryRoot,
				TargetLocator: plan.ActivePath, PhysicalArtifact: plan.PhysicalArtifactID, NativeObjects: objects,
			}
			adapter := New()
			if err := adapter.VerifyRecordedComponents(t.Context(), client, plan, binding); err != nil {
				t.Fatalf("intact registration refused: %v", err)
			}
			if err := os.RemoveAll(filepath.Join(plan.NativeRegistryRoot, "skills", "docs")); err != nil {
				t.Fatal(err)
			}
			finding, err := adapter.InspectNativeRegistry(t.Context(), f.env, client, plan, &binding)
			if err != nil || finding != clients.RegistryExpected {
				t.Fatalf("ordinary repair collision inspection changed: finding=%v err=%v", finding, err)
			}
			if err := adapter.VerifyRecordedComponents(t.Context(), client, plan, binding); err == nil {
				t.Fatal("continuation accepted a missing recorded Skill")
			}
		})
	}
}
