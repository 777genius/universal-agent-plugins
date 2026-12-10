package agentpluginscli

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"

	"github.com/spf13/cobra"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

// A candidate is a routing decision only. The SDK must independently prove
// every binding and its immutable package before issuing a continuation handle.
type savedContinuationCandidates struct {
	state    domain.StateFileV2
	scope    domain.InstallScope
	bySource map[string][]installer.InspectedInstallation
}

func loadSavedContinuationCandidates(ctx context.Context, app App) (savedContinuationCandidates, error) {
	if app.Installer == nil || app.StateStore == nil {
		return savedContinuationCandidates{}, nil
	}
	view, err := app.Installer.Inspect(ctx)
	if err != nil {
		return savedContinuationCandidates{}, err
	}
	if view.Recovery.Required {
		return savedContinuationCandidates{}, installer.ErrRecoveryRequired
	}
	state, err := app.StateStore.Load()
	if err != nil {
		return savedContinuationCandidates{}, err
	}
	out := savedContinuationCandidates{state: state, scope: app.scope(), bySource: map[string][]installer.InspectedInstallation{}}
	for _, item := range view.Installations {
		if len(item.Bindings) > 0 {
			out.bySource[item.SourceKey] = append(out.bySource[item.SourceKey], item)
		}
	}
	return out, nil
}

func (candidates savedContinuationCandidates) lookup(key string) (*domain.Installation, error) {
	matches := candidates.bySource[key]
	if len(matches) > 1 {
		return nil, installer.ErrAmbiguousInstallations
	}
	if len(matches) == 0 {
		return nil, nil
	}
	for _, binding := range matches[0].Bindings {
		if binding.ProjectionStatus != "" {
			return nil, nil
		}
	}
	for _, item := range candidates.state.Installations {
		if item.InstallationID == matches[0].InstallationID && samePinLiveInstallation(candidates.state, item, candidates.scope) {
			return &item, nil
		}
	}
	return nil, nil
}

func savedContinuationCandidate(ctx context.Context, app App, key string) (*domain.Installation, error) {
	if key == "" {
		return nil, nil
	}
	candidates, err := loadSavedContinuationCandidates(ctx, app)
	if err != nil {
		return nil, err
	}
	return candidates.lookup(key)
}

func addContinuationTargets(requirements environment.Requirements, alias string, targets []domain.ClientID, candidate *domain.Installation) {
	all := slices.Clone(targets)
	if candidate != nil {
		for _, binding := range candidate.Clients {
			all = append(all, domain.ClientID(binding.ClientID))
		}
	}
	for _, target := range all {
		key := string(target)
		if !slices.Contains(requirements.Targets[key], alias) {
			requirements.Targets[key] = append(requirements.Targets[key], alias)
			sort.Strings(requirements.Targets[key])
		}
	}
}

func prepareSavedContinuation(cmd *cobra.Command, app App, opts *options, lock environment.Lock, aliases []string, candidate *domain.Installation, consent map[string]bool) (*installer.PreparedContinuation, error) {
	if candidate == nil {
		return nil, nil
	}
	if len(aliases) != 1 {
		return nil, errors.New("continuation of an existing installation requires a single dependency without additional requirements")
	}
	for _, pin := range lock.Packages {
		if pin.Alias == aliases[0] {
			return prepareContinuationPin(cmd, app, opts, pin, candidate, consent)
		}
	}
	return nil, installer.ErrPlanChanged
}

