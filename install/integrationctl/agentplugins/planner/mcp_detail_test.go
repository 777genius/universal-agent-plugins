package planner

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

func TestPlannerMCPDetailShowsWhatRunsWithoutSecretValues(t *testing.T) {
	t.Parallel()
	const secret = "s3cr3t-value"
	envelope := domain.PackageEnvelope{
		Manifest: domain.PluginManifest{Name: "demo", Version: "1.0.0"},
		MCP: domain.MCPComponent{Present: true, Enabled: true, Servers: map[string]domain.MCPServer{
			"local": {Name: "local", Type: "stdio", Decoded: map[string]any{
				"command": "npx",
				"args":    []any{"-y", "@scope/server", "--root=${PLUGIN_ROOT}", "rm -rf ~", "\u202egnp.exe"},
				"env":     map[string]any{"REGION": "eu-" + secret, "API_KEY": secret},
				"cwd":     secret,
			}, StdioRequirement: &domain.StdioRequirement{Command: "npx", Kind: domain.ExecutableBare}},
			"remote": {Name: "remote", Type: "streamable-http", Decoded: map[string]any{
				"url":     "https://user:" + secret + "@mcp.example.test/v1/mcp?token=" + secret + "#" + secret,
				"headers": map[string]any{"X-Region": secret, "Authorization": "Bearer " + secret},
			}},
		}},
	}
	client := detectedClient(domain.ClientCodex, filepath.Join(tempRoot(t), ".codex"))
	plan, err := testPlanner(Planner{ManagedRoot: t.TempDir()}).Plan(context.Background(), envelope, client, domain.ScopeUser, "demo-0123456789ab")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"local":  `npx -y @scope/server --root=${PLUGIN_ROOT} "rm -rf ~" "\u202egnp.exe"; env: API_KEY, REGION`,
		"remote": "https://mcp.example.test/v1/mcp; headers: Authorization, X-Region",
	}
	for _, component := range plan.Components {
		if component.Kind != domain.ComponentMCPServer {
			continue
		}
		if strings.Contains(component.Detail, secret) {
			t.Fatalf("%s detail leaked a secret value: %q", component.Name, component.Detail)
		}
		if component.Detail != want[component.Name] {
			t.Fatalf("%s detail = %q, want %q", component.Name, component.Detail, want[component.Name])
		}
		delete(want, component.Name)
	}
	if len(want) != 0 {
		t.Fatalf("MCP servers without a detail: %v", want)
	}
	encoded, err := json.Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), secret) {
		t.Fatalf("plan JSON leaked a secret value: %s", encoded)
	}
	// Review is the only reader; machine-readable output is a public contract
	// that consumers compare exactly, so the field stays out of it.
	if strings.Contains(string(encoded), `"detail"`) {
		t.Fatalf("plan JSON publishes the display-only detail: %s", encoded)
	}
}

func TestMCPServerDetailIsBoundedAndOmittedWhenUnknown(t *testing.T) {
	t.Parallel()
	long := mcpServerDetail(domain.MCPServer{Type: "stdio", Decoded: map[string]any{
		"command": "server", "args": []any{strings.Repeat("a", 500)}, "env": map[string]any{"TOKEN": "x"},
	}})
	if utf8.RuneCountInString(long) != mcpDetailMaxRunes || !strings.HasSuffix(long, "…") || !strings.HasPrefix(long, "server aaa") {
		t.Fatalf("long detail = %d runes: %q", utf8.RuneCountInString(long), long)
	}
	for name, server := range map[string]domain.MCPServer{
		"unknown transport": {Type: "websocket", Decoded: map[string]any{"url": "wss://example.test"}},
		"no command":        {Type: "stdio", Decoded: map[string]any{"args": []any{"x"}}},
		"relative url":      {Type: "sse", Decoded: map[string]any{"url": "user:secret@host"}},
	} {
		if detail := mcpServerDetail(server); detail != "" {
			t.Fatalf("%s: detail = %q, want empty", name, detail)
		}
	}
}
