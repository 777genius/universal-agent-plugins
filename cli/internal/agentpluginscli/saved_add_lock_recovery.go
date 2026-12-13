package agentpluginscli

import (
	"context"
	"fmt"
	"slices"
	"sort"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/sourcespec"
)

// A manifest-first interruption may leave a declaration without its lock pin.
// Seed only a matching unowned installation whose entire live target set is
// already present in the manifest.
// This resolves immutable intent only: ordinary add still has to prove ownership.
func seedMissingContinuationPins(ctx context.Context, app App, requirements environment.Requirements, previous environment.Lock) (environment.Lock, error) {
	seed := previous
	seed.Packages = slices.Clone(previous.Packages)
	pinned := map[string]bool{}
	for _, pin := range previous.Packages {
		pinned[pin.SourceKey] = true
	}
	aliases := make([]string, 0, len(requirements.Dependencies))
	for alias := range requirements.Dependencies {
		aliases = append(aliases, alias)
	}
	sort.Strings(aliases)
	var candidates *savedContinuationCandidates
	for _, alias := range aliases {
		req := requirements.Dependencies[alias]
		if pinned[mustSourceKey(req)] || !recoverableContinuationRequirement(req) {
			continue
		}
		if candidates == nil {
			view, err := loadSavedContinuationCandidates(ctx, app)
			if err != nil {
				return previous, err
			}
			candidates = &view
		}
		old, err := candidates.lookup(mustSourceKey(req))
		if err != nil {
			return previous, err
		}
		pin, err := recoverMissingContinuationPin(ctx, app, requirements, req, old)
		if err != nil {
			return previous, err
		}
		if pin.TreeDigest != "" {
			seed.Packages = append(seed.Packages, pin)
		}
	}
	return seed, nil
}

func recoverableContinuationRequirement(req environment.Requirement) bool {
	return req.Registry != nil && req.Registry.Selector.Kind == environment.SelectorRelease ||
		(req.Git != nil && req.Git.Kind != environment.SkillKind || req.Archive != nil) && environment.MovingRequirement(req)
}

func recoverMissingContinuationPin(ctx context.Context, app App, requirements environment.Requirements, req environment.Requirement, old *domain.Installation) (environment.LockedPackage, error) {
	if old == nil {
		return environment.LockedPackage{}, nil
	}
	for _, binding := range old.Clients {
		if !slices.Contains(requirements.Targets[binding.ClientID], req.Alias) {
			return environment.LockedPackage{}, nil
		}
	}
	if req.Registry != nil {
		return recoverDirectoryContinuationPin(ctx, app, requirements, req, *old)
	}
	if old.OriginMode != domain.OriginModeDirect {
		return environment.LockedPackage{}, nil
	}
	return recoverDirectContinuationPin(ctx, app, requirements, req, *old)
}

func recoverDirectContinuationPin(ctx context.Context, app App, requirements environment.Requirements, req environment.Requirement, old domain.Installation) (environment.LockedPackage, error) {
	spec, err := sourcespec.Parse(old.Source.RequestedSource)
	if err != nil {
		return environment.LockedPackage{}, fmt.Errorf("cannot reconcile the recorded source request: %w", err)
	}
	requested := directRequirement(spec)
	if requested.Git != nil && requested.Git.Path == "" {
		requested.Git.Path = old.Source.PackageSubpath
	}
	if !req.SameSource(requested) {
		return environment.LockedPackage{}, nil
	}
	selector := req.RequestedSelector()
	omitted := selector.Kind == environment.SelectorDefault ||
		selector.Kind == environment.SelectorArchive && selector.Value == ""
	if !omitted && selector != requested.RequestedSelector() {
		// A manually declared different selector is not evidence of an
		// interrupted continuation. Resolve ordinary lock intent without
		// adopting the existing binding; sync retains its ownership guard.
		return environment.LockedPackage{}, nil
	}
	if _, err := pinExistingDirectSource(spec, old.Source); err != nil {
		return environment.LockedPackage{}, err
	}
	var targets []string
	for _, target := range dependencyRequirementTargets(requirements, req.Alias) {
		targets = append(targets, string(target))
	}
	if err := app.checkEnterpriseRequirement(ctx, req, targets); err != nil {
		return environment.LockedPackage{}, err
	}
	pin := recordedContinuationPin(req, old)
	return hydrateRecordedDependencyInventory(ctx, app, pin)
}

