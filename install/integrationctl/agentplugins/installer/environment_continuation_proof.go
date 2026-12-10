package installer

import (
	"context"
	"fmt"
	"slices"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/transaction"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/usecase"
)

func (p *PreparedContinuation) existingInstallation(state domain.StateFileV2) (domain.Installation, error) {
	installation, ok := findInstall(state, p.request.InstallationID)
	if !ok || len(installation.Clients) == 0 || installation.NeedsRebind {
		return domain.Installation{}, ErrNotInstalled
	}
	inspected, _ := inspectInstallations(state)
	matches := 0
	for _, item := range inspected {
		if item.SourceKey == p.request.SourceKey && len(item.Bindings) > 0 {
			if item.InstallationID != installation.InstallationID {
				return domain.Installation{}, ErrAmbiguousInstallations
			}
			matches++
		}
	}
	if matches != 1 || !p.matchesPin(installation) {
		return domain.Installation{}, fmt.Errorf("%w: existing installation does not match the exact acquired source", ErrPlanChanged)
	}
	for _, receipt := range state.EnvironmentReceipts {
		if receipt.InstallationID == installation.InstallationID ||
			receipt.EnvironmentID == p.request.EnvironmentID && receipt.Alias == p.request.Alias {
			return domain.Installation{}, fmt.Errorf("%w: existing environment ownership", transaction.ErrEnvironmentAuthority)
		}
	}
	return installation, nil
}

func (p *PreparedContinuation) matchesPin(installation domain.Installation) bool {
	source, acquired := installation.Source, p.snapshot.Source
	if installation.OriginMode != p.snapshot.OriginMode || source.SourceBindingID == "" ||
		source.Repository != acquired.Repository || source.PackageSubpath != acquired.PackageSubpath ||
		source.SourceKind != acquired.SourceKind || source.SourceURL != acquired.SourceURL ||
		source.ArchiveSHA256 != acquired.ArchiveSHA256 || source.ResolvedRevision != acquired.ResolvedRevision ||
		source.TreeDigest != p.snapshot.TreeDigest || !p.matchesPackage(installation) {
		return false
	}
	old, next := installation.Directory, p.snapshot.Directory
	if old == nil || next == nil {
		return old == nil && next == nil && installation.OriginMode == domain.OriginModeDirect
	}
	return old.ProductID == next.ProductID && old.DistributionID == next.DistributionID &&
		old.FeedID == next.FeedID && old.DesiredReleaseSequence == next.DesiredReleaseSequence &&
		installation.OriginMode == domain.OriginModeDirectory
}

func (p *PreparedContinuation) matchesPackage(installation domain.Installation) bool {
	return installation.Package.ManifestDigest == p.envelope.ManifestDigest &&
		installation.DeclaredName == p.envelope.Manifest.Name && installation.Package.Version == p.envelope.Manifest.Version &&
		installation.Package.LoaderKind == p.envelope.LoaderKind && installation.Package.FormatID == p.envelope.FormatID
}

func (p *PreparedContinuation) verifyBindings(ctx context.Context, installation domain.Installation) error {
	seen := map[string]bool{}
	for _, target := range p.request.Targets {
		if seen[target] || !ClientScopeSupported(p.engine.cfg.Registry, target, p.engine.scope()) {
			return fmt.Errorf("%w: unsupported or duplicate continuation target", ErrInvalidRequest)
		}
		seen[target] = true
	}
	clear(seen)
	for key, binding := range installation.Clients {
		if seen[binding.ClientID] || !slices.Contains(p.request.Targets, binding.ClientID) ||
			!p.matchesBinding(installation, key, binding) {
			return fmt.Errorf("%w: existing binding %s cannot be retained at the exact pin", ErrPlanChanged, binding.ClientID)
		}
		seen[binding.ClientID] = true
		if err := p.verifyBindingProjection(ctx, installation, binding); err != nil {
			return err
		}
	}
	return nil
}

