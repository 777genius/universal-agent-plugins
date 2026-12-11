package codex

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

func TestRecordedCodexRegistryRequiresExactLocalRegistration(t *testing.T) {
	root := tempRoot(t)
	artifact := tempRoot(t)
	marketplace := shared.ManagedMarketplaceName("demo-managed")
	plan := domain.DeliveryPlan{Scope: domain.ScopeUser, NativeRegistryRoot: root, DeclaredName: "demo", ActivePath: artifact, PhysicalArtifactID: "demo-managed"}
	binding := domain.ClientBinding{ClientID: string(domain.ClientCodex), Scope: string(domain.ScopeUser), NativeProfileRoot: root, TargetLocator: artifact, PhysicalArtifact: "demo-managed"}
	client := domain.DetectedClient{ClientID: domain.ClientCodex, ConfigRoot: root}
	plugin := fmt.Sprintf("[plugins.%q]\nenabled = true\n", "demo@"+marketplace)
	market := func(path string) string {
		return fmt.Sprintf("[marketplaces.%q]\nsource_type = \"local\"\nsource = %q\n", marketplace, path)
	}
	// An unrelated future cache layout is deliberately not part of exact
	// registration proof, and a stale cache cannot substitute for config.
	cache := filepath.Join(root, "plugins", "cache", marketplace, "demo", "1.0.0")
	if err := os.MkdirAll(cache, 0700); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, config string
		want         clients.RegistryFinding
	}{
		{"exact", plugin + market(artifact), clients.RegistryExpected},
		{"missing plugin", market(artifact), clients.RegistryClear},
		{"disabled plugin", fmt.Sprintf("[plugins.%q]\nenabled = false\n", "demo@"+marketplace) + market(artifact), clients.RegistryIndeterminate},
		{"invalid config", "[", clients.RegistryIndeterminate},
		{"missing marketplace", plugin, clients.RegistryClear},
		{"wrong source", plugin + market(tempRoot(t)), clients.RegistryIndeterminate},
		{"stale cache only", "", clients.RegistryClear},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(root, "config.toml"), []byte(tc.config), 0600); err != nil {
				t.Fatal(err)
			}
			got, err := New().InspectRecordedRegistry(t.Context(), client, plan, binding)
			if got != tc.want || (err != nil) != (tc.want == clients.RegistryIndeterminate) {
				t.Fatalf("finding=%v want=%v err=%v", got, tc.want, err)
			}
		})
	}
}
