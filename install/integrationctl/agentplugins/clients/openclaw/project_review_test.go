package openclaw

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

func TestProjectionDistinguishesAuthoredReferencesFromLiteralPaths(t *testing.T) {
	for _, argument := range []string{"${PLUGIN_ROOT}/run.js", "${authored_lowercase}"} {
		t.Run(argument, func(t *testing.T) {
			root, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			active := filepath.Join(root, "${literal}")
			if err := os.Mkdir(active, 0700); err != nil {
				t.Fatal(err)
			}
			envelope := domain.PackageEnvelope{MCP: domain.MCPComponent{Servers: map[string]domain.MCPServer{
				"docs": {Name: "docs", Type: "stdio", Decoded: map[string]any{
					"type": "stdio", "command": "node", "args": []any{argument}}},
			}}}
			plan := domain.DeliveryPlan{ClientID: domain.ClientOpenClaw, Scope: domain.ScopeUser,
				ActivePath: active, NativeRegistryRoot: filepath.Join(root, "profile"),
				Components: []domain.ComponentDecision{{Kind: domain.ComponentMCPServer, Name: "docs", Support: domain.SupportNative}}}
			adapter := New()
			objects, err := adapter.Project(t.Context(), clients.ProjectionInput{
				StagingPath: active, Envelope: envelope, Plan: plan, PluginDataPath: filepath.Join(root, "data")})
			if argument == "${authored_lowercase}" {
				if err == nil || !strings.Contains(err.Error(), "uppercase environment") {
					t.Fatalf("authored lowercase reference accepted: %v", err)
				}
				if _, err := os.Lstat(filepath.Join(active, "mcp.json")); !os.IsNotExist(err) {
					t.Fatalf("refused projection wrote staged MCP: %v", err)
				}
				return
			}
			if err != nil || len(objects) != 1 {
				t.Fatalf("literal package path refused: objects=%+v err=%v", objects, err)
			}
			if _, err := adapter.ProjectActiveNative(t.Context(), active, envelope, plan, ""); err != nil {
				t.Fatalf("literal active package path refused: %v", err)
			}
		})
	}
}
