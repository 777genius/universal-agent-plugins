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
	if binding == nil {
		return domain.NativeIdentityObservation{State: domain.NativeIdentityIndeterminate}, fmt.Errorf("existing native binding is missing")
	}
	if err := observer.verifyRecordedComponents(ctx, client, plan, *binding); err != nil {
		return domain.NativeIdentityObservation{State: domain.NativeIdentityIndeterminate}, err
	}
	// Project collision discovery was already performed by the prepared
	// observer. User native-config adapters can inspect without launching.
	if plan.Scope != domain.ScopeUser {
		return observed, nil
	}
	if recorded, ok := clients.As[clients.RecordedRegistryInspector](observer.Registry, client.ClientID); ok {
		finding, err := recorded.InspectRecordedRegistry(ctx, client, plan, *binding)
		if err != nil {
			return domain.NativeIdentityObservation{State: domain.NativeIdentityIndeterminate}, err
		}
		if finding == clients.RegistryClear && !requiresRecordedRegistration(*binding) {
			return observed, nil
		}
		if finding != clients.RegistryExpected {
			return domain.NativeIdentityObservation{State: domain.NativeIdentityIndeterminate}, fmt.Errorf("existing native configuration does not match its ownership receipts")
		}
		observed.NativeDiscoveryState = domain.NativeIdentityManaged
		observed.NativeDiscoveryReconciled = true
		return observed, nil
	}
	if plan.SelectedDelivery.EffectiveTraitsForScope(client.ClientID, plan.Scope).LifecycleKind != domain.LifecycleNativeConfig {
		return observed, nil
	}
	inspector, ok := clients.As[clients.RegistryInspector](observer.Registry, client.ClientID)
	if !ok || inspector.UsesNativeRegistryExecutable() {
		return domain.NativeIdentityObservation{State: domain.NativeIdentityIndeterminate}, fmt.Errorf("existing native configuration cannot be verified without launching the client")
	}
	observed, err = observer.ObserveNativeIdentity(ctx, client, plan, binding)
	if err == nil && len(domain.ClientNativeObjects(binding.NativeObjects)) != 0 && !observed.NativeDiscoveryReconciled {
		return domain.NativeIdentityObservation{State: domain.NativeIdentityIndeterminate}, fmt.Errorf("existing native configuration does not match its ownership receipts")
	}
	return observed, err
}

// A genuinely prepared/manual binding without recorded registration may stay
// prepared. Installed or active bindings need positive local registry evidence.
func requiresRecordedRegistration(binding domain.ClientBinding) bool {
	return len(domain.ClientNativeObjects(binding.NativeObjects)) != 0 ||
		binding.Activation == domain.ActivationActive ||
		binding.Verification == domain.VerificationInstalled || binding.Verification == domain.VerificationRuntime
}

func (observer continuationIdentityObserver) verifyRecordedComponents(ctx context.Context, client domain.DetectedClient, plan domain.DeliveryPlan, binding domain.ClientBinding) error {
	if verifier, ok := clients.As[clients.RecordedComponentVerifier](observer.Registry, client.ClientID); ok {
		return verifier.VerifyRecordedComponents(ctx, client, plan, binding)
	}
	return nil
}
