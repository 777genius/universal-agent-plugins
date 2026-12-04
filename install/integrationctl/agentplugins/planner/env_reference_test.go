package planner

import (
	"context"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

func envReferenceEnvelope() domain.PackageEnvelope {
	envelope := testEnvelope()
	envelope.Manifest.Extensions = nil
	envelope.MCP.Servers = map[string]domain.MCPServer{
		"keyed": {Name: "keyed", Type: "stdio", Decoded: map[string]any{
			"command": "server", "env": map[string]any{"API_KEY": "${API_KEY}"},
		}},
		"reserved": {Name: "reserved", Type: "stdio", Decoded: map[string]any{
			"command": "server", "args": []any{"${PLUGIN_ROOT}/config", "${package.root}"},
			"env": map[string]any{"CACHE": "${PLUGIN_DATA}/cache", "SHELL_LIKE": "$HOME"},
		}},
		"remote": {Name: "remote", Type: "streamable-http", Decoded: map[string]any{
			"url": "https://example.test/mcp", "headers": map[string]any{"Authorization": "Bearer ${TOKEN}"},
		}},
	}
	return envelope
}

// An MCP server with a ${NAME} reference is skipped, with its own reason, for a
// client that would pass the reference to the server as literal text. A client
// that expands it, and every server with only installer-resolved placeholders,
// keep the previous delivery.
func TestEnvReferenceIsRefusedOnlyWhereTheClientKeepsItLiteral(t *testing.T) {
	envelope := envReferenceEnvelope()
	for _, tc := range []struct {
		client  domain.ClientID
		expands bool
	}{
		{domain.ClientClaude, true}, {domain.ClientGemini, true},
		{domain.ClientCodex, false}, {domain.ClientCursor, false},
	} {
		t.Run(string(tc.client), func(t *testing.T) {
			root := tempRoot(t)
			client := detectedClient(tc.client, filepath.Join(root, "config"))
			client.ExecutablePath = filepath.Join(root, "bin", string(tc.client))
			plan, err := testPlanner(Planner{ManagedRoot: filepath.Join(root, "managed")}).Plan(context.Background(), envelope, client, domain.ScopeUser, "demo-0123456789ab")
			if err != nil {
				t.Fatal(err)
			}
			if plan.Status == domain.PlanUnsupported {
				t.Fatalf("the skill and the reserved server must still install: %+v", plan)
			}
			want := []string{"reserved"}
			if tc.expands {
				want = []string{"keyed", "remote", "reserved"}
			}
			if got := domain.SelectedMCPNames(plan); !reflect.DeepEqual(got, want) {
				t.Fatalf("selected %v, want %v", got, want)
			}
			for _, component := range plan.Components {
				if component.Kind != domain.ComponentMCPServer {
					continue
				}
				refused := component.Name != "reserved" && !tc.expands
				if refused != (component.Support == domain.SupportUnsupported) || refused != (component.Reason == envInterpolationNotSupported) {
					t.Fatalf("decision %+v", component)
				}
			}
			reports, err := testCompatibility(envelope, []domain.ClientID{tc.client})
			if err != nil {
				t.Fatal(err)
			}
			limited := 0
			for _, component := range reports[0].Components {
				if compatContains(component.Limitations, envInterpolationNotSupported) {
					limited++
					if component.Support != domain.SupportUnsupported {
						t.Fatalf("limited component still supported: %+v", component)
					}
				}
			}
			if wantLimited := map[bool]int{true: 0, false: 2}[tc.expands]; limited != wantLimited {
				t.Fatalf("%d compatibility rows carry the reason, want %d", limited, wantLimited)
			}
		})
	}
}

func TestEnvReferenceAloneLeavesNothingToInstall(t *testing.T) {
	envelope := envReferenceEnvelope()
	envelope.Skills = nil
	delete(envelope.MCP.Servers, "reserved")
	root := tempRoot(t)
	plan, err := testPlanner(Planner{ManagedRoot: filepath.Join(root, "managed")}).Plan(context.Background(), envelope, detectedClient(domain.ClientCodex, filepath.Join(root, "config")), domain.ScopeUser, "demo-0123456789ab")
	if err != nil {
		t.Fatal(err)
	}
	if plan.Status != domain.PlanUnsupported || !compatContains(plan.Warnings, "no_supported_components") {
		t.Fatalf("status=%s warnings=%v", plan.Status, plan.Warnings)
	}
}

// ChatGPT writes a bound server's entry into its package as well, and it is not
// known to expand the reference there, so the binding does not bypass the check.
func TestEnvReferenceIsCheckedForAnAppBoundServer(t *testing.T) {
	envelope := domain.PackageEnvelope{
		MCP: domain.MCPComponent{Servers: map[string]domain.MCPServer{"server": {Type: "streamable-http", Decoded: map[string]any{
			"url": "https://example.test/mcp", "headers": map[string]any{"Authorization": "Bearer ${TOKEN}"},
		}}}},
		App: domain.AppComponent{Enabled: true, Bindings: map[string]domain.AppBinding{"server": {ID: "registered-reference"}}},
	}
	reports, err := testCompatibility(envelope, []domain.ClientID{domain.ClientChatGPT})
	if err != nil {
		t.Fatal(err)
	}
	for _, component := range reports[0].Components {
		if component.Kind == domain.ComponentMCPServer && (component.Support != domain.SupportUnsupported || !compatContains(component.Limitations, envInterpolationNotSupported)) {
			t.Fatalf("bound server with a literal reference delivered: %+v", component)
		}
	}
}
