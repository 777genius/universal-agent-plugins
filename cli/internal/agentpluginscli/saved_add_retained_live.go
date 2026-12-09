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
	product, err := directorySelectorProductID(snapshot, selector)
	if err != nil {
		// The authoritative resolver owns not-found and ambiguous selectors.
		return request, nil
	}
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
		installation.Package.ManifestDigest == "" || !sourcespec.ValidCommit(installation.Source.ResolvedRevision) {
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
	if installation.OriginMode != domain.OriginModeDirectory || installation.Directory == nil ||
		installation.Directory.DistributionID == "" || installation.Directory.DesiredReleaseSequence == 0 ||
		installation.Source.Repository == "" {
		return false
	}
	seen := map[string]bool{}
	for id, binding := range installation.Clients {
		if seen[binding.ClientID] || !samePinLiveDirectoryBinding(installation, id, binding, scope) {
			return false
		}
		seen[binding.ClientID] = true
	}
	return true
}

func samePinLiveDirectoryBinding(installation domain.Installation, id string, binding domain.ClientBinding, scope domain.InstallScope) bool {
	revision := binding.PackageRevision
	return id != "" && binding.ClientBindingID == id && binding.ClientID != "" &&
		binding.Scope == string(scope) && binding.Materialization == domain.MaterializationMaterialized &&
		binding.PendingNativeIntent == nil && binding.NativeActivationAttempt == "" &&
		revision != nil && revision.Skill == nil && revision.WebSkill == nil &&
		revision.ResolvedRevision == installation.Source.ResolvedRevision &&
		revision.TreeDigest == installation.Source.TreeDigest && revision.ManifestDigest == installation.Package.ManifestDigest &&
		revision.DistributionID == installation.Directory.DistributionID &&
		revision.ReleaseSequence == installation.Directory.DesiredReleaseSequence
}