func prepareContinuationPin(cmd *cobra.Command, app App, opts *options, pin environment.LockedPackage, candidate *domain.Installation, consent map[string]bool) (*installer.PreparedContinuation, error) {
	if pin.TreeDigest != candidate.Source.TreeDigest || pin.ManifestDigest != candidate.Package.ManifestDigest {
		return nil, errors.New("existing installation has a different immutable package pin; update separately")
	}
	var recorded *domain.RecordedDirectoryRelease
	if candidate.Directory != nil {
		recorded = recordedDirectoryRelease(*candidate, candidate.Directory.DesiredReleaseSequence, candidate.Source.ResolvedRevision)
	}
	ctx := cmd.Context()
	loaded, err := materializeLockedPackage(ctx, app, pin, false, recorded, domain.DirectoryNewTarget)
	if err != nil {
		return nil, err
	}
	if loaded.cleanup != nil {
		defer func() { _ = loaded.cleanup() }()
	}
	facts, err := packageDependencyFacts(loaded.envelope)
	if err != nil {
		return nil, err
	}
	if len(facts) != 0 {
		return nil, errors.New("existing package has dependencies; automatic continuation requires a leaf package")
	}
	if err := authorizeContinuation(cmd, app, opts, &loaded, consent); err != nil {
		return nil, err
	}
	policy := lockedPolicyRequest(pin, app.scope())
	return app.Installer.PrepareContinuation(ctx, installer.ContinuationRequest{
		EnvironmentID: app.environmentID(), Alias: pin.Alias, SourceKey: pin.SourceKey,
		InstallationID: candidate.InstallationID, Targets: pin.Targets,
		PackageRoot: loaded.envelope.SnapshotRoot, Acquired: domain.AcquiredSnapshot{
			Source: loaded.envelope.Source, TreeDigest: pin.TreeDigest, DigestAlgorithm: pin.DigestAlgorithm,
			ExecutableFiles: canonicalDependencyExecutables(pin.ExecutableFiles),
			OriginMode:      loaded.origin, Directory: loaded.directory, Compatibility: loaded.hints,
		},
		Assessment: &installer.Assessment{TreeDigest: pin.TreeDigest, Outcome: installer.AssessmentAllow, Reason: "authorized by CLI security policy for exact pinned bytes"},
		GitPinned:  policy.GitPinned, ArchivePinned: policy.ArchivePinned,
	})
}

func authorizeContinuation(cmd *cobra.Command, app App, opts *options, loaded *loadedPackage, consent map[string]bool) error {
	if loaded.security == nil {
		return errors.New("scanner unavailable: continuation requires a digest-bound assessment")
	}
	if consent[loaded.envelope.TreeDigest] {
		loaded.securityAuthorized = true
	}
	adapter := dependencyInstaller{app: app, opts: opts, cmd: cmd}
	if err := adapter.authorize(cmd.Context(), loaded); err != nil {
		return err
	}
	consent[loaded.envelope.TreeDigest] = loaded.securityAuthorized
	return nil
}

func (app App) inspectDependencyInstaller(ctx context.Context) (installer.Inspection, error) {
	if app.continuationPreview != nil {
		return app.continuationPreview.PreviewInspection(ctx)
	}
	return app.Installer.Inspect(ctx)
}

func (app App) prepareDependencyInstaller(ctx context.Context, request installer.Request) (*installer.PreparedOperation, error) {
	if app.continuationPreview != nil {
		return app.continuationPreview.PreviewPrepare(ctx, request)
	}
	return app.Installer.Prepare(ctx, request)
}

func (app App) verifyDependencyProjection(ctx context.Context, prepared *installer.PreparedOperation) (bool, error) {
	if app.continuationPreview != nil {
		return app.continuationPreview.VerifyPreviewProjection(ctx, prepared)
	}
	return app.Installer.VerifyPreparedProjection(ctx, prepared)
}

func continuationReview(candidate *domain.Installation) []string {
	retained := make([]string, 0, len(candidate.Clients))
	for _, binding := range candidate.Clients {
		retained = append(retained, binding.ClientID)
	}
	sort.Strings(retained)
	return retained
}

func renderContinuationReview(cmd *cobra.Command, opts *options, retained []string) error {
	if opts.format != "human" {
		return nil
	}
	_, err := fmt.Fprintf(cmd.OutOrStdout(), "Keep existing installation and its pinned revision; save existing agent bindings: %v\n", retained)
	return err
}
