package providers

import (
	"context"
	"fmt"
	"reflect"
	"sort"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/ports"
)

var (
	_ ports.InterruptedAttemptConfirmer = Activator{}
	_ ports.NativeObjectProber          = Activator{}
)

// ConfirmsInterruptedAttempt reports whether a native attempt left by a killed
// run can be confirmed in this scope: by the client's own confirmer, or by the
// shared plan-based confirmer when the client probes its native objects.
func (activator Activator) ConfirmsInterruptedAttempt(id domain.ClientID, scope domain.InstallScope) bool {
	if _, ok := activator.interruptedAttemptConfirmer(id, scope); ok {
		return true
	}
	return activator.RecoversFromAttemptPlan(id, scope)
}

// ConfirmInterruptedAttempt delegates to the client's own confirmer, or settles
// the attempt from its recorded plan; see ports.InterruptedAttemptConfirmer.
func (activator Activator) ConfirmInterruptedAttempt(ctx context.Context, request domain.ActivationRequest) (domain.ActivationOutcome, error) {
	id, scope := request.Client.ClientID, request.Plan.Scope
	if confirmer, ok := activator.interruptedAttemptConfirmer(id, scope); ok {
		return confirmer.ConfirmInterruptedAttempt(ctx, activator.env(id), request)
	}
	if activator.RecoversFromAttemptPlan(id, scope) {
		return activator.confirmPlannedAttempt(ctx, request)
	}
	return domain.ActivationOutcome{NativeEffect: domain.NativeEffectUncertain}, fmt.Errorf("%s cannot confirm an interrupted client change in %s scope", id, scope)
}

// RecoversFromAttemptPlan reports that the shared confirmer settles this
// client's attempts. A client's own confirmer always takes precedence.
func (activator Activator) RecoversFromAttemptPlan(id domain.ClientID, scope domain.InstallScope) bool {
	if _, own := activator.interruptedAttemptConfirmer(id, scope); own {
		return false
	}
	_, ok := activator.nativeObjectProbe(id, scope)
	return ok
}

// ProbeNativeObject reads one native object through the client's probe.
func (activator Activator) ProbeNativeObject(ctx context.Context, request domain.ActivationRequest, object domain.NativeObjectOwnership) (domain.NativeObjectPresence, error) {
	probe, ok := activator.nativeObjectProbe(request.Client.ClientID, request.Plan.Scope)
	if !ok {
		return "", fmt.Errorf("%s cannot probe native objects in %s scope", request.Client.ClientID, request.Plan.Scope)
	}
	return probe.ProbeNativeObject(ctx, activator.env(request.Client.ClientID), request, object)
}

// confirmPlannedAttempt is the shared confirmer. Only the recorded plan and a
// read-only probe of every planned and recorded object decide the ownership;
// an attempt without a plan, or with any object whose state needs a guess,
// stays open. The outcome never claims activation: the repair that follows
// rolls the installed package forward through the ordinary activation.
func (activator Activator) confirmPlannedAttempt(ctx context.Context, request domain.ActivationRequest) (domain.ActivationOutcome, error) {
	outcome := shared.StartedActivation(request)
	outcome.Activation, outcome.Verification = domain.ActivationFailed, domain.VerificationFailed
	outcome.NativeEffect = domain.NativeEffectUncertain
	outcome.NativeObjects = append([]domain.NativeObjectOwnership(nil), request.PreviousNativeObjects...)
	if err := shared.ActivationIdentityMismatch(request); err != nil {
		return outcome, err
	}
	if request.InterruptedPlan == nil {
		return outcome, fmt.Errorf("this attempt has no recorded plan (an interrupted removal, a run started by an older agentplugins, or a run killed before its plan was saved), so it needs manual recovery")
	}
	owned, err := domain.SettleInterruptedAttempt(*request.InterruptedPlan, request.PreviousNativeObjects, func(object domain.NativeObjectOwnership) (domain.NativeObjectPresence, error) {
		return activator.ProbeNativeObject(ctx, request, object)
	})
	if err != nil {
		return outcome, err
	}
	outcome.NativeEffect = domain.NativeEffectCommitted
	if reflect.DeepEqual(owned, ownedNativeObjects(request.PreviousNativeObjects)) {
		outcome.NativeEffect = domain.NativeEffectUnchanged
	}
	outcome.NativeObjects = owned
	return outcome, nil
}

// ownedNativeObjects is the recorded ownership without the package directory,
// in the order SettleInterruptedAttempt returns it.
func ownedNativeObjects(objects []domain.NativeObjectOwnership) []domain.NativeObjectOwnership {
	var result []domain.NativeObjectOwnership
	for _, object := range objects {
		if object.Kind != "managed_package_directory" {
			result = append(result, object)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ObjectID < result[j].ObjectID })
	return result
}

func (activator Activator) interruptedAttemptConfirmer(id domain.ClientID, scope domain.InstallScope) (clients.InterruptedAttemptConfirmer, bool) {
	if activator.requireRegistry() != nil {
		return nil, false
	}
	confirmer, ok := clients.As[clients.InterruptedAttemptConfirmer](activator.Registry, id)
	return confirmer, ok && confirmer.ConfirmsInterruptedAttempt(scope)
}

func (activator Activator) nativeObjectProbe(id domain.ClientID, scope domain.InstallScope) (clients.NativeObjectProbe, bool) {
	if activator.requireRegistry() != nil {
		return nil, false
	}
	probe, ok := clients.As[clients.NativeObjectProbe](activator.Registry, id)
	return probe, ok && probe.ProbesNativeObjects(scope)
}
