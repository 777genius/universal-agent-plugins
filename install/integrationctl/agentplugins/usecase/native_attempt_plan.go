package usecase

import (
	"context"
	"fmt"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/ports"
)

// InterruptedAttemptConfirmation is how a journal-free native attempt left by
// a killed run can be settled.
type InterruptedAttemptConfirmation int

const (
	// AttemptNotConfirmable: the client has no read-only confirmation.
	AttemptNotConfirmable InterruptedAttemptConfirmation = iota
	// AttemptConfirmable: repair or remove with --yes settles it first.
	AttemptConfirmable
	// AttemptPlanMissing: the client is settled from a recorded plan, and this
	// attempt has none that agentplugins can use.
	AttemptPlanMissing
)

// InterruptedAttemptConfirmation reports how the binding's open attempt can
// be settled. It only reads.
func (service Service) InterruptedAttemptConfirmation(installationID string, binding domain.ClientBinding) InterruptedAttemptConfirmation {
	id, scope := domain.ClientID(binding.ClientID), domain.InstallScope(binding.Scope)
	confirmer, ok := service.Activator.(ports.InterruptedAttemptConfirmer)
	if !ok || !confirmer.ConfirmsInterruptedAttempt(id, scope) {
		return AttemptNotConfirmable
	}
	if !service.recoversFromAttemptPlan(id, scope) {
		return AttemptConfirmable
	}
	if plan, err := service.attemptPlanFor(installationID, binding); err != nil || plan == nil {
		return AttemptPlanMissing
	}
	return AttemptConfirmable
}

func (service Service) recoversFromAttemptPlan(id domain.ClientID, scope domain.InstallScope) bool {
	prober, ok := service.Activator.(ports.NativeObjectProber)
	return ok && prober.RecoversFromAttemptPlan(id, scope)
}

// attemptPlanFor returns the plan recorded for the binding's open attempt, or
// nil when there is none. A plan for another attempt or binding is an error.
func (service Service) attemptPlanFor(installationID string, binding domain.ClientBinding) (*domain.NativeAttemptPlan, error) {
	if service.AttemptPlans == nil || binding.NativeActivationAttempt == "" {
		return nil, nil
	}
	plan, found, err := service.AttemptPlans.LoadAttemptPlan(binding.NativeActivationAttempt)
	if err != nil || !found {
		return nil, err
	}
	if err := plan.Matches(installationID, binding); err != nil {
		return nil, err
	}
	return &plan, nil
}

// requireAttemptPlan supplies the recorded plan to the shared confirmer. An
// attempt without one is never settled by guessing.
func (service Service) requireAttemptPlan(installationID string, binding domain.ClientBinding, request *domain.ActivationRequest) error {
	if !service.recoversFromAttemptPlan(request.Client.ClientID, request.Plan.Scope) {
		return nil
	}
	plan, err := service.attemptPlanFor(installationID, binding)
	if err != nil {
		return fmt.Errorf("the recorded plan of native attempt %s is unusable: %w; it needs manual recovery", binding.NativeActivationAttempt, err)
	}
	if plan == nil {
		return fmt.Errorf("native attempt %s has no recorded plan (an interrupted removal, a run started by an older agentplugins, or a run killed before its plan was saved); agentplugins does not settle it by guessing, so it needs manual recovery", binding.NativeActivationAttempt)
	}
	request.InterruptedPlan = plan
	return nil
}

// recordAttemptPlan runs after a bare attempt was persisted and before its
// first native write. It records the exact planned projection and which
// planned objects that were not owned are absent right now. Any failure
// records no plan, which leaves the attempt with manual recovery; it never
// stops the activation itself.
func (service Service) recordAttemptPlan(ctx context.Context, request domain.ActivationRequest) {
	identity := request.NativeAttempt
	if service.AttemptPlans == nil || identity.OperationID == "" || !request.Plan.SelectedDelivery.IsZero() ||
		!service.recoversFromAttemptPlan(request.Client.ClientID, request.Plan.Scope) {
		return
	}
	binding, err := service.activationBinding(identity.InstallationID, identity.BindingID)
	if err != nil || binding.NativeActivationAttempt != identity.OperationID || binding.PendingNativeIntent != nil {
		return
	}
	plan := domain.NativeAttemptPlan{Version: domain.NativeAttemptPlanVersion, AttemptID: identity.OperationID, InstallationID: identity.InstallationID,
		BindingID: identity.BindingID, ClientID: binding.ClientID, Scope: binding.Scope}
	owned := map[string]bool{}
	for _, object := range binding.NativeObjects {
		owned[object.ObjectID] = true
	}
	prober, _ := service.Activator.(ports.NativeObjectProber)
	for _, object := range request.Delivery.NativeObjects {
		if object.Kind == "managed_package_directory" {
			continue
		}
		plan.Planned = append(plan.Planned, object)
		if owned[object.ObjectID] {
			continue
		}
		presence, err := prober.ProbeNativeObject(ctx, request, object)
		if err != nil {
			return
		}
		if presence == domain.NativeObjectAbsent {
			plan.AbsentBefore = append(plan.AbsentBefore, object.ObjectID)
		}
	}
	_ = service.AttemptPlans.SaveAttemptPlan(plan)
}

// forgetAttemptPlan drops the plan of an attempt the state no longer holds.
// A plan left behind by a failed delete is inert: it is only ever read for
// the binding whose open attempt carries the same random identity.
func (service Service) forgetAttemptPlan(attemptID string) {
	if service.AttemptPlans != nil && attemptID != "" {
		_ = service.AttemptPlans.DeleteAttemptPlan(attemptID)
	}
}
