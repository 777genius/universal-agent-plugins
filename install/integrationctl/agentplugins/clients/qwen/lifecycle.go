package qwen

import (
	"context"
	"errors"
	"fmt"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// AutomaticallyActivates reports that Activate writes the owned Qwen Code
// files for this exact request.
func (*Adapter) AutomaticallyActivates(_ clients.Env, request domain.ActivationRequest) bool {
	return request.Plan.InstallIntent == domain.InstallIntentAutomatic && shared.HasNativeConfigRoot(request)
}

// PreflightActivation runs before staging as well as before activation, so a
// delivery is checked only once it exists.
func (*Adapter) PreflightActivation(env clients.Env, request domain.ActivationRequest) error {
	root, err := nativeRoot(request.Client, request.Plan.TargetContext, request.Plan.NativeRegistryRoot)
	if err != nil {
		return err
	}
	if (request.Plan.Scope == domain.ScopeProject) != (request.Plan.TargetContext.Scope == domain.ScopeProject) {
		return fmt.Errorf("qwen plan scope differs from its target context")
	}
	if request.ActivationComplete {
		return fmt.Errorf("qwen code files are verified directly; an activation attestation is not accepted")
	}
	if request.Delivery.ClientID != "" {
		if err := shared.ActivationIdentityMismatch(request); err != nil {
			return err
		}
	}
	if request.Delivery.ActivePath != "" && request.Delivery.ActivePath != request.Plan.ActivePath {
		return fmt.Errorf("qwen delivered package differs from the planned package")
	}
	layout := componentLayout(request.Plan.Scope, root, request.Plan.ActivePath)
	if err := layout.ValidateObjects(ownedObjects(request.PreviousNativeObjects)); err != nil {
		return err
	}
	if err := layout.ValidateObjects(ownedObjects(request.Delivery.NativeObjects)); err != nil {
		return err
	}
	return env.NativeConfig.RequireFileIO()
}

// Activate installs, replaces or verifies the owned Skill directories and MCP
// entries. Foreign settings, comments and unrelated servers are preserved.
func (adapter *Adapter) Activate(ctx context.Context, env clients.Env, request domain.ActivationRequest) (domain.ActivationOutcome, error) {
	if err := shared.ActivationIdentityMismatch(request); err != nil {
		return domain.ActivationOutcome{}, err
	}
	if err := adapter.PreflightActivation(env, request); err != nil {
		return domain.ActivationOutcome{}, err
	}
	root, err := nativeRoot(request.Client, request.Plan.TargetContext, request.Plan.NativeRegistryRoot)
	if err != nil {
		return domain.ActivationOutcome{}, err
	}
	layout := componentLayout(request.Plan.Scope, root, request.Delivery.ActivePath)
	previous, desired := ownedObjects(request.PreviousNativeObjects), ownedObjects(request.Delivery.NativeObjects)
	verify := func() error { return layout.Verify(desired, false, env.NativeConfig) }
	if shared.IntactNativeReplacement(request, previous, desired, verify) {
		request.VerifyOnly = true
	}
	outcome, err := shared.CompleteNativeConfigActivation(ctx, request, shared.NativeConfigActivation{
		Automatic:         adapter.AutomaticallyActivates(env, request),
		UnavailableAction: "select only Skills and MCP servers, then rerun the installation for Qwen Code",
		RepairAction:      "repair the managed Qwen Code Skills and MCP entries",
		RetryAction:       "retry the managed Qwen Code installation",
		CompletedAction:   reloadAction,
		Verify:            verify,
		Activate: func(ctx context.Context, request domain.ActivationRequest) error {
			servers, err := projectedServers(request.Delivery.ActivePath, mcpServerNames(desired, layout.MCPKind))
			if err != nil {
				return &shared.NativeEffectError{Effect: domain.NativeEffectUnchanged, Err: err}
			}
			return (shared.ProjectComponentMutation{
				Layout: layout, ActivePath: request.Delivery.ActivePath,
				Previous: previous, Desired: desired, Servers: servers, Kernel: env.NativeConfig,
			}).Apply(ctx)
		},
	})
	if err != nil || outcome.Verification != domain.VerificationInstalled {
		return outcome, err
	}
	if request.Plan.Scope == domain.ScopeProject && len(mcpServerNames(desired, layout.MCPKind)) > 0 {
		// Written and verified, but Qwen Code connects only after the user approves.
		outcome.Activation = domain.ActivationPrepared
		outcome.UserActions = shared.AppendUnique(outcome.UserActions, projectMCPApprovalAction)
	}
	return outcome, nil
}

// Deactivate removes exactly the recorded Skill directories and MCP entries.
// An entry or directory changed outside agentplugins is refused, not removed.
func (*Adapter) Deactivate(ctx context.Context, env clients.Env, request domain.DeactivationRequest) (domain.DeactivationOutcome, error) {
	outcome := shared.StartedDeactivation()
	root, err := nativeRoot(request.Client, request.TargetContext, request.NativeRegistryRoot)
	if err != nil {
		return outcome, err
	}
	layout := componentLayout(request.TargetContext.Scope, root, request.ManagedArtifactPath)
	objects := ownedObjects(request.NativeObjects)
	if err := layout.ValidateObjects(objects); err != nil {
		return outcome, err
	}
	if !request.Confirmed {
		outcome.UserActions = append(outcome.UserActions, "agentplugins will remove only its own Qwen Code Skills and MCP entries")
		return outcome, nil
	}
	if err := env.NativeConfig.RequireFileIO(); err != nil {
		return outcome, err
	}
	err = (shared.ProjectComponentMutation{Layout: layout, Previous: objects, Kernel: env.NativeConfig}).Apply(ctx)
	if err != nil && !shared.CommittedNativeDeactivationCleanup(&outcome, err) {
		var observed *shared.NativeEffectError
		if errors.As(err, &observed) && observed.Effect == domain.NativeEffectUnchanged {
			outcome.NativeEffect = domain.NativeEffectUnchanged
		}
		return outcome, err
	}
	outcome.ExternalRemovalComplete = true
	return outcome, nil
}
