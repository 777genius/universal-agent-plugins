package usecase

import (
	"strings"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// An already environment-owned installation can predate the saved Git identity
// convention. Keep its recorded binding ID across add, update and repair only
// when the exact installation, immutable source coordinates and every live
// owner receipt agree. Revision and digest still come from the acquired input;
// ordinary lifecycle checks decide whether they may change.
func retainedEnvironmentSourceID(state domain.StateFileV2, installation domain.Installation, input AddInput) (string, bool) {
	authority := input.EnvironmentAuthority
	if authority == nil || authority.InstallationID != installation.InstallationID ||
		authority.EnvironmentID == "" || authority.Alias == "" || authority.SourceKey == "" ||
		input.InstallationID != installation.InstallationID || installation.NeedsRebind ||
		len(installation.Clients) == 0 || installation.Source.SourceBindingID == "" ||
		!sameEnvironmentSource(installation, input) {
		return "", false
	}
	for _, binding := range installation.Clients {
		if !ownedEnvironmentSourceBinding(state, authority, installation.InstallationID, binding) {
			return "", false
		}
	}
	return installation.Source.SourceBindingID, true
}

func ownedEnvironmentSourceBinding(state domain.StateFileV2, authority *domain.EnvironmentAuthority, installationID string, binding domain.ClientBinding) bool {
	for _, receipt := range state.EnvironmentReceipts {
		if receipt.InstallationID != installationID || receipt.ClientBindingID != binding.ClientBindingID {
			continue
		}
		return receipt.EnvironmentID == authority.EnvironmentID && receipt.Alias == authority.Alias &&
			receipt.SourceKey == authority.SourceKey && receipt.ClientID == binding.ClientID &&
			receipt.Phase == "committed" && binding.PackageRevision != nil &&
			receipt.PackageDigest == binding.PackageRevision.TreeDigest
	}
	return false
}

func sameEnvironmentSource(installation domain.Installation, input AddInput) bool {
	old, next := installation.Source, input.Envelope.Source
	if normalizedOriginMode(input.OriginMode) != installation.OriginMode ||
		old.StableSourceKey != "" || next.StableSourceKey != "" || next.Skill != nil || next.WebSkill != nil ||
		old.Repository != next.Repository || old.PackageSubpath != next.PackageSubpath ||
		old.SourceKind != next.SourceKind || old.SourceURL != next.SourceURL {
		return false
	}
	if installation.OriginMode == domain.OriginModeDirectory {
		return sameEnvironmentDirectory(installation, input)
	}
	// The stored owner receipt is already validated against the canonical source
	// key by the state store. Preserve only remote source identities.
	return installation.OriginMode == domain.OriginModeDirect && installation.Directory == nil &&
		input.DirectoryResolution == nil && (old.Repository != "" ||
		(old.SourceKind == "archive" || old.SourceKind == "git") && old.SourceURL != "")
}

func findRepairSourceInstallation(state domain.StateFileV2, input AddInput) (int, bool) {
	index, found := findSourceInstallation(state, domain.ComputeSourceBindingID(input.Envelope.Source))
	if found && state.Installations[index].InstallationID == input.InstallationID {
		return index, true
	}
	for index, installation := range state.Installations {
		if installation.InstallationID == input.InstallationID {
			_, ok := retainedEnvironmentSourceID(state, installation, input)
			return index, ok
		}
	}
	return -1, false
}

func sameEnvironmentDirectory(installation domain.Installation, input AddInput) bool {
	before, after := installation.Directory, input.DirectoryResolution
	return before != nil && after != nil && before.FeedID == after.FeedID &&
		before.ProductID == after.ProductID && before.DistributionID == after.DistributionID &&
		input.EnvironmentAuthority.SourceKey == "directory:"+strings.ToLower(before.DistributionID)
}
