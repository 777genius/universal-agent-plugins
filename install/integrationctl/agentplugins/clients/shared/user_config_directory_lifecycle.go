package shared

import (
	"context"
	"errors"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

var (
	_ clients.Lifecycle             = (*UserConfigDirectory)(nil)
	_ clients.AutomaticActivator    = (*UserConfigDirectory)(nil)
	_ clients.ActivationPreflighter = (*UserConfigDirectory)(nil)
	_ clients.RegistryInspector     = (*UserConfigDirectory)(nil)
)

func (*UserConfigDirectory) AutomaticallyActivates(_ clients.Env, req domain.ActivationRequest) bool {
	return req.Plan.InstallIntent == domain.InstallIntentAutomatic && req.Plan.NativeRegistryRoot != ""
}

// activationLayout validates one activation request and returns its layout
// with the previous and desired receipts. Group preflight runs before staging,
// so the delivery identity is checked only once a staged delivery exists.
func (dir *UserConfigDirectory) activationLayout(req domain.ActivationRequest) (layout ProjectComponents, previous, desired []domain.NativeObjectOwnership, err error) {
	if req.Plan.ClientID != dir.Client || req.Client.ClientID != dir.Client {
		return layout, nil, nil, dir.fail("selected client identity differs")
	}
	if req.Delivery.ClientID != "" || req.Delivery.ActivePath != "" {
		if err := ActivationIdentityMismatch(req); err != nil {
			return layout, nil, nil, err
		}
		if req.Delivery.ActivePath != req.Plan.ActivePath {
			return layout, nil, nil, dir.fail("staged delivery path differs")
		}
	}
	if req.ActivationComplete {
		return layout, nil, nil, dir.fail("runtime activation cannot be attested by the installer")
	}
	if layout, err = dir.Layout(req.Plan, req.Delivery.ActivePath); err != nil {
		return layout, nil, nil, err
	}
	if desired, err = dir.ownedObjects(req.Delivery.NativeObjects); err != nil {
		return layout, nil, nil, err
	}
	if previous, err = dir.ownedObjects(req.PreviousNativeObjects); err != nil {
		return layout, nil, nil, err
	}
	if err := layout.ValidateObjects(previous); err != nil {
		return layout, nil, nil, err
	}
	return layout, previous, desired, layout.ValidateObjects(desired)
}

func (dir *UserConfigDirectory) PreflightActivation(env clients.Env, req domain.ActivationRequest) error {
	layout, _, _, err := dir.activationLayout(req)
	if err != nil {
		return err
	}
	if dir.Preflight != nil {
		if err := dir.Preflight(layout, req.Plan); err != nil {
			return err
		}
	}
	return env.NativeConfig.RequireFileIO()
}

func (*UserConfigDirectory) UsesNativeRegistryExecutable() bool { return false }

func (dir *UserConfigDirectory) InspectNativeRegistry(ctx context.Context, env clients.Env, client domain.DetectedClient, plan domain.DeliveryPlan, binding *domain.ClientBinding) (clients.RegistryFinding, error) {
	if err := ctx.Err(); err != nil {
		return clients.RegistryIndeterminate, err
	}
	if client.ClientID != dir.Client || plan.ClientID != dir.Client {
		return clients.RegistryIndeterminate, dir.fail("native observation client identity differs")
	}
	if client.ConfigRoot != plan.NativeRegistryRoot {
		return clients.RegistryIndeterminate, dir.fail("profile authority differs from the native registry")
	}
	layout, err := dir.Layout(plan, "")
	if err != nil {
		return clients.RegistryIndeterminate, err
	}
	for _, component := range plan.Components {
		if !nativeComponent(component) {
			return clients.RegistryIndeterminate, dir.fail("native observation cannot inspect an unsupported component")
		}
	}
	if binding != nil {
		owned, err := dir.ownedObjects(binding.NativeObjects)
		if err != nil {
			return clients.RegistryIndeterminate, err
		}
		snapshot := *binding
		snapshot.NativeObjects = owned
		binding = &snapshot
	}
	return layout.Inspect(plan.Components, binding, env.NativeConfig)
}

func (dir *UserConfigDirectory) Activate(ctx context.Context, env clients.Env, req domain.ActivationRequest) (domain.ActivationOutcome, error) {
	if err := ctx.Err(); err != nil {
		return domain.ActivationOutcome{}, err
	}
	if err := ActivationIdentityMismatch(req); err != nil {
		return domain.ActivationOutcome{}, err
	}
	layout, previous, desired, err := dir.activationLayout(req)
	if err != nil {
		return domain.ActivationOutcome{}, err
	}
	if err := env.NativeConfig.RequireFileIO(); err != nil {
		return domain.ActivationOutcome{}, err
	}
	outcome, err := CompleteNativeConfigActivation(ctx, req, NativeConfigActivation{
		Automatic:         req.Plan.InstallIntent == domain.InstallIntentAutomatic,
		UnavailableAction: dir.Text.UnavailableAction,
		RepairAction:      dir.Text.RepairAction,
		RetryAction:       dir.Text.RetryAction,
		CompletedAction:   dir.Text.CompletedAction,
		Verify: func() error {
			return layout.Verify(desired, false, env.NativeConfig)
		},
		Activate: func(ctx context.Context, _ domain.ActivationRequest) error {
			servers, err := StagedSelectionServers(req.Delivery.ActivePath, desired, dir.MCPKind)
			if err != nil {
				return &NativeEffectError{Effect: domain.NativeEffectUnchanged, Err: err}
			}
			return (ProjectComponentMutation{
				Layout: layout, ActivePath: req.Delivery.ActivePath,
				Previous: previous, Desired: desired,
				Servers: servers, Kernel: env.NativeConfig,
			}).Apply(ctx)
		},
	})
	// The client reads its config when a session starts; the installer cannot
	// attest that a running session picked the change up.
	if err == nil && outcome.Verification == domain.VerificationInstalled {
		outcome.Activation, outcome.ActivationAttested = domain.ActivationPrepared, false
	}
	return outcome, err
}

func (dir *UserConfigDirectory) Deactivate(ctx context.Context, env clients.Env, req domain.DeactivationRequest) (domain.DeactivationOutcome, error) {
	outcome := StartedDeactivation()
	if err := ctx.Err(); err != nil {
		return outcome, err
	}
	plan := domain.DeliveryPlan{
		ClientID: dir.Client, Scope: req.TargetContext.Scope,
		TargetContext: req.TargetContext, NativeRegistryRoot: req.NativeRegistryRoot,
	}
	layout, err := dir.Layout(plan, "")
	if err != nil {
		return outcome, err
	}
	owned, err := dir.ownedObjects(req.NativeObjects)
	if err != nil {
		return outcome, err
	}
	if err := layout.ValidateObjects(owned); err != nil {
		return outcome, err
	}
	if !req.Confirmed {
		outcome.UserActions = append(outcome.UserActions, dir.Text.RemovalNotice)
		return outcome, nil
	}
	err = (ProjectComponentMutation{Layout: layout, Previous: owned, Kernel: env.NativeConfig}).Apply(ctx)
	if err != nil {
		var observed *NativeEffectError
		if errors.As(err, &observed) && observed.Effect == domain.NativeEffectUnchanged {
			outcome.NativeEffect = domain.NativeEffectUnchanged
		}
		if !CommittedNativeDeactivationCleanup(&outcome, err) {
			return outcome, err
		}
	}
	outcome.NativeEffect = domain.NativeEffectCommitted
	outcome.ExternalRemovalComplete = true
	outcome.UserActions = append(outcome.UserActions, dir.Text.RemovedAction)
	return outcome, nil
}
