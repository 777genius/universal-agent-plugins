package shared

import (
	"context"
	"fmt"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

var _ clients.RecordedComponentVerifier = SettingsClient{}

// VerifyRecordedComponents checks all owned settings and Skill receipts using
// the same exact layout and strict verification as native activation.
func (c SettingsClient) VerifyRecordedComponents(ctx context.Context, client domain.DetectedClient, plan domain.DeliveryPlan, binding domain.ClientBinding) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if client.ClientID != c.Client || plan.ClientID != c.Client ||
		binding.ClientID != string(c.Client) || binding.Scope != string(plan.Scope) ||
		binding.TargetLocator != plan.ActivePath || binding.PhysicalArtifact != plan.PhysicalArtifactID {
		return fmt.Errorf("%s recorded component identity differs", c.Tag)
	}
	root, err := c.NativeRoot(client, plan.TargetContext, plan.NativeRegistryRoot)
	if err != nil {
		return err
	}
	if binding.NativeProfileRoot != "" && binding.NativeProfileRoot != root {
		return fmt.Errorf("%s recorded native root differs from the selected profile", c.Tag)
	}
	if err := c.Layout(plan.Scope, root, plan.ActivePath).Verify(ownedComponents(binding.NativeObjects), false, nativeconfig.New()); err != nil {
		return err
	}
	return ctx.Err()
}