// Reconstruct only the exact release selected by the interrupted saved add.
// The recorded live installation is a selection hint, not fresh admission:
// reacquire immutable bytes, inventory and signed policy through existing paths.
func recoverDirectoryContinuationPin(ctx context.Context, app App, requirements environment.Requirements, req environment.Requirement, old domain.Installation) (environment.LockedPackage, error) {
	origin := old.Directory
	if old.OriginMode != domain.OriginModeDirectory || origin == nil ||
		req.Registry.Distribution != origin.DistributionID ||
		req.Registry.Selector.Value != fmt.Sprint(origin.DesiredReleaseSequence) {
		return environment.LockedPackage{}, nil
	}
	targets := clientIDStrings(dependencyRequirementTargets(requirements, req.Alias))
	sort.Strings(targets)
	if err := app.checkEnterpriseRequirement(ctx, req, targets); err != nil {
		return environment.LockedPackage{}, err
	}
	pin := environment.LockedPackage{Alias: req.Alias, SourceKey: mustSourceKey(req), Targets: targets,
		DigestAlgorithm: domain.TreeDigestAlgorithm, TreeDigest: old.Source.TreeDigest, ManifestDigest: old.Package.ManifestDigest,
		Source: environment.LockedSource{Registry: &environment.LockedRegistrySource{
			FeedID: origin.FeedID, Distribution: req.Registry.Distribution,
			ProductID: origin.ProductID, DistributionID: origin.DistributionID, ReleaseSequence: origin.DesiredReleaseSequence,
			Requested: req.Registry.Selector, Repository: old.Source.Repository, Path: old.Source.PackageSubpath, Commit: old.Source.ResolvedRevision,
		}}}
	pin, err := hydrateRecordedDependencyInventory(ctx, app, pin)
	if err != nil {
		return environment.LockedPackage{}, err
	}
	recorded := recordedDirectoryRelease(old, origin.DesiredReleaseSequence, old.Source.ResolvedRevision)
	loaded, err := materializeLockedPackage(ctx, app, pin, false, recorded, domain.DirectoryNewTarget)
	if err != nil {
		return environment.LockedPackage{}, err
	}
	if loaded.cleanup != nil {
		if err := loaded.cleanup(); err != nil {
			return environment.LockedPackage{}, err
		}
	}
	return pin, nil
}

func recordedContinuationPin(req environment.Requirement, old domain.Installation) environment.LockedPackage {
	pin := environment.LockedPackage{Alias: req.Alias, SourceKey: mustSourceKey(req), DigestAlgorithm: domain.TreeDigestAlgorithm,
		TreeDigest: old.Source.TreeDigest, ManifestDigest: old.Package.ManifestDigest}
	if req.Git != nil {
		source := req.Git
		pin.Source.Git = &environment.LockedGitSource{Repository: source.Repository, URL: source.URL, Path: source.Path,
			Requested: source.Selector, Commit: old.Source.ResolvedRevision}
	} else {
		source := req.Archive
		pin.Source.Archive = &environment.LockedArchiveSource{URL: source.URL, Path: source.Path,
			RequestedSHA256: source.SHA256, SHA256: old.Source.ArchiveSHA256}
	}
	return pin
}

// A graph conflict must not silently fall back to a fresh moving revision.
func verifyRecoveredContinuationPins(recovered []environment.LockedPackage, locked environment.Lock) error {
	for _, pin := range recovered {
		found := false
		for _, resolved := range locked.Packages {
			if environment.SamePin(pin, resolved) {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("cannot reconcile %s without changing the existing installation pin", pin.Alias)
		}
	}
	return nil
}
