package gemini_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/gemini"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

func TestRecordedGeminiComponentsRefuseMissingSkill(t *testing.T) {
	for _, scope := range []domain.InstallScope{domain.ScopeUser, domain.ScopeProject} {
		t.Run(string(scope), func(t *testing.T) {
			base := testDirectory(t)
			userRoot := filepath.Join(base, "user", ".gemini")
			projectRoot, root := "", userRoot
			if scope == domain.ScopeProject {
				projectRoot = filepath.Join(base, "project")
				root = filepath.Join(projectRoot, ".gemini")
			}
			skill := ownedSkill(t, root, "# TEST owned skill\n")
			mcp := ownedMCP(t, root)
			client := domain.DetectedClient{ClientID: domain.ClientGemini, ConfigRoot: userRoot}
			target, err := domain.NewTargetContext(scope, projectRoot, userRoot)
			if err != nil {
				t.Fatal(err)
			}
			plan := domain.DeliveryPlan{
				ClientID: domain.ClientGemini, Scope: scope, TargetContext: target,
				NativeRegistryRoot: root, ActivePath: filepath.Join(base, "package"),
				PhysicalArtifactID: "demo-managed",
				Components: []domain.ComponentDecision{
					{Kind: domain.ComponentSkill, Name: skill.LogicalName, Support: domain.SupportNative},
					{Kind: domain.ComponentMCPServer, Name: mcp.LogicalName, Support: domain.SupportNative},
				},
			}
			binding := domain.ClientBinding{
				ClientID: string(domain.ClientGemini), Scope: string(scope), NativeProfileRoot: root,
				TargetLocator: plan.ActivePath, PhysicalArtifact: plan.PhysicalArtifactID,
				NativeObjects: []domain.NativeObjectOwnership{skill, mcp},
			}
			adapter := gemini.New()
			if err := adapter.VerifyRecordedComponents(t.Context(), client, plan, binding); err != nil {
				t.Fatalf("intact projection refused: %v", err)
			}
			if err := os.RemoveAll(skill.Path); err != nil {
				t.Fatal(err)
			}
			env := clients.Env{NativeConfig: nativeconfig.New()}
			finding, err := adapter.InspectNativeRegistry(t.Context(), env, client, plan, &binding)
			if err != nil || finding != clients.RegistryExpected {
				t.Fatalf("repair collision inspection changed: finding=%v err=%v", finding, err)
			}
			if err := adapter.VerifyRecordedComponents(t.Context(), client, plan, binding); err == nil {
				t.Fatal("continuation accepted a missing recorded Gemini Skill")
			}
		})
	}
}
