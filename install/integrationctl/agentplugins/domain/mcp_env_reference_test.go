package domain

import (
	"slices"
	"testing"
)

func TestHasMCPEnvReference(t *testing.T) {
	for _, tc := range []struct {
		name   string
		config map[string]any
		want   bool
	}{
		{"env value", map[string]any{"env": map[string]any{"API_KEY": "${API_KEY}"}}, true},
		{"typed env value", map[string]any{"env": map[string]string{"API_KEY": "prefix-${API_KEY}"}}, true},
		{"default", map[string]any{"args": []any{"${PORT:-8080}"}}, true},
		{"typed args", map[string]any{"args": []string{"--token", "${_TOKEN2}"}}, true},
		{"command", map[string]any{"command": "${HOME}/bin/server"}, true},
		{"url", map[string]any{"url": "https://example.test/${TENANT}/mcp"}, true},
		{"header", map[string]any{"headers": map[string]any{"Authorization": "Bearer ${TOKEN}"}}, true},
		{"reference after a reserved one", map[string]any{"args": []any{"${PLUGIN_ROOT}/${CONFIG}"}}, true},
		{"reserved names with a default are not resolved", map[string]any{"env": map[string]any{"X": "${PLUGIN_DATA:-/tmp}"}}, true},
		{"reserved placeholders", map[string]any{
			"args": []any{"${PLUGIN_ROOT}/config"}, "env": map[string]any{"CACHE": "${PLUGIN_DATA}/cache"},
		}, false},
		{"not this syntax", map[string]any{"args": []any{
			"${package.root}/literal", "${env:TOKEN}", "$HOME", "%HOME%", "${}", "${1ST}", "${unfinished", "$(echo inert)",
		}}, false},
		{"environment key only", map[string]any{"env": map[string]any{"${KEY}": "value"}}, false},
		{"field outside the expanded set", map[string]any{"cwd": "${PROJECT}", "description": "${NAME}"}, false},
		{"non-string values", map[string]any{"env": map[string]any{"PORT": 8080}, "args": []any{true, nil}}, false},
		{"empty", nil, false},
	} {
		if got := HasMCPEnvReference(tc.config); got != tc.want {
			t.Errorf("%s: HasMCPEnvReference = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// The per-client declaration is a reviewed data table: a change to it changes
// which packages a client refuses, so it is pinned here. See the definition rows
// for the evidence behind each client.
func TestMCPEnvReferenceExpansionIsDeclaredPerClient(t *testing.T) {
	expanding := []ClientID{ClientCopilot, ClientVSCode, ClientKiro, ClientClaude, ClientGemini, ClientHermes}
	for _, definition := range ClientDefinitions() {
		if want := slices.Contains(expanding, definition.ID); definition.Traits.ExpandsMCPEnvReferences != want {
			t.Errorf("%s ExpandsMCPEnvReferences = %v, want %v", definition.ID, definition.Traits.ExpandsMCPEnvReferences, want)
		}
	}
}

// Siblings install one shared package, so one of them cannot withhold a server
// the other writes into it.
func TestBackendSiblingsAgreeOnMCPEnvReferences(t *testing.T) {
	for _, definition := range ClientDefinitions() {
		for _, id := range BackendSiblings(definition.ID) {
			sibling, _ := ClientDefinitionFor(id)
			if sibling.Traits.ExpandsMCPEnvReferences != definition.Traits.ExpandsMCPEnvReferences {
				t.Errorf("%s and its backend sibling %s disagree on ExpandsMCPEnvReferences", definition.ID, id)
			}
		}
	}
}
