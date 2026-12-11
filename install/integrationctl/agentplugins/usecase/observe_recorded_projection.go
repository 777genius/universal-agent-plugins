package usecase

import (
	"context"
	"fmt"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// InspectRecordedProjection derives the existing binding's delivery without
// repair, activation, attestation or host executable discovery. Its caller is
// responsible for loading authoritative state and rechecking the profile.
// It is not an observation of runtime or authentication readiness.
func (service Service) InspectRecordedProjection(ctx context.Context, input AddInput, installation domain.Installation, binding domain.ClientBinding) (bool, error) {
	if input.Client.ClientID != domain.ClientID(binding.ClientID) ||
		input.Scope != domain.InstallScope(binding.Scope) || binding.PhysicalArtifact != domain.ComputePhysicalArtifactID(installation.DeclaredName, installation.InstallationID) {
		return false, fmt.Errorf("recorded projection identity differs")
	}
	// Host qualification can execute a client; the metadata-only proof never
	// supplies that port. If planning needs it, refuse the unproved projection.
	if service.ClientPreparation != nil {
		return false, fmt.Errorf("recorded projection requires read-only planning")
	}
	if !repairPackageRevisionMatches(binding.PackageRevision, input.Envelope, installation.OriginMode == domain.OriginModeDirectory) ||
		binding.PackageRevision.ResolvedRevision != input.Envelope.Source.ResolvedRevision {
		return false, fmt.Errorf("recorded projection revision differs from the acquired pin")
	}
	// Current signed-source eligibility is checked by the host before sealing
	// this package. Historical compatibility evidence is only a predecessor
	// for reproducing its existing projection, never new admission evidence.
	if installation.OriginMode == domain.OriginModeDirectory {
		input.Envelope.CatalogEvidence = cloneCatalogEvidence(binding.PackageRevision.CatalogEvidence)
	}
	input.DryRun, input.Confirmed = true, false
	input.InstallIntent = binding.InstallIntent
	plan, err := service.planInstall(ctx, &input, binding.PhysicalArtifact, &installation)
	if err != nil {
		return false, err
	}
	if plan.Status == domain.PlanUnsupported || plan.ActivePath != binding.TargetLocator ||
		!binding.SelectedDelivery.SameSelection(plan.SelectedDelivery) {
		return false, fmt.Errorf("recorded projection differs from the current delivery")
	}
	if binding.DataReceiptID != "" {
		receipt, found := installation.DataReceipts[binding.DataReceiptID]
		if !found || service.PluginData == nil {
			return false, fmt.Errorf("recorded projection has no owned data receipt")
		}
		if err := service.PluginData.ValidateData(ctx, receipt); err != nil {
			return false, err
		}
	}
	if err := service.observePreparedIdentity(ctx, input.Client, plan, &binding); err != nil {
		return false, err
	}
	return service.InspectOwnedProjection(ctx, input, plan, installation, binding)
}
