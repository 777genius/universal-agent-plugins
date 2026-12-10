package gemini

import (
	"context"
	"fmt"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

var _ clients.RecordedComponentVerifier = (*Adapter)(nil)

// VerifyRecordedComponents requires every recorded Gemini Skill and MCP entry
// to remain intact. Collision inspection still allows missing objects for repair.
func (*Adapter) VerifyRecordedComponents(ctx context.Context, client domain.DetectedClient, plan domain.DeliveryPlan, binding domain.ClientBinding) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if client.ClientID != domain.ClientGemini || plan.ClientID != domain.ClientGemini ||
		binding.ClientID != string(domain.ClientGemini) || binding.Scope != string(plan.Scope) ||
		binding.TargetLocator != plan.ActivePath || binding.PhysicalArtifact != plan.PhysicalArtifactID {
		return fmt.Errorf("recorded Gemini component identity differs")
	}
	root, err := geminiInspectionRoot(client, plan)
	if err != nil {
		return err
	}
	kernel := nativeconfig.New()
	if err := validateBindingProfile(root, binding, kernel); err != nil {
		return err
	}
	if err := VerifyGeminiNativeObjects(root, binding.NativeObjects, false, kernel); err != nil {
		return err
	}
	return ctx.Err()
}
