package cline

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

func TestRecordedClineProjectComponentsRequireOwnedSkill(t *testing.T) {
	request, env, runner := clineProjectSkillFixture(t)
	plan := request.Plan
	binding := domain.ClientBinding{
		ClientID: string(domain.ClientCline), Scope: string(plan.Scope),
		NativeProfileRoot: plan.NativeRegistryRoot, TargetLocator: plan.ActivePath,
		PhysicalArtifact: plan.PhysicalArtifactID, NativeObjects: request.Delivery.NativeObjects,
	}
	assertRecordedClineSkill(t, request.Client, plan, binding, env)
	if len(runner.command.Argv) != 0 {
		t.Fatal("read-only proof launched Cline")
	}
}

func TestRecordedClineUserComponentsRequireOwnedSkill(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "skills", "owned")
	if err := os.MkdirAll(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "SKILL.md"), []byte("---\nname: owned\ndescription: Inert Skill\n---\nInert instructions.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	digest, err := shared.DigestSkillDirectory(path)
	if err != nil {
		t.Fatal(err)
	}
	client := domain.DetectedClient{ClientID: domain.ClientCline, ConfigRoot: root}
	plan := domain.DeliveryPlan{ClientID: domain.ClientCline, Scope: domain.ScopeUser,
		NativeRegistryRoot: root, ActivePath: filepath.Join(root, "package"), PhysicalArtifactID: "package",
		Components: []domain.ComponentDecision{{Kind: domain.ComponentSkill, Name: "owned", Support: domain.SupportNative}}}
	binding := domain.ClientBinding{
		ClientID: string(domain.ClientCline), Scope: string(plan.Scope),
		NativeProfileRoot: root, TargetLocator: plan.ActivePath, PhysicalArtifact: plan.PhysicalArtifactID,
		NativeObjects: []domain.NativeObjectOwnership{{ObjectID: "cline-skill:owned", Kind: ClineSkillObjectKind,
			LogicalName: "owned", Path: path, ManagedDigest: digest, ProtectionClass: "managed"}},
	}
	assertRecordedClineSkill(t, client, plan, binding, clients.Env{NativeConfig: nativeconfig.New()})
}

func assertRecordedClineSkill(t *testing.T, client domain.DetectedClient, plan domain.DeliveryPlan, binding domain.ClientBinding, env clients.Env) {
	t.Helper()
	adapter := New()
	if err := adapter.VerifyRecordedComponents(t.Context(), client, plan, binding); err != nil {
		t.Fatalf("intact recorded components refused: %v", err)
	}
	if err := os.RemoveAll(binding.NativeObjects[0].Path); err != nil {
		t.Fatal(err)
	}
	finding, err := adapter.InspectNativeRegistry(t.Context(), env, client, plan, &binding)
	if err != nil || (finding != clients.RegistryClear && finding != clients.RegistryExpected) {
		t.Fatalf("ordinary repair collision inspection changed: %v %v", finding, err)
	}
	if err := adapter.VerifyRecordedComponents(t.Context(), client, plan, binding); err == nil {
		t.Fatal("continuation accepted missing recorded Cline Skill")
	}
}
