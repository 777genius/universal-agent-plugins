package usecase

import (
	"context"
	"errors"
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
	// AttemptConfirmable: the client's own confirmer; repair or remove with
	// --yes settles it first.
	AttemptConfirmable
	// AttemptPlanMissing: the client is settled from a recorded plan, and this
	// attempt has none that agentplugins can use.
	AttemptPlanMissing
	// AttemptPlanRecorded: repair or remove with --yes settles it first from
	// its recorded plan. Only an install, update or repair records a plan, so
	// such an attempt is never an interrupted removal.
	AttemptPlanRecorded
)

// Confirmable reports that repair or remove with --yes settles the attempt
// before it plans anything.
func (confirmation InterruptedAttemptConfirmation) Confirmable() bool {
	return confirmation == AttemptConfirmable || confirmation == AttemptPlanRecorded
}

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
	return AttemptPlanRecorded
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
		return fmt.Errorf("native attempt %s has no recorded plan: it is %s; agentplugins does not settle it by guessing, so it needs manual recovery", binding.NativeActivationAttempt, domain.NativeAttemptPlanMissingCauses)
	}
	request.InterruptedPlan = plan
	return nil
}

// recordAttemptPlan runs after a bare attempt was persisted and before its
// first native write. It records the exact planned projection and which
// planned objects that were not owned are absent right now. A failure records
// no plan, which leaves the attempt with manual recovery, and is returned so
// that an activation whose attempt stays open can say why. It never stops the
// activation itself: the plan only matters after a crash.
func (service Service) recordAttemptPlan(ctx context.Context, request domain.ActivationRequest) error {
	identity := request.NativeAttempt
	if service.AttemptPlans == nil || identity.OperationID == "" || !request.Plan.SelectedDelivery.IsZero() ||
		!service.recoversFromAttemptPlan(request.Client.ClientID, request.Plan.Scope) {
		return nil
	}
	unsaved := func(err error) error {
		return fmt.Errorf("the recovery plan of native attempt %s was not saved, so repair cannot settle this attempt and it needs manual recovery: %w", identity.OperationID, err)
	}
	binding, err := service.activationBinding(identity.InstallationID, identity.BindingID)
	if err != nil {
		return unsaved(err)
	}
	if binding.NativeActivationAttempt != identity.OperationID || binding.PendingNativeIntent != nil {
		return unsaved(errors.New("the binding no longer holds this bare attempt"))
	}
	plan := domain.NativeAttemptPlan{Version: domain.NativeAttemptPlanVersion, AttemptID: identity.OperationID, InstallationID: identity.InstallationID,
		BindingID: identity.BindingID, ClientID: binding.ClientID, Scope: binding.Scope}
	prober, _ := service.Activator.(ports.NativeObjectProber)
	for _, object := range domain.ClientNativeObjects(request.Delivery.NativeObjects) {
		plan.Planned = append(plan.Planned, object)
		if ownsNativeObject(binding, object) {
			continue
		}
		presence, err := prober.ProbeNativeObject(ctx, request, object)
		if err != nil {
			return unsaved(err)
		}
		if presence == domain.NativeObjectAbsent {
			plan.AbsentBefore = append(plan.AbsentBefore, object.ObjectID)
		}
	}
	if err := service.AttemptPlans.SaveAttemptPlan(plan); err != nil {
		return unsaved(err)
	}
	return nil
}

// ownsNativeObject reports that the binding records this very object: the
// same ObjectID at the same client location. A record that only shares the
// id names another object, which still needs an absence proof.
func ownsNativeObject(binding domain.ClientBinding, object domain.NativeObjectOwnership) bool {
	for _, owned := range binding.NativeObjects {
		if owned.ObjectID == object.ObjectID && owned.SharesNativeLocation(object) {
			return true
		}
	}
	return false
}

// withUnsavedAttemptPlan adds an unsaved recovery plan to the error of an
// activation whose bare attempt stays open, the only case in which a later
// repair would have needed the plan. A certain outcome closes the attempt, so
// the plan no longer matters and the error is returned as it is.
func withUnsavedAttemptPlan(outcome domain.ActivationOutcome, err, unsaved error) error {
	if err == nil || unsaved == nil || outcome.NativeEffect == domain.NativeEffectCommitted || outcome.NativeEffect == domain.NativeEffectUnchanged {
		return err
	}
	return errors.Join(err, unsaved)
}

// forgetAttemptPlan drops the plan of an attempt the state no longer holds.
// A plan left behind by a failed delete or a crash right after the state
// write is inert: it is only ever read for the binding whose open attempt
// carries the same random identity, and nothing else reads that directory.
func (service Service) forgetAttemptPlan(attemptID string) {
	if service.AttemptPlans != nil && attemptID != "" {
		_ = service.AttemptPlans.DeleteAttemptPlan(attemptID)
	}
}
