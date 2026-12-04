package goose

import (
	"context"
	"errors"
	"fmt"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

var (
	_ clients.Lifecycle             = (*Adapter)(nil)
	_ clients.AutomaticActivator    = (*Adapter)(nil)
	_ clients.ActivationPreflighter = (*Adapter)(nil)
	_ clients.RegistryInspector     = (*Adapter)(nil)
)

func (*Adapter) AutomaticallyActivates(_ clients.Env, req domain.ActivationRequest) bool {
	return req.Plan.InstallIntent == domain.InstallIntentAutomatic && req.Plan.NativeRegistryRoot != ""
}

// activationLayout validates one activation request and returns its layout
// with the previous and desired receipts. Group preflight runs before staging,
// so the delivery identity is checked only once a staged delivery exists.
func activationLayout(req domain.ActivationRequest) (layout shared.ProjectComponents, previous, desired []domain.NativeObjectOwnership, err error) {
	if req.Plan.ClientID != domain.ClientGoose || req.Client.ClientID != domain.ClientGoose {
		return layout, nil, nil, fmt.Errorf("goose selected client identity differs")
	}
	if req.Delivery.ClientID != "" || req.Delivery.ActivePath != "" {
		if err := shared.ActivationIdentityMismatch(req); err != nil {
			return layout, nil, nil, err
		}
		if req.Delivery.ActivePath != req.Plan.ActivePath {
			return layout, nil, nil, fmt.Errorf("goose staged delivery path differs")
		}
	}
	if req.ActivationComplete {
		return layout, nil, nil, fmt.Errorf("goose runtime activation cannot be attested by the installer")
	}
	if layout, err = components(req.Plan, req.Delivery.ActivePath); err != nil {
		return layout, nil, nil, err
	}
	if desired, err = ownedObjects(req.Delivery.NativeObjects); err != nil {
		return layout, nil, nil, err
	}
	if previous, err = ownedObjects(req.PreviousNativeObjects); err != nil {
		return layout, nil, nil, err
	}
	if err := layout.ValidateObjects(previous); err != nil {
		return layout, nil, nil, err
	}
	return layout, previous, desired, layout.ValidateObjects(desired)
}

func (*Adapter) PreflightActivation(env clients.Env, req domain.ActivationRequest) error {
	if _, _, _, err := activationLayout(req); err != nil {
		return err
	}
	return env.NativeConfig.RequireFileIO()
}

func (*Adapter) UsesNativeRegistryExecutable() bool { return false }

func (*Adapter) InspectNativeRegistry(ctx context.Context, env clients.Env, client domain.DetectedClient, plan domain.DeliveryPlan, binding *domain.ClientBinding) (clients.RegistryFinding, error) {
	if err := ctx.Err(); err != nil {
		return clients.RegistryIndeterminate, err
	}
	if client.ClientID != domain.ClientGoose || plan.ClientID != domain.ClientGoose {
		return clients.RegistryIndeterminate, fmt.Errorf("goose native observation client identity differs")
	}
	if client.ConfigRoot != plan.NativeRegistryRoot {
		return clients.RegistryIndeterminate, fmt.Errorf("goose profile authority differs from the native registry")
	}
	layout, err := components(plan, "")
	if err != nil {
		return clients.RegistryIndeterminate, err
	}
	for _, component := range plan.Components {
		native := component.Kind == domain.ComponentSkill || component.Kind == domain.ComponentMCPServer
		if !native || component.Support == domain.SupportUnsupported {
			return clients.RegistryIndeterminate, fmt.Errorf("goose native observation cannot inspect an unsupported component")
		}
	}
	if binding != nil {
		owned, err := ownedObjects(binding.NativeObjects)
		if err != nil {
			return clients.RegistryIndeterminate, err
		}
		snapshot := *binding
		snapshot.NativeObjects = owned
		binding = &snapshot
	}
	return layout.Inspect(plan.Components, binding, env.NativeConfig)
}

func (*Adapter) Activate(ctx context.Context, env clients.Env, req domain.ActivationRequest) (domain.ActivationOutcome, error) {
	if err := ctx.Err(); err != nil {
		return domain.ActivationOutcome{}, err
	}
	if err := shared.ActivationIdentityMismatch(req); err != nil {
		return domain.ActivationOutcome{}, err
	}
	layout, previous, desired, err := activationLayout(req)
	if err != nil {
		return domain.ActivationOutcome{}, err
	}
	if err := env.NativeConfig.RequireFileIO(); err != nil {
		return domain.ActivationOutcome{}, err
	}
	outcome, err := shared.CompleteNativeConfigActivation(ctx, req, shared.NativeConfigActivation{
		Automatic:         req.Plan.InstallIntent == domain.InstallIntentAutomatic,
		UnavailableAction: "Select automatic installation for owned Goose extensions and Skills",
		RepairAction:      "Repair UAP-managed Goose extensions and Skills",
		RetryAction:       "Retry the Goose installation after restoring ownership",
		CompletedAction:   "Start a new Goose session to load the installed extensions and Skills",
		Verify: func() error {
			return layout.Verify(desired, false, env.NativeConfig)
		},
		Activate: func(ctx context.Context, _ domain.ActivationRequest) error {
			servers, err := shared.StagedSelectionServers(req.Delivery.ActivePath, desired, mcpKind)
			if err != nil {
				return &shared.NativeEffectError{Effect: domain.NativeEffectUnchanged, Err: err}
			}
			return (shared.ProjectComponentMutation{
				Layout: layout, ActivePath: req.Delivery.ActivePath,
				Previous: previous, Desired: desired,
				Servers: servers, Kernel: env.NativeConfig,
			}).Apply(ctx)
		},
	})
	// Goose reads config.yaml when a session starts; the installer cannot
	// attest that a running session picked the change up.
	if err == nil && outcome.Verification == domain.VerificationInstalled {
		outcome.Activation, outcome.ActivationAttested = domain.ActivationPrepared, false
	}
	return outcome, err
}

func (*Adapter) Deactivate(ctx context.Context, env clients.Env, req domain.DeactivationRequest) (domain.DeactivationOutcome, error) {
	outcome := shared.StartedDeactivation()
	if err := ctx.Err(); err != nil {
		return outcome, err
	}
	plan := domain.DeliveryPlan{
		ClientID: domain.ClientGoose, Scope: req.TargetContext.Scope,
		TargetContext: req.TargetContext, NativeRegistryRoot: req.NativeRegistryRoot,
	}
	layout, err := components(plan, "")
	if err != nil {
		return outcome, err
	}
	owned, err := ownedObjects(req.NativeObjects)
	if err != nil {
		return outcome, err
	}
	if err := layout.ValidateObjects(owned); err != nil {
		return outcome, err
	}
	if !req.Confirmed {
		outcome.UserActions = append(outcome.UserActions, "Only exact-owned Goose extensions and Skills will be removed; foreign config.yaml settings remain unchanged")
		return outcome, nil
	}
	err = (shared.ProjectComponentMutation{Layout: layout, Previous: owned, Kernel: env.NativeConfig}).Apply(ctx)
	if err != nil {
		var observed *shared.NativeEffectError
		if errors.As(err, &observed) && observed.Effect == domain.NativeEffectUnchanged {
			outcome.NativeEffect = domain.NativeEffectUnchanged
		}
		if !shared.CommittedNativeDeactivationCleanup(&outcome, err) {
			return outcome, err
		}
	}
	outcome.NativeEffect = domain.NativeEffectCommitted
	outcome.ExternalRemovalComplete = true
	outcome.UserActions = append(outcome.UserActions, "Start a new Goose session to stop using the removed extensions and Skills")
	return outcome, nil
}
