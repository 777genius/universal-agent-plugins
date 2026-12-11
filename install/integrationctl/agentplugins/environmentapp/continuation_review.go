package environmentapp

import (
	"reflect"
	"slices"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

// The handle is an authority for one reviewed package, not a generic
// permission to adopt an installation during any environment change.
func (service Service) validateContinuation(change Change) error {
	if change.Continuation == nil {
		return nil
	}
	if service.Installer == nil || change.RepairOnly || len(change.Aliases) != 1 {
		return installer.ErrInvalidHandle
	}
	var pin *environment.LockedPackage
	for i := range change.Lock.Packages {
		pkg := &change.Lock.Packages[i]
		if pkg.Alias != change.Aliases[0] {
			continue
		}
		if pin != nil {
			return installer.ErrPlanChanged
		}
		pin = pkg
	}
	if pin == nil || len(change.Plan.Bindings) == 0 {
		return installer.ErrPlanChanged
	}
	for _, binding := range change.Plan.Bindings {
		if binding.Alias != pin.Alias || binding.Action == environment.ActionRemove ||
			!slices.Contains(pin.Targets, binding.ClientID) || binding.Package == nil ||
			!reflect.DeepEqual(*binding.Package, *pin) {
			return installer.ErrPlanChanged
		}
	}
	review := installer.ContinuationReview{
		EnvironmentID: change.Plan.EnvironmentID, Alias: pin.Alias, SourceKey: pin.SourceKey,
		TreeDigest: pin.TreeDigest, ManifestDigest: pin.ManifestDigest, Revision: pin.Revision(),
		Targets: pin.Targets,
	}
	if registry := pin.Source.Registry; registry != nil {
		review.ProductID, review.DistributionID, review.FeedID = registry.ProductID, registry.DistributionID, registry.FeedID
		review.ReleaseSequence = registry.ReleaseSequence
	}
	return service.Installer.ValidateContinuationReview(change.Continuation, review)
}
