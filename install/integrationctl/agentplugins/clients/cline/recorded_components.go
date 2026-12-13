package cline

import (
	"context"
	"fmt"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

var _ clients.RecordedComponentVerifier = (*Adapter)(nil)

// VerifyRecordedComponents requires all recorded Cline components to exist.
// Collision inspection deliberately tolerates missing owned components for repair.
func (adapter *Adapter) VerifyRecordedComponents(ctx context.Context, client domain.DetectedClient, plan domain.DeliveryPlan, binding domain.ClientBinding) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if client.ClientID != domain.ClientCline || plan.ClientID != domain.ClientCline ||
		binding.ClientID != string(domain.ClientCline) || binding.Scope != string(plan.Scope) ||
		binding.TargetLocator != plan.ActivePath || binding.PhysicalArtifact != plan.PhysicalArtifactID {
		return fmt.Errorf("recorded Cline component identity differs")
	}
	kernel := nativeconfig.New()
	if clineProjectSelected(plan) {
		root, err := clineProjectPlanRoot(client, plan)
		if err != nil {
			return err
		}
		if err := adapter.ValidateBindingProfile(root, binding); err != nil {
			return err
		}
		if err := clineProjectComponents(root).Verify(clineProjectOwned(binding.NativeObjects), false, kernel); err != nil {
			return err
		}
		return ctx.Err()
	}
	if plan.Scope != domain.ScopeUser || client.ConfigRoot == "" || client.ConfigRoot != plan.NativeRegistryRoot ||
		binding.NativeProfileRoot != client.ConfigRoot {
		return fmt.Errorf("recorded Cline user profile differs")
	}
	if err := VerifyClineNativeObjects(client.ConfigRoot, binding.NativeObjects, false, kernel); err != nil {
		return err
	}
	return ctx.Err()
}
