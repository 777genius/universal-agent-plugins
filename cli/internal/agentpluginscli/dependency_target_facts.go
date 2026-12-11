package agentpluginscli

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

// Native User siblings participate in compatibility planning without becoming
// mutation targets. Obtain only their adapter-required missing version, using
// the existing identity-bound targeted probe rather than persisted evidence.
func (adapter *dependencyInstaller) ensureDependencySiblingVersions(ctx context.Context, view installer.Inspection, installationID, selectedClientID string, operation installer.Operation) error {
	if adapter.app.scope() != domain.ScopeUser || operation == installer.OpRemove {
		return nil
	}
	var targets []domain.ClientID
	for _, installation := range view.Installations {
		if installation.InstallationID != installationID {
			continue
		}
		for _, binding := range installation.Bindings {
			if binding.ClientID == selectedClientID {
				continue
			}
			sibling, ok := adapter.detected[domain.ClientID(binding.ClientID)]
			if !ok || !dependencySiblingRootsUsable(adapter.app, sibling) {
				if adapter.retainsUndetectedInstallSibling(installationID, binding.BindingID, operation) {
					continue
				}
				return fmt.Errorf("installed sibling %s is not detected", binding.ClientID)
			}
			if dependencyNativeConfigRoot(adapter.app, sibling) != "" {
				targets = append(targets, sibling.ClientID)
			}
		}
	}
	if len(targets) == 0 {
		return nil
	}
	return ensureSelectedProjectVersions(ctx, adapter.app, adapter.opts, targets, adapter.detected)
}

func (adapter *dependencyInstaller) populateDependencyTargets(view installer.Inspection, installationID string, request *installer.Request) error {
	for _, installation := range view.Installations {
		if installation.InstallationID != installationID {
			continue
		}
		for _, binding := range installation.Bindings {
			if binding.ClientID == request.ClientID {
				continue
			}
			sibling, ok := adapter.detected[domain.ClientID(binding.ClientID)]
			if !ok || !dependencySiblingRootsUsable(adapter.app, sibling) {
				if adapter.retainsUndetectedInstallSibling(installationID, binding.BindingID, request.Operation) {
					continue
				}
				return fmt.Errorf("installed sibling %s is not detected", binding.ClientID)
			}
			request.KnownTargets = append(request.KnownTargets, installer.TargetFacts{ClientID: binding.ClientID, BindingID: binding.BindingID, ConfigRoot: sibling.ConfigRoot, NativeConfigRoot: dependencyNativeConfigRoot(adapter.app, sibling), Executable: backendExecutable(sibling, adapter.detected, adapter.app.scope()), Version: sibling.Version, Surfaces: slices.Clone(sibling.Surfaces), ManagedPolicy: slices.Clone(sibling.ManagedPolicy)})
		}
	}
	return nil
}

// dependencySiblingRootsUsable mirrors the root admission rules used by
// installer.TargetFacts. A failed detection row is not ambient authority; a
// retained binding can instead be proven from its sealed recorded profile.
func dependencySiblingRootsUsable(app App, sibling domain.DetectedClient) bool {
	if sibling.Status != domain.DetectionDetected || sibling.DetectionError != nil {
		return false
	}
	if dependencyRootUsable(sibling.ConfigRoot) {
		return true
	}
	return sibling.ConfigRoot == "" && app.scope() == domain.ScopeUser &&
		dependencyRootUsable(dependencyNativeConfigRoot(app, sibling))
}

func dependencyRootUsable(root string) bool {
	if root == "" || !utf8.ValidString(root) || len(root) > 4096 ||
		!filepath.IsAbs(root) || filepath.Clean(root) != root || strings.ContainsRune(root, 0) {
		return false
	}
	volume := filepath.VolumeName(root)
	return !strings.HasPrefix(volume, "\\\\") && !strings.HasPrefix(volume, "//")
}

// Adding a target at the exact continuation pin does not update an existing
// sibling. Only the sealed continuation proof can authorize omitting missing
// ambient User facts; update, repair and ordinary install keep their fences.
func (adapter *dependencyInstaller) retainsUndetectedInstallSibling(installationID, bindingID string, operation installer.Operation) bool {
	if operation != installer.OpInstall || adapter.app.scope() != domain.ScopeUser {
		return false
	}
	continuation := adapter.continuation
	if continuation == nil {
		continuation = adapter.app.continuationPreview
	}
	return continuation != nil && continuation.RetainsBinding(installationID, bindingID)
}
