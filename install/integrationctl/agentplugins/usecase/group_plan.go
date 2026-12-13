package usecase

import (
	"fmt"
	"path/filepath"
	"reflect"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

func (session *groupSession) planGroupTargets() error {
	session.physical = map[string]int{}
	session.planned = make([]plannedGroupTarget, 0, len(session.input.Targets))
	for targetIndex, target := range session.input.Targets {
		if err := session.planOneGroupTarget(targetIndex, target); err != nil {
			return err
		}
	}
	return nil
}

func (session *groupSession) planOneGroupTarget(targetIndex int, target AddInput) error {
	if err := session.validateGroupTarget(targetIndex, &target); err != nil {
		return err
	}
	plan, err := session.planAndPreflightGroupTarget(targetIndex, &target)
	if err != nil {
		return session.attributeTarget(err, target.Client.ClientID)
	}
	clientID, managed, err := session.resolveGroupManagedBinding(target, &plan)
	if err != nil {
		return err
	}
	if managed != nil {
		if err := session.service.validateNativeBinding(session.ctx, *managed, target.Client); err != nil {
			return err
		}
	}
	collided, err := session.collideGroupTarget(targetIndex, target, plan)
	if err != nil {
		return err
	}
	if collided {
		return nil
	}
	return session.recordGroupTarget(targetIndex, target, plan, clientID, managed)
}

func (session *groupSession) validateGroupTarget(targetIndex int, target *AddInput) error {
	if target.OriginMode == "" && target.DirectoryResolution != nil {
		target.OriginMode = domain.OriginModeDirectory
		session.input.Targets[targetIndex] = *target
	}
	if err := validateOperationOrigin(target.OriginMode, target.DirectoryResolution); err != nil {
		return err
	}
	if !session.input.Repair && (target.Envelope.TreeDigest != session.first.Envelope.TreeDigest || target.Envelope.ManifestDigest != session.first.Envelope.ManifestDigest || domain.ComputeSourceBindingID(target.Envelope.Source) != session.acquiredSourceID) {
		return fmt.Errorf("all targets in one operation group must use one immutable package")
	}
	if target.Scope != session.service.scope() {
		return fmt.Errorf("%s scope is not proven; group mutation supports user scope only", target.Scope)
	}
	if target.ReleaseRevoked && normalizedOriginMode(target.OriginMode) == domain.OriginModeDirectory {
		return fmt.Errorf("revoked release cannot be exposed, updated, or repaired")
	}
	if target.DistributionSuspended && normalizedOriginMode(target.OriginMode) == domain.OriginModeDirectory && !session.input.Repair {
		return fmt.Errorf("suspended distribution blocks group add/update")
	}
	return nil
}

func (session *groupSession) planAndPreflightGroupTarget(targetIndex int, target *AddInput) (domain.DeliveryPlan, error) {
	target.DryRun = target.DryRun || session.input.DryRun
	target.OnlinePreview = target.OnlinePreview || session.input.OnlinePreview
	plan, err := session.service.planInstall(session.ctx, target, domain.ComputePhysicalArtifactID(target.Envelope.Manifest.Name, session.installationID), installationIfExisting(session.state, session.installationIndex, session.existing))
	if err != nil {
		return domain.DeliveryPlan{}, err
	}
	session.result.PreparedClients = append(session.result.PreparedClients, target.Client)
	if openAIOAuthApplies(target.Client.ClientID, target.Envelope, target.Hints) {
		plan.Authentication = domain.AuthenticationPending
	}
	session.result.Targets[targetIndex] = AddResult{InstallationID: session.installationID, Plan: plan}
	if target.ReleaseRevoked && normalizedOriginMode(target.OriginMode) == domain.OriginModeDirect {
		plan.Warnings = append(plan.Warnings, "direct_source_digest_matches_known_revoked_directory_release")
		session.result.Targets[targetIndex].Plan = plan
	}
	if plan.Status == domain.PlanUnsupported {
		return domain.DeliveryPlan{}, &domain.TypedError{Text: fmt.Sprintf("target %s is unsupported; group preflight caused no mutation", target.Client.ClientID), Kind: domain.ErrTargetUnsupported}
	}
	if err := session.service.preflightActivation(*target, plan); err != nil {
		return domain.DeliveryPlan{}, err
	}
	if err := session.service.preflightTargetComponents(session.ctx, *target, &plan, installationIfExisting(session.state, session.installationIndex, session.existing), session.input.Repair, session.replace); err != nil {
		session.result.Targets[targetIndex].Plan = plan
		return domain.DeliveryPlan{}, err
	}
	session.result.Targets[targetIndex].Plan = plan
	return plan, nil
}

func (session *groupSession) collideGroupTarget(targetIndex int, target AddInput, plan domain.DeliveryPlan) (bool, error) {
	key := plan.ActivePath
	if sharesPhysicalBackend(target.Client.ClientID, plan.SelectedDelivery, target.Scope) {
		definition, _ := domain.ClientDefinitionFor(target.Client.ClientID)
		key = "shared-backend:" + domain.BackendFamilyForScope(definition.ID, target.Scope) + ":" + plan.PhysicalArtifactID
	} else if session.existing {
		for _, binding := range session.state.Installations[session.installationIndex].Clients {
			if binding.PhysicalArtifact == plan.PhysicalArtifactID && sameNativeBackend(domain.ClientID(binding.ClientID), target.Client.ClientID, target.Scope) && binding.Materialization != domain.MaterializationAbsent {
				key = binding.TargetLocator
				break
			}
		}
	}
	priorIndex, ok := session.physical[key]
	if !ok {
		session.collisionKey = key
		return false, nil
	}
	prior := &session.planned[priorIndex]
	if !sameNativeBackend(prior.input.Client.ClientID, target.Client.ClientID, target.Scope) {
		return false, fmt.Errorf("targets collide on physical backend %s", key)
	}
	if (prior.plan.SelectedDelivery.EffectiveTraitsForScope(prior.input.Client.ClientID, prior.input.Scope).BindsNativeProfileRoot || plan.SelectedDelivery.EffectiveTraitsForScope(target.Client.ClientID, target.Scope).BindsNativeProfileRoot) && prior.input.Client.ConfigRoot != target.Client.ConfigRoot {
		return false, fmt.Errorf("targets select different native profile roots for physical backend %s", key)
	}
	// Coalescing discards one plan, so all frozen authority, including revision
	// digests, must agree. SameSelection deliberately excludes those digests.
	projectionRefreshConflicts := session.requiresNativeProjectionRefresh(prior.plan) != session.requiresNativeProjectionRefresh(plan)
	if !reflect.DeepEqual(prior.plan.SelectedDelivery, plan.SelectedDelivery) || !prior.plan.LocalEntryObservation.Equal(plan.LocalEntryObservation) || !reflect.DeepEqual(prior.plan.PreviousNativeObjects, plan.PreviousNativeObjects) || projectionRefreshConflicts {
		return false, fmt.Errorf("targets select different delivery facts for physical backend %s", key)
	}
	if prior.noChange {
		session.result.Targets[targetIndex].NoChange = true
		session.result.Targets[targetIndex].Activation = session.result.Targets[prior.resultIndexes[0]].Activation
	}
	prior.resultIndexes = append(prior.resultIndexes, targetIndex)
	session.result.Targets[targetIndex].Plan = prior.plan
	return true, nil
}

// Only explicit update consumes the projection-refresh decision. Other
// operations retain their existing coalescing and lifecycle policy.
func (session *groupSession) requiresNativeProjectionRefresh(plan domain.DeliveryPlan) bool {
	return session.replace && !session.input.Repair && !session.input.Switch && plan.RequiresNativeProjectionRefresh()
}

func (session *groupSession) recordGroupTarget(targetIndex int, target AddInput, plan domain.DeliveryPlan, clientID string, managed *domain.ClientBinding) error {
	if session.replace {
		describeMCPRemovals(&plan, managed)
	}
	if session.replace && managed == nil {
		return fmt.Errorf("update target %s is not installed", target.Client.ClientID)
	}
	session.result.Targets[targetIndex].Plan = plan
	requireAbsent, err := session.reviewGroupDirectoryAbsence(plan, managed)
	if err != nil {
		return err
	}
	recovering, err := session.observePlannedGroupTarget(target, plan, managed)
	if err != nil {
		return session.attributeTarget(fmt.Errorf("target %s identity preflight: %w", target.Client.ClientID, err), target.Client.ClientID)
	}
	if err := session.service.checkMCPNamespace(session.ctx, target.Client, &plan, managed); err != nil {
		return session.attributeTarget(fmt.Errorf("target %s namespace preflight: %w", target.Client.ClientID, err), target.Client.ClientID)
	}
	session.result.Targets[targetIndex].Plan = plan
	noChange := !requiresComponentRemoval(plan) && managed != nil && !session.input.Repair && !session.input.Switch && groupPackageUnchanged(*managed, target) && containsSurface(managed.AffectedSurfaces, string(target.Client.ClientID))
	if session.requiresNativeProjectionRefresh(plan) {
		noChange = false
	}
	// A same-pin continuation retry must not report a failed activation as
	// unchanged merely because delivery of its package already committed.
	retryFailed := session.sourceID != session.acquiredSourceID || domain.ClientTraitsFor(target.Client.ClientID).ReportsMCPToolNamespaceCollision
	if retryFailed && managed != nil && (managed.Activation == domain.ActivationFailed || managed.Verification == domain.VerificationFailed) {
		noChange = false
	}
	if noChange {
		session.result.Targets[targetIndex].NoChange = true
		session.result.Targets[targetIndex].Activation = domain.ActivationOutcome{
			Activation: managed.Activation, Authentication: managed.Authentication, Policy: managed.Policy, Verification: managed.Verification,
		}
	}
	session.physical[session.collisionKey] = len(session.planned)
	session.planned = append(session.planned, plannedGroupTarget{
		input: target, plan: plan, resultIndexes: []int{targetIndex}, clientBindingID: clientID, managed: managed, noChange: noChange, recovering: recovering, requireAbsent: requireAbsent || recovering,
	})
	return nil
}

func (session *groupSession) resolveGroupManagedBinding(target AddInput, plan *domain.DeliveryPlan) (string, *domain.ClientBinding, error) {
	clientID := domain.ComputeClientBindingID(session.installationID, string(target.Client.ClientID), string(target.Scope), plan.ActivePath)
	if !session.existing {
		return clientID, nil, nil
	}
	if !sharesPhysicalBackend(target.Client.ClientID, plan.SelectedDelivery, target.Scope) {
		if binding, ok := session.state.Installations[session.installationIndex].Clients[clientID]; ok {
			owned := binding
			return clientID, &owned, nil
		}
		return clientID, nil, nil
	}
	binding, err := frozenPlanningBinding(target, &session.state.Installations[session.installationIndex])
	if err != nil || binding == nil {
		return clientID, nil, err
	}
	if binding.PhysicalArtifact != plan.PhysicalArtifactID || !binding.SelectedDelivery.IsZero() {
		return clientID, nil, fmt.Errorf("shared planning binding differs from the planned physical delivery")
	}
	plan.ActivePath = binding.TargetLocator
	plan.TargetRoot = filepath.Dir(binding.TargetLocator)
	return binding.ClientBindingID, binding, nil
}

func (session *groupSession) observePlannedGroupTarget(target AddInput, plan domain.DeliveryPlan, managed *domain.ClientBinding) (bool, error) {
	if session.input.DryRun {
		if err := session.service.observeGroupPreparedIdentity(session.ctx, target.Client, plan, managed, session.input.Repair); err != nil {
			return false, err
		}
		if managed != nil && !session.input.Repair {
			if err := session.service.verifyManagedTarget(session.ctx, target.Client, target.Scope, *managed, "group dry-run"); err != nil {
				return false, err
			}
		}
		return false, nil
	}
	if session.input.Repair && managed != nil && session.service.observeGroupRecoveryEligibility(session.ctx, target.Client, plan, managed) {
		return true, nil
	}
	if err := session.service.observeGroupNativeIdentity(session.ctx, target.Client, plan, managed, session.input.Repair); err != nil {
		return false, err
	}
	return false, nil
}
