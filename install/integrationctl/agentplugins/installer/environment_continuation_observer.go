package installer

import (
	"context"
	"fmt"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/providers"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/transaction"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/usecase"
)

// A continuation must prove existing native configuration, not merely the
// desired projection recomputed from the managed package. Reuse the existing
// registry observer with no executable runner or activation capability.
type continuationIdentityObserver struct {
	providers.NativeIdentityObserver
}

func (e *Engine) continuationObserver(service usecase.Service) continuationIdentityObserver {
	kernel := nativeconfig.New()
	return continuationIdentityObserver{providers.NativeIdentityObserver{
		ProjectRoots: transaction.ProjectRootPublisher{Kernel: service.Kernel},
		Stager:       service.Stager,
		NativeConfig: &kernel,
		Registry:     e.cfg.Registry,
	}}
}

func (observer continuationIdentityObserver) ObservePreparedIdentity(ctx context.Context, client domain.DetectedClient, plan domain.DeliveryPlan, binding *domain.ClientBinding) (domain.NativeIdentityObservation, error) {
	observed, err := observer.NativeIdentityObserver.ObservePreparedIdentity(ctx, client, plan, binding)
	if err != nil || observed.State != domain.NativeIdentityManaged {
		return observed, err
	}
	// Project file-backed registries are already inspected by the prepared
	// observer. User native-config adapters can also inspect their files
	// without launching a client. CLI/manual lanes retain their local proof.
	if plan.Scope != domain.ScopeUser || plan.SelectedDelivery.EffectiveTraitsForScope(client.ClientID, plan.Scope).LifecycleKind != domain.LifecycleNativeConfig {
		return observed, nil
	}
	inspector, ok := clients.As[clients.RegistryInspector](observer.Registry, client.ClientID)
	if !ok || inspector.UsesNativeRegistryExecutable() || binding == nil {
		return domain.NativeIdentityObservation{State: domain.NativeIdentityIndeterminate}, fmt.Errorf("existing native configuration cannot be verified without launching the client")
	}
	observed, err = observer.NativeIdentityObserver.ObserveNativeIdentity(ctx, client, plan, binding)
	if err == nil && len(domain.ClientNativeObjects(binding.NativeObjects)) != 0 && !observed.NativeDiscoveryReconciled {
		return domain.NativeIdentityObservation{State: domain.NativeIdentityIndeterminate}, fmt.Errorf("existing native configuration does not match its ownership receipts")
	}
	return observed, err
}
