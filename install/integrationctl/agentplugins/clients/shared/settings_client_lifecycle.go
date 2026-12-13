package shared

import (
	"context"
	"errors"
	"fmt"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// AutomaticallyActivates reports that Activate writes the owned files for
// this exact request.
func (SettingsClient) AutomaticallyActivates(_ clients.Env, request domain.ActivationRequest) bool {
	return request.Plan.InstallIntent == domain.InstallIntentAutomatic && HasNativeConfigRoot(request)
}

// PreflightActivation runs before staging as well as before activation, so a
// delivery is checked only once it exists.
func (c SettingsClient) PreflightActivation(env clients.Env, request domain.ActivationRequest) error {
	root, err := c.NativeRoot(request.Client, request.Plan.TargetContext, request.Plan.NativeRegistryRoot)
	if err != nil {
		return err
	}
	if (request.Plan.Scope == domain.ScopeProject) != (request.Plan.TargetContext.Scope == domain.ScopeProject) {
		return fmt.Errorf("%s plan scope differs from its target context", c.Tag)
	}
	if request.ActivationComplete {
		return fmt.Errorf("%s files are verified directly; an activation attestation is not accepted", c.Tag)
	}
	if request.Delivery.ClientID != "" {
		if err := ActivationIdentityMismatch(request); err != nil {
			return err
		}
	}
	if request.Delivery.ActivePath != "" && request.Delivery.ActivePath != request.Plan.ActivePath {
		return fmt.Errorf("%s delivered package differs from the planned package", c.Tag)
	}
	layout := c.Layout(request.Plan.Scope, root, request.Plan.ActivePath)
	if err := layout.ValidateObjects(ownedComponents(request.PreviousNativeObjects)); err != nil {
		return err
	}
	if err := layout.ValidateObjects(ownedComponents(request.Delivery.NativeObjects)); err != nil {
		return err
	}
	return env.NativeConfig.RequireFileIO()
}

// Activate installs, replaces or verifies the owned Skill directories and MCP
// entries. Foreign settings, comments and unrelated servers are preserved.
// Project MCP entries stay Prepared: the client starts them only after the
// user approves them.
func (c SettingsClient) Activate(ctx context.Context, env clients.Env, request domain.ActivationRequest) (domain.ActivationOutcome, error) {
	if err := ActivationIdentityMismatch(request); err != nil {
		return domain.ActivationOutcome{}, err
	}
	if err := c.PreflightActivation(env, request); err != nil {
		return domain.ActivationOutcome{}, err
	}
	root, err := c.NativeRoot(request.Client, request.Plan.TargetContext, request.Plan.NativeRegistryRoot)
	if err != nil {
		return domain.ActivationOutcome{}, err
	}
	layout := c.Layout(request.Plan.Scope, root, request.Delivery.ActivePath)
	previous, desired := ownedComponents(request.PreviousNativeObjects), ownedComponents(request.Delivery.NativeObjects)
	verify := func() error { return layout.Verify(desired, false, env.NativeConfig) }
	if IntactNativeReplacement(request, previous, desired, verify) {
		request.VerifyOnly = true
	}
	outcome, err := CompleteNativeConfigActivation(ctx, request, NativeConfigActivation{
		Automatic:         c.AutomaticallyActivates(env, request),
		UnavailableAction: "select only Skills and MCP servers, then rerun the installation for " + c.Name,
		RepairAction:      "repair the managed " + c.Name + " Skills and MCP entries",
		RetryAction:       "retry the managed " + c.Name + " installation",
		CompletedAction:   c.ReloadAction,
		Verify:            verify,
		Activate: func(ctx context.Context, request domain.ActivationRequest) error {
			servers, err := c.ProjectedServers(request.Delivery.ActivePath, componentNames(desired, layout.MCPKind))
			if err != nil {
				return &NativeEffectError{Effect: domain.NativeEffectUnchanged, Err: err}
			}
			return (ProjectComponentMutation{
				Layout: layout, ActivePath: request.Delivery.ActivePath,
				Previous: previous, Desired: desired, Servers: servers, Kernel: env.NativeConfig,
			}).Apply(ctx)
		},
	})
	if err != nil || outcome.Verification != domain.VerificationInstalled {
		return outcome, err
	}
	if request.Plan.Scope == domain.ScopeProject && len(componentNames(desired, layout.MCPKind)) > 0 {
		outcome.Activation = domain.ActivationPrepared
		outcome.UserActions = AppendUnique(outcome.UserActions, c.ProjectApprovalAction)
	}
	return outcome, nil
}

// Deactivate removes exactly the recorded Skill directories and MCP entries.
// An entry or directory changed outside agentplugins is refused, not removed.
func (c SettingsClient) Deactivate(ctx context.Context, env clients.Env, request domain.DeactivationRequest) (domain.DeactivationOutcome, error) {
	outcome := StartedDeactivation()
	root, err := c.NativeRoot(request.Client, request.TargetContext, request.NativeRegistryRoot)
	if err != nil {
		return outcome, err
	}
	layout := c.Layout(request.TargetContext.Scope, root, request.ManagedArtifactPath)
	objects := ownedComponents(request.NativeObjects)
	if err := layout.ValidateObjects(objects); err != nil {
		return outcome, err
	}
	if !request.Confirmed {
		outcome.UserActions = append(outcome.UserActions, "agentplugins will remove only its own "+c.Name+" Skills and MCP entries")
		return outcome, nil
	}
	if err := env.NativeConfig.RequireFileIO(); err != nil {
		return outcome, err
	}
	err = (ProjectComponentMutation{Layout: layout, Previous: objects, Kernel: env.NativeConfig}).Apply(ctx)
	if err != nil && !CommittedNativeDeactivationCleanup(&outcome, err) {
		var observed *NativeEffectError
		if errors.As(err, &observed) && observed.Effect == domain.NativeEffectUnchanged {
			outcome.NativeEffect = domain.NativeEffectUnchanged
		}
		return outcome, err
	}
	outcome.ExternalRemovalComplete = true
	return outcome, nil
}