func (p *PreparedContinuation) matchesBinding(installation domain.Installation, key string, binding domain.ClientBinding) bool {
	revision := binding.PackageRevision
	if key != binding.ClientBindingID || binding.Scope != string(p.engine.scope()) ||
		key != domain.ComputeClientBindingID(installation.InstallationID, binding.ClientID, binding.Scope, binding.TargetLocator) ||
		binding.Materialization != domain.MaterializationMaterialized || binding.PendingNativeIntent != nil ||
		binding.NativeActivationAttempt != "" || revision == nil ||
		revision.Skill != nil || revision.WebSkill != nil || revision.TreeDigest != installation.Source.TreeDigest ||
		revision.ResolvedRevision != installation.Source.ResolvedRevision || revision.ManifestDigest != installation.Package.ManifestDigest {
		return false
	}
	if installation.Directory != nil {
		if revision.DistributionID != installation.Directory.DistributionID || revision.ReleaseSequence != installation.Directory.DesiredReleaseSequence {
			return false
		}
	} else if revision.DistributionID != "" || revision.ReleaseSequence != 0 {
		return false
	}
	return committedContinuationProjection(binding)
}

func committedContinuationProjection(binding domain.ClientBinding) bool {
	digest := managedPackageDigest(binding)
	if digest == "" {
		return false
	}
	for _, object := range binding.NativeObjects {
		if object.UserModified {
			return false
		}
	}
	for _, receipt := range binding.Receipts {
		if receipt.ClientBindingID == binding.ClientBindingID && receipt.MutationType == "directory_swap" &&
			receipt.Phase == transaction.ReceiptPhaseCommitted && receipt.ActivePath == binding.TargetLocator &&
			receipt.AfterDigest == digest && receipt.EnvironmentAuthority == nil {
			return true
		}
	}
	return false
}

func (p *PreparedContinuation) verifyBindingProjection(ctx context.Context, installation domain.Installation, binding domain.ClientBinding) error {
	if err := p.engine.VerifyProfileAuthority(ctx, installation.InstallationID, binding.ClientBindingID); err != nil {
		return err
	}
	// This is the already-recorded physical profile, not executable detection.
	// The ordinary planner and InspectOwnedProjection must reproduce its exact
	// target and selected delivery before any receipt can be constructed.
	root, err := p.recordedProfileRoot(binding)
	if err != nil {
		return err
	}
	client := domain.DetectedClient{ClientID: domain.ClientID(binding.ClientID), Status: domain.DetectionDetected,
		ConfigRoot: root, ProfileAuthority: domain.CloneProfileAuthority(binding.ProfileAuthority),
		ProfileNamespace: binding.ProfileNamespace}
	detected := map[domain.ClientID]domain.DetectedClient{client.ClientID: client}
	helper, err := p.engine.helper()
	if err != nil {
		return err
	}
	service := p.engine.lifecycle(helper, BindingFacts{}, detected)
	service.NativeObserver = p.engine.continuationObserver(service)
	input := usecase.AddInput{Envelope: p.envelope, Client: client, Scope: p.engine.scope(), OriginMode: p.snapshot.OriginMode,
		DirectoryResolution: cloneAcquiredDirectory(p.snapshot.Directory), Hints: p.request.Acquired.Compatibility}
	complete, err := service.InspectRecordedProjection(ctx, input, installation, binding)
	if err != nil {
		return fmt.Errorf("cannot prove existing %s projection: %w", binding.ClientID, err)
	}
	if !complete {
		return fmt.Errorf("%w: existing %s projection cannot be proved", ErrPlanChanged, binding.ClientID)
	}
	return nil
}

// Only an adapter that can prove its legacy prepared package layout may
// reconstruct a missing profile. Native registrations never use this fallback.
func (p *PreparedContinuation) recordedProfileRoot(binding domain.ClientBinding) (string, error) {
	if binding.NativeProfileRoot != "" {
		return binding.NativeProfileRoot, nil
	}
	resolver, ok := clients.As[clients.RecordedProfileResolver](p.engine.cfg.Registry, domain.ClientID(binding.ClientID))
	if !ok {
		return "", fmt.Errorf("%w: existing binding has no proven native profile", ErrPlanChanged)
	}
	return resolver.RecordedProfileRoot(binding)
}
