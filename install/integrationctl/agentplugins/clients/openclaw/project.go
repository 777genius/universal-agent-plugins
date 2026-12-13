package openclaw

import (
	"context"
	"fmt"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// Project checks authored references before the shared projection binds local
// paths. Resolved paths can contain literal reference-like text themselves.
func (adapter *Adapter) Project(ctx context.Context, in clients.ProjectionInput) ([]domain.NativeObjectOwnership, error) {
	if err := validateAuthoredReferences(in.Envelope, in.Plan); err != nil {
		return nil, err
	}
	return adapter.UserConfigDirectory.Project(ctx, in)
}

func (adapter *Adapter) ProjectActiveNative(ctx context.Context, root string, envelope domain.PackageEnvelope, plan domain.DeliveryPlan, data string) ([]domain.NativeObjectOwnership, error) {
	if err := validateAuthoredReferences(envelope, plan); err != nil {
		return nil, err
	}
	return adapter.UserConfigDirectory.ProjectActiveNative(ctx, root, envelope, plan, data)
}

func validateAuthoredReferences(envelope domain.PackageEnvelope, plan domain.DeliveryPlan) error {
	for _, name := range shared.SupportedMCPNames(plan) {
		if err := nativeconfig.ValidateOpenClawReferences(envelope.MCP.Servers[name].Decoded); err != nil {
			return fmt.Errorf("OpenClaw MCP server %q: %w", name, err)
		}
	}
	return nil
}
