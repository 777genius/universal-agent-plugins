package providers

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/grok"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// Grok 2 discovers root plugin.json first, hiding the native MCP reference.
// Only the owned delivery copy may omit that portable manifest.
func TestGrokUserProjectionOmitsShadowManifestPreservesSource(t *testing.T) {
	envelope := stagingEnvelope(t)
	sourceBefore, err := os.ReadFile(filepath.Join(envelope.SnapshotRoot, "plugin.json"))
	if err != nil {
		t.Fatal(err)
	}
	registry, err := clients.NewRegistry(grok.New())
	if err != nil {
		t.Fatal(err)
	}
	stager := testStager(Stager{Registry: registry})
	plan := stagingPlan(t, domain.ClientGrok, domain.PackageNative)
	delivery, err := stager.Stage(t.Context(), envelope, plan, "TEST-grok-manifest", domain.CompatibilityHints{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := os.RemoveAll(delivery.StagingPath); err != nil {
			t.Error(err)
		}
	}()
	if _, err := os.Lstat(filepath.Join(delivery.StagingPath, "plugin.json")); !os.IsNotExist(err) {
		t.Fatalf("portable manifest still shadows native Grok manifest: %v", err)
	}
	body, err := os.ReadFile(filepath.Join(delivery.StagingPath, ".grok-plugin", "plugin.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest map[string]any
	if err := json.Unmarshal(body, &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest["name"] != "demo" || manifest["mcpServers"] != "./mcp.json" || manifest["skills"] != "./skills/" {
		t.Fatalf("native Grok manifest lost selected components: %s", body)
	}
	body, err = os.ReadFile(filepath.Join(delivery.StagingPath, "mcp.json"))
	if err != nil {
		t.Fatal(err)
	}
	var mcp struct {
		Servers map[string]struct {
			URL string `json:"url"`
		} `json:"mcpServers"`
	}
	if err := json.Unmarshal(body, &mcp); err != nil {
		t.Fatal(err)
	}
	if len(mcp.Servers) != 1 || mcp.Servers["notion"].URL != "https://mcp.notion.com/mcp" {
		t.Fatalf("native MCP lost selected URL: %s", body)
	}
	if err := stager.Verify(t.Context(), delivery.StagingPath, delivery.ArtifactDigest); err != nil {
		t.Fatal(err)
	}
	sourceAfter, err := os.ReadFile(filepath.Join(envelope.SnapshotRoot, "plugin.json"))
	if err != nil || string(sourceAfter) != string(sourceBefore) {
		t.Fatalf("projection changed canonical portable manifest: %v", err)
	}
}
