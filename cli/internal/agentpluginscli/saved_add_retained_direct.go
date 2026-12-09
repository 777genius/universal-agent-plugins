package agentpluginscli

import (
	"context"
	"errors"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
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
	view, err := app.Installer.Inspect(ctx)
	if err != nil {
		return spec, nil, err
	}
	if view.Recovery.Required {
		return spec, nil, installer.ErrRecoveryRequired
	}
	id := ""
	for _, item := range view.Installations {
		if item.SourceKey == key && len(item.Bindings) > 0 {
			if id != "" {
				return spec, nil, errors.New("existing installation source is ambiguous")
			}
			id = item.InstallationID
		}
	}
	if id == "" {
		return spec, nil, nil
	}
	state, err := app.StateStore.Load()
	if err != nil {
		return spec, nil, err
	}
	for _, item := range state.Installations {
		if item.InstallationID != id || item.OriginMode != domain.OriginModeDirect || !samePinLiveInstallation(state, item, app.scope()) {
			continue
		}
		pinned, err := pinExistingDirectSource(spec, item.Source)
		if err != nil {
			return spec, nil, err
		}
		return pinned, &item, nil
	}
	return spec, nil, nil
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
