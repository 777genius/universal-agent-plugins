package installer

import (
	"context"
	"fmt"
	"os"
	"reflect"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/ports"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/usecase"
)

func (e *Engine) prepareMutatingPackage(ctx context.Context, req Request, op Operation, allowDigestRewrite bool, dry func(usecase.Service, usecase.AddInput) (usecase.AddResult, error)) (*PreparedOperation, error) {
	client, detected, err := e.preparedClients(req)
	if err != nil {
		return nil, err
	}
	if err := e.validatePackageRoots(req); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(e.cfg.TempRoot, 0700); err != nil {
		return nil, err
	}
	e.report(ProgressPrepare)
	if err := e.checkRequestProfiles(ctx, req); err != nil {
		return nil, err
	}
	snapshot, err := snapshotRequestPackage(ctx, e.cfg.TempRoot, req)
	if err != nil {
		return nil, err
	}
	if req.SourceRoot != "" {
		snapshot.Source.RequestedSource = req.SourceRoot
		snapshot.Source.CanonicalSource = req.SourceRoot
	}
	handle := &PreparedOperation{engine: e, req: req, snapshot: snapshot, client: client, detected: detected}
	if err := e.loadMutatingPackage(ctx, handle, op, allowDigestRewrite); err != nil {
		_ = handle.closeLocked()
		return nil, err
	}
	handle.recorded, err = e.store.Load()
	if err != nil {
		_ = handle.closeLocked()
		return nil, err
	}
	if err := e.prepareOpenCodeHost(ctx, handle); err != nil {
		_ = handle.closeLocked()
		return nil, err
	}
	helper, _ := e.helper()
	previewFacts := BindingFacts{}
	if installation, ok := findInstall(handle.recorded, req.InstallationID); ok {
		previewFacts.InstallationID = installation.InstallationID
	}
	svc := confirmationLifecycle(handle, e.lifecycle(helper, previewFacts, handle.detected), true)
	preview, err := e.previewHostedPackage(ctx, handle, svc, usecase.AddInput{
		Envelope: handle.envelope, Client: handle.client, Scope: e.scope(), DryRun: true, Confirmed: false,
		GitPinned: req.GitPinned, ArchivePinned: req.ArchivePinned,
		OnlinePreview:                    req.OnlinePreview,
		PersistAuthoritativeObservations: e.persistObservations,
		InstallationID:                   req.InstallationID, OperationID: req.OperationID, BackendExecutable: req.ClientExecutable,
		OriginMode: snapshot.OriginMode, DirectoryResolution: cloneAcquiredDirectory(snapshot.Directory), Hints: req.acquiredCompatibility(),
		EnvironmentAuthority: req.EnvironmentAuthority,
		ProjectTrustConsent:  req.ProjectTrustConsent,
		ConfirmPluginEnable:  req.ConfirmPluginEnable,
		ActivationComplete:   req.ActivationComplete, AuthComplete: req.AuthComplete,
	}, dry)
	if err != nil {
		_ = handle.closeLocked()
		return nil, wrapLifecycleError(err)
	}
	return e.planMutatingPackage(handle, op, preview)
}

// A saved install uses the same registered preparation capability as the
// imperative CLI. Only a fresh automatic User preflight may select it; the
// sealed package and original recorded state remain the confirmation authority.
func (e *Engine) previewHostedPackage(ctx context.Context, handle *PreparedOperation, svc usecase.Service, input usecase.AddInput, dry func(usecase.Service, usecase.AddInput) (usecase.AddResult, error)) (usecase.AddResult, error) {
	captured := len(handle.deliveries)
	preview, originalErr := dry(svc, input)
	if err := ctx.Err(); err != nil {
		return preview, err
	}
	if originalErr == nil || !freshHostedPreparation(handle, input, preview) {
		return preview, originalErr
	}
	preflighter, ok := svc.Activator.(ports.ActivationPreflighter)
	if !ok {
		return preview, originalErr
	}
	preflightErr := preflighter.PreflightActivation(domain.ActivationRequest{
		Client: input.Client, Plan: cloneObservedDeliveryPlan(preview.Plan), BackendExecutable: input.BackendExecutable,
		VerifyOnly: true, ActivationComplete: input.ActivationComplete,
	})
	if err := ctx.Err(); err != nil {
		return preview, err
	}
	if preflightErr == nil {
		return preview, originalErr
	}
	live, err := e.store.Load()
	if err != nil {
		return preview, err
	}
	if err := confirmFreshHostedPreparation(handle, live, preview.InstallationID); err != nil {
		return preview, err
	}
	// Discard only the failed preview's unconfirmed plan captures. Replanning
	// reruns every source, scope, component and ownership guard with the same IID.
	handle.deliveries = handle.deliveries[:captured]
	input.InstallationID, input.InstallIntent = preview.InstallationID, domain.InstallIntentPrepare
	return dry(svc, input)
}

