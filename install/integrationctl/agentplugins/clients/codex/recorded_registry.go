package codex

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

var _ clients.RecordedRegistryInspector = (*Adapter)(nil)

// InspectRecordedRegistry proves both halves of the exact local registration.
// A stale cached plugin or a same-name marketplace is not evidence. Unlike
// general collision discovery, this does not scan other plugins' cache trees.
func (*Adapter) InspectRecordedRegistry(ctx context.Context, client domain.DetectedClient, plan domain.DeliveryPlan, binding domain.ClientBinding) (clients.RegistryFinding, error) {
	if err := ctx.Err(); err != nil {
		return clients.RegistryIndeterminate, err
	}
	if plan.Scope != domain.ScopeUser || binding.Scope != string(plan.Scope) ||
		binding.NativeProfileRoot == "" || binding.PhysicalArtifact != plan.PhysicalArtifactID ||
		binding.TargetLocator != plan.ActivePath {
		return clients.RegistryIndeterminate, fmt.Errorf("recorded Codex registration identity differs")
	}
	if err := validateProfile(client.ConfigRoot, plan.NativeRegistryRoot); err != nil {
		return clients.RegistryIndeterminate, err
	}
	if err := ValidateBindingProfile(client.ConfigRoot, binding); err != nil {
		return clients.RegistryIndeterminate, err
	}
	marketplace := shared.ManagedMarketplaceName(binding.PhysicalArtifact)
	finding, err := inspectRecordedConfig(client.ConfigRoot, marketplace, plan.DeclaredName, binding.TargetLocator)
	if err != nil {
		return finding, err
	}
	return finding, ctx.Err()
}

func inspectRecordedConfig(root, marketplace, declaredName, artifact string) (clients.RegistryFinding, error) {
	body, err := os.ReadFile(filepath.Join(root, "config.toml"))
	if os.IsNotExist(err) {
		return clients.RegistryClear, nil
	}
	if err != nil {
		return clients.RegistryIndeterminate, err
	}
	var document map[string]any
	if err := toml.Unmarshal(body, &document); err != nil {
		return clients.RegistryIndeterminate, err
	}
	registered, err := managedCodexMarketplaceInDocument(document, marketplace, artifact)
	if err != nil {
		return clients.RegistryIndeterminate, err
	}
	if !registered {
		return clients.RegistryClear, nil
	}
	return recordedPluginEnabled(document, declaredName+"@"+marketplace)
}

func recordedPluginEnabled(document map[string]any, key string) (clients.RegistryFinding, error) {
	value, present := document["plugins"]
	if !present {
		return clients.RegistryClear, nil
	}
	plugins, ok := value.(map[string]any)
	if !ok {
		return clients.RegistryIndeterminate, fmt.Errorf("unrecognized Codex plugin registry")
	}
	value, present = plugins[key]
	if !present {
		return clients.RegistryClear, nil
	}
	entry, ok := value.(map[string]any)
	if !ok {
		return clients.RegistryIndeterminate, fmt.Errorf("unrecognized Codex plugin entry")
	}
	if enabled, present := entry["enabled"]; present && enabled != true {
		return clients.RegistryIndeterminate, fmt.Errorf("recorded Codex plugin is disabled or has unrecognized enablement")
	}
	return clients.RegistryExpected, nil
}
