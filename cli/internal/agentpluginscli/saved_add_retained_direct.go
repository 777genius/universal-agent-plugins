package agentpluginscli

import (
	"context"
	"errors"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/sourcespec"
)

// Resolve a canonical direct source against recorded local state before asking
// a remote moving selector for a revision. The existing saved ownership
// guards still decide whether that installation can be changed.
func retainedLiveDirectSource(ctx context.Context, app App, spec sourcespec.Spec, requirement environment.Requirement) (sourcespec.Spec, *domain.Installation, error) {
	if app.Installer == nil || app.StateStore == nil || requirement.Git == nil && requirement.Archive == nil {
		return spec, nil, nil
	}
	key, err := requirement.SourceKey()
	if err != nil {
		return spec, nil, err
	}
	candidate, err := savedContinuationCandidate(ctx, app, key)
	if err != nil || candidate == nil || candidate.OriginMode != domain.OriginModeDirect {
		return spec, nil, err
	}
	// Admission must see the original requested selector, not the immutable
	// revision substituted solely to acquire the old package.
	if err := app.checkEnterpriseRequirement(ctx, requirement, nil); err != nil {
		return spec, nil, err
	}
	pinned, err := pinExistingDirectSource(spec, candidate.Source)
	if err != nil {
		return spec, nil, err
	}
	return pinned, candidate, nil
}

// Preserve the canonical endpoint and package path already selected by the
// parser. An explicit different revision is not silently substituted.
func pinExistingDirectSource(spec sourcespec.Spec, recorded domain.SourceBinding) (sourcespec.Spec, error) {
	if spec.Archive != nil {
		source := *spec.Archive
		if recorded.SourceKind != "archive" || recorded.SourceURL != source.URL || recorded.PackageSubpath != source.Path {
			return spec, errors.New("existing archive coordinates differ from the requested source")
		}
		if source.SHA256 != "" && source.SHA256 != recorded.ArchiveSHA256 {
			return spec, errors.New("existing installation uses a different archive checksum; update it separately")
		}
		source.SHA256 = recorded.ArchiveSHA256
		spec.Archive = &source
		return spec, nil
	}
	if spec.Git == nil {
		return spec, errors.New("existing installation has no direct source")
	}
	source := *spec.Git
	if source.Repository != recorded.Repository || source.Path != recorded.PackageSubpath ||
		(source.Repository == "" && source.URL != recorded.SourceURL) {
		return spec, errors.New("existing Git coordinates differ from the requested source")
	}
	if source.Commit != "" && source.Commit != recorded.ResolvedRevision ||
		source.Ref != "" && spec.Requested != recorded.RequestedSource {
		return spec, errors.New("existing installation uses a different Git revision or selector; update it separately")
	}
	source.Commit, source.Ref = recorded.ResolvedRevision, ""
	spec.Git = &source
	return spec, nil
}

// retainDirectAddIntent keeps portable requested intent distinct from the
// immutable coordinates used for acquisition. Never rewrite the resolved pin.
func retainDirectAddIntent(result *directPackage, requested environment.Requirement, existing *domain.Installation) error {
	if existing == nil {
		return nil
	}
	if result.loaded.envelope.TreeDigest != existing.Source.TreeDigest ||
		result.loaded.envelope.ManifestDigest != existing.Package.ManifestDigest {
		return errors.New("existing installation bytes differ from the recorded package pin")
	}
	switch {
	case requested.Git != nil && result.requirement.Git != nil && result.pin.Source.Git != nil:
		result.requirement.Git.Selector = requested.Git.Selector
		result.pin.Source.Git.Requested = requested.Git.Selector
	case requested.Archive != nil && result.requirement.Archive != nil && result.pin.Source.Archive != nil:
		result.requirement.Archive.SHA256 = requested.Archive.SHA256
		result.pin.Source.Archive.RequestedSHA256 = requested.Archive.SHA256
	default:
		return errors.New("existing installation source kind differs from acquisition")
	}
	return nil
}