func freshHostedPreparation(handle *PreparedOperation, input usecase.AddInput, preview usecase.AddResult) bool {
	plan := preview.Plan
	if handle.req.Operation != OpInstall || input.Scope != domain.ScopeUser || input.ActivationComplete || input.AuthComplete ||
		plan.ClientID != input.Client.ClientID || plan.Scope != domain.ScopeUser || plan.TargetContext.ProjectRoot != "" ||
		plan.TargetContext.Scope == domain.ScopeProject || plan.Status != domain.PlanReady || plan.InstallIntent != domain.InstallIntentAutomatic ||
		!plan.SelectedDelivery.IsZero() || preview.InstallationID == "" {
		return false
	}
	traits := plan.SelectedDelivery.EffectiveTraitsForScope(plan.ClientID, plan.Scope)
	return eligibleHostedPreparationInstallation(handle, preview.InstallationID, plan.ClientID) && traits.Allows(domain.InstallIntentPrepare) && !traits.RequiresPersonalMappingForPrepare
}

// A saved multi-target add may have created the installation for an earlier
// target. Permit only a new target owned by the same environment and alias;
// existing binding and retained preferences still preserve their chosen mode.
func eligibleHostedPreparationInstallation(handle *PreparedOperation, installationID string, client domain.ClientID) bool {
	installation, recorded := findInstall(handle.recorded, installationID)
	if !recorded {
		return true
	}
	authority := handle.req.EnvironmentAuthority
	if authority == nil || authority.EnvironmentID == "" || authority.Alias == "" || authority.SourceKey == "" || authority.ClientID != string(client) || authority.ExpectedAction != "install" ||
		(authority.InstallationID != "" && authority.InstallationID != installationID) || installation.NeedsRebind {
		return false
	}
	for _, binding := range installation.Clients {
		if binding.ClientID == string(client) {
			return false
		}
	}
	for _, preference := range installation.InstallPreferences {
		if preference.ClientID == client {
			return false
		}
	}
	matchingOwner := false
	for _, receipt := range handle.recorded.EnvironmentReceipts {
		if receipt.InstallationID != installationID {
			continue
		}
		// A retained receipt for the selected target is not a new binding.
		if receipt.ClientID == string(client) {
			return false
		}
		if hostedPreparationOwnerMatches(installation, receipt, authority) {
			matchingOwner = true
		}
	}
	return matchingOwner
}

func hostedPreparationOwnerMatches(installation domain.Installation, receipt domain.EnvironmentReceipt, authority *domain.EnvironmentAuthority) bool {
	if receipt.EnvironmentID != authority.EnvironmentID || receipt.Alias != authority.Alias ||
		receipt.SourceKey != authority.SourceKey || receipt.Phase != "committed" || receipt.ClientBindingID == "" {
		return false
	}
	binding, found := installation.Clients[receipt.ClientBindingID]
	return found && binding.ClientBindingID == receipt.ClientBindingID && binding.ClientID == receipt.ClientID &&
		binding.Scope == string(domain.ScopeUser) && binding.PackageRevision != nil &&
		receipt.PackageDigest != "" && receipt.PackageDigest == binding.PackageRevision.TreeDigest
}

func confirmFreshHostedPreparation(handle *PreparedOperation, live domain.StateFileV2, installationID string) error {
	recorded, existed := findInstall(handle.recorded, installationID)
	current, exists := findInstall(live, installationID)
	if existed != exists || (existed && !reflect.DeepEqual(recorded, current)) {
		return fmt.Errorf("%w: installation changed after preparation was selected", ErrPlanChanged)
	}
	if existed && !reflect.DeepEqual(handle.recorded.EnvironmentReceipts, live.EnvironmentReceipts) {
		return fmt.Errorf("%w: environment ownership changed after preparation was selected", ErrPlanChanged)
	}
	return nil
}

func confirmHostedPreparation(handle *PreparedOperation, live domain.StateFileV2) error {
	if handle.req.Operation == OpInstall && handle.observationPlan.InstallIntent == domain.InstallIntentPrepare {
		return confirmFreshHostedPreparation(handle, live, handle.plan.InstallationID)
	}
	return nil
}
