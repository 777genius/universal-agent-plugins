package agentpluginscli

import (
	"fmt"
	"strings"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/sourcespec"
)

// retainSavedLiveDirectoryRelease is source selection only. The existing
// ownership guard remains authoritative until the full saved-add transition
// proves every retained binding. A current feed must identify the product;
// never infer a package source from a same-name native configuration.
func retainSavedLiveDirectoryRelease(snapshot domain.DirectorySnapshot, state domain.StateFileV2, selector string, scope domain.InstallScope, feed string, request packageResolutionRequest) (packageResolutionRequest, error) {
	if request.Recorded != nil {
		return request, nil
	}
	if product, err := directorySelectorProductID(snapshot, selector); err == nil {
		return retainSavedLiveDirectoryProduct(state, selector, product, scope, feed, request)
	}
	// The authoritative resolver owns not-found and ambiguous selectors.
	return request, nil
}

func (app App) retainDirectorySource(snapshot domain.DirectorySnapshot, state domain.StateFileV2, selector string, request packageResolutionRequest) (packageResolutionRequest, error) {
	if request.RetainSavedLive {
		return retainSavedLiveDirectoryRelease(snapshot, state, selector, app.scope(), directoryFeedForClient(app.DirectoryClient), request)
	}
	return retainDirectoryRelease(snapshot, state, selector, request)
}

func retainSavedLiveDirectoryProduct(state domain.StateFileV2, selector, product string, scope domain.InstallScope, feed string, request packageResolutionRequest) (packageResolutionRequest, error) {
	var candidate *domain.Installation
	for i := range state.Installations {
		installation := &state.Installations[i]
		if installation.Directory == nil || installation.Directory.ProductID != product ||
			(strings.Contains(selector, "/") && installation.Directory.DistributionID != selector) {
			continue
		}
		if len(installation.Clients) == 0 {
			continue
		}
		if candidate != nil {
			return request, fmt.Errorf("retained Directory state for product %q is ambiguous; use installation_id", product)
		}
		candidate = installation
	}
	if candidate == nil || !samePinLiveInstallation(state, *candidate, scope) || candidate.Directory.FeedID != feed {
		return request, nil
	}
	return withRecordedDirectoryRelease(request, *candidate), nil
}

// samePinLiveInstallation is deliberately only a selection predicate: it does
// not attest native projection, physical ownership or mutation readiness.
func samePinLiveInstallation(state domain.StateFileV2, installation domain.Installation, scope domain.InstallScope) bool {
	if installation.NeedsRebind || installation.InstallationID == "" || len(installation.Clients) == 0 ||
		installation.Package.FormatID != domain.FormatIDAgentPluginsV1 ||
		installation.Source.SourceBindingID == "" || installation.Source.TreeDigest == "" ||
		installation.Package.ManifestDigest == "" || !recordedRemoteRevision(installation) {
		return false
	}
	for _, receipt := range state.EnvironmentReceipts {
		if receipt.InstallationID == installation.InstallationID {
			return false
		}
		if _, exists := installation.Clients[receipt.ClientBindingID]; exists {
			return false
		}
	}
	seen := map[string]bool{}
	for id, binding := range installation.Clients {
		if seen[binding.ClientID] || !samePinLiveBinding(installation, id, binding, scope) {
			return false
		}
		seen[binding.ClientID] = true
	}
	return true
}

func recordedRemoteRevision(installation domain.Installation) bool {
	source := installation.Source
	switch installation.OriginMode {
	case domain.OriginModeDirectory:
		return installation.Directory != nil && installation.Directory.DistributionID != "" &&
			installation.Directory.DesiredReleaseSequence != 0 && source.Repository != "" &&
			sourcespec.ValidCommit(source.ResolvedRevision)
	case domain.OriginModeDirect:
		if installation.Directory != nil {
			return false
		}
		if source.SourceKind == "archive" {
			return source.SourceURL != "" && sourcespec.ValidSHA256(source.ArchiveSHA256) &&
				source.ResolvedRevision == "sha256:"+source.ArchiveSHA256
		}
		return (source.SourceKind == "git" && source.SourceURL != "" || source.SourceKind == "" && source.Repository != "") &&
			sourcespec.ValidCommit(source.ResolvedRevision)
	default:
		return false
	}
}

func samePinLiveBinding(installation domain.Installation, id string, binding domain.ClientBinding, scope domain.InstallScope) bool {
	revision := binding.PackageRevision
	if id == "" || binding.ClientBindingID != id || binding.ClientID == "" ||
		binding.Scope != string(scope) || binding.Materialization != domain.MaterializationMaterialized ||
		binding.PendingNativeIntent != nil || binding.NativeActivationAttempt != "" ||
		revision == nil || revision.Skill != nil || revision.WebSkill != nil ||
		revision.ResolvedRevision != installation.Source.ResolvedRevision ||
		revision.TreeDigest != installation.Source.TreeDigest || revision.ManifestDigest != installation.Package.ManifestDigest {
		return false
	}
	if installation.Directory == nil {
		return revision.DistributionID == "" && revision.ReleaseSequence == 0
	}
	return revision.DistributionID == installation.Directory.DistributionID &&
		revision.ReleaseSequence == installation.Directory.DesiredReleaseSequence
}
