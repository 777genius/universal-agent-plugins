package agentpluginscli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// TestAddDryRunWithholdsEnvReferenceFromLiteralClients runs the public add
// command for one package across a client that expands ${NAME} and three that
// would read it as literal text. The reference-free server reaches everyone.
// Remote servers keep the fixture free of the managed stdio launcher; the
// planner tests cover the same refusal for a stdio environment value.
func TestAddDryRunWithholdsEnvReferenceFromLiteralClients(t *testing.T) {
	t.Parallel()
	claude := fixtureClient(t, domain.ClientClaude)
	claude.ExecutablePath = "/test/bin/claude"
	clients := []domain.DetectedClient{claude, fixtureClient(t, domain.ClientCursor), fixtureClient(t, domain.ClientOpenCode), fixtureClient(t, domain.ClientCodex)}
	source := writeCLIPlugin(t)
	body := `{"$schema":"https://agent-plugins.org/schemas/1.0.0/mcp.schema.json","mcpServers":{
"keyed":{"type":"streamable-http","url":"https://example.test/mcp","headers":{"Authorization":"Bearer ${API_KEY}"}},
"plain":{"type":"streamable-http","url":"https://example.test/mcp"}}}`
	if err := os.WriteFile(filepath.Join(source, "mcp.json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout, _, err := newCLIFixture(t, clients).execute(false, "add", source, "--target", "claude,cursor,opencode,codex", "--dry-run", "--format", "json")
	if err != nil {
		t.Fatalf("%v\n%s", err, stdout)
	}
	var output struct {
		Data struct {
			Targets []struct {
				Target string `json:"target"`
				Output struct {
					Result struct {
						Plan domain.DeliveryPlan `json:"plan"`
					} `json:"result"`
				} `json:"output"`
			} `json:"targets"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &output); err != nil {
		t.Fatalf("%v\n%s", err, stdout)
	}
	want := map[string]string{"claude": "", "cursor": "env_interpolation_not_supported_by_client", "opencode": "env_interpolation_not_supported_by_client", "codex": "env_interpolation_not_supported_by_client"}
	for _, target := range output.Data.Targets {
		reason, ok := want[target.Target]
		if !ok {
			t.Fatalf("unexpected target %q", target.Target)
		}
		delete(want, target.Target)
		got := map[string]domain.ComponentDecision{}
		for _, component := range target.Output.Result.Plan.Components {
			got[component.Name] = component
		}
		keyed, plain := got["keyed"], got["plain"]
		if len(got) != 2 || plain.Support == "" || plain.Support == domain.SupportUnsupported || plain.Reason != "" {
			t.Fatalf("%s withheld the reference-free server: %+v", target.Target, plain)
		}
		if keyed.Reason != reason || (reason == "") != (keyed.Support != domain.SupportUnsupported) {
			t.Fatalf("%s keyed server = %+v, want reason %q", target.Target, keyed, reason)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing targets %v\n%s", want, stdout)
	}
}
