package codex

import (
	"context"
	"fmt"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

var _ clients.RecordedComponentVerifier = (*Adapter)(nil)

// VerifyRecordedComponents requires the exact installed project components,
// unlike collision inspection which deliberately allows missing owned objects
// so that ordinary repair can restore them. User plugins use the existing
// separate recorded registry proof.
func (*Adapter) VerifyRecordedComponents(ctx context.Context, client domain.DetectedClient, plan domain.DeliveryPlan, binding domain.ClientBinding) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if client.ClientID != domain.ClientCodex || plan.ClientID != domain.ClientCodex ||
		binding.ClientID != string(domain.ClientCodex) || binding.Scope != string(plan.Scope) ||
		binding.TargetLocator != plan.ActivePath || binding.PhysicalArtifact != plan.PhysicalArtifactID {
		return fmt.Errorf("recorded Codex component identity differs")
	}
	if plan.Scope == domain.ScopeUser {
		return nil
	}
	root, err := codexProjectPlanRoot(client, plan)
	if err != nil {
		return err
	}
	if err := ValidateBindingProfile(root, binding); err != nil {
		return err
	}
	if err := verifyCodexProjectObjects(root, binding.NativeObjects, false, nativeconfig.New()); err != nil {
		return err
	}
	return ctx.Err()
}
