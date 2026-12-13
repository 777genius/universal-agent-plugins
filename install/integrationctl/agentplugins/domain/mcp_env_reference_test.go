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
// which packages a client refuses, so every client is pinned here. A new
// client fails this test until it is put in one of the two lists; the zero
// value must never be reached by omission. Evidence for the refusing clients
// is on their definition rows (Goose passes ${NAME} through unexpanded, which
// the real Goose 1.61.1 end-to-end run showed; Continue fills only
// ${{ ... }} templates; Zed 1.31 hands env values, args and headers to the
// server as written, per its source). The others expand ${NAME} themselves (Claude
// Code docs, Copilot CLI changelog 1.0.108, Gemini CLI settings.json, Kiro
// docs, the pinned Hermes source note in clients/hermes/native.go, the Qwen Code
// settings reference: string values in settings.json resolve environment
// variables when settings are loaded, Amp CLI 0.0.1796371240, observed
// expanding ${NAME} in command, args, env, url and headers while leaving an
// unset name and ${NAME:-default} literal; OpenClaw 2026.12.2, whose config
// loader fills ${NAME} and ${NAME:-default} for uppercase names in every
// string, observed through openclaw mcp list), except
// Visual Studio Code, which is frozen and keeps its delivery as it was.
func TestMCPEnvReferencePolicyIsDeclaredForEveryClient(t *testing.T) {
	refusing := []ClientID{ClientCodex, ClientChatGPT, ClientCursor, ClientOpenCode, ClientCline, ClientWindsurf, ClientGrok, ClientKimi, ClientQoder, ClientAntigravity, ClientPi, ClientGoose, ClientContinue, ClientZed}
	writingVerbatim := []ClientID{ClientClaude, ClientCopilot, ClientGemini, ClientKiro, ClientHermes, ClientQwen, ClientAmp, ClientOpenClaw, ClientVSCode}
	for _, definition := range ClientDefinitions() {
		refuses, verbatim := slices.Contains(refusing, definition.ID), slices.Contains(writingVerbatim, definition.ID)
		if refuses == verbatim {
			t.Errorf("%s must be in exactly one MCP env reference list", definition.ID)
		}
		if definition.Traits.RefusesMCPEnvReferences != refuses {
			t.Errorf("%s RefusesMCPEnvReferences = %v, want %v", definition.ID, definition.Traits.RefusesMCPEnvReferences, refuses)
		}
	}
}

// Siblings install one shared package, so one of them cannot withhold a server
// the other writes into it.
func TestBackendSiblingsAgreeOnMCPEnvReferences(t *testing.T) {
	for _, definition := range ClientDefinitions() {
		for _, id := range BackendSiblings(definition.ID) {
			sibling, _ := ClientDefinitionFor(id)
			if sibling.Traits.RefusesMCPEnvReferences != definition.Traits.RefusesMCPEnvReferences {
				t.Errorf("%s and its backend sibling %s disagree on RefusesMCPEnvReferences", definition.ID, id)
			}
		}
	}
}

func TestHasMCPEnvDefaultReference(t *testing.T) {
	for _, field := range mcpEnvReferenceFields {
		for _, tc := range []struct {
			value any
			want  bool
		}{
			{"${PORT}", false},
			{"${PORT:-8080}", true},
			{[]string{"${PORT}", "${PORT:-8080}"}, true},
			{[]any{"${PORT}", map[string]any{"value": "${PORT:-8080}"}}, true},
			{map[string]string{"value": "${PORT:-8080}"}, true},
			{"${PLUGIN_ROOT}/${PORT:-8080}", true},
			{"${PLUGIN_DATA:-cache}", true},
			{"${PLUGIN_ROOT}/${PLUGIN_DATA}", false},
			{"${env:PORT}", false},
		} {
			if got := HasMCPEnvDefaultReference(map[string]any{field: tc.value}); got != tc.want {
				t.Errorf("%s: value=%v got=%v want=%v", field, tc.value, got, tc.want)
			}
		}
	}
	if HasMCPEnvDefaultReference(map[string]any{"cwd": "${PORT:-8080}"}) {
		t.Fatal("cwd is outside the client-expanded fields")
	}
}

func TestOnlyAmpRefusesMCPEnvDefaultsSeparately(t *testing.T) {
	for _, definition := range ClientDefinitions() {
		if got, want := definition.Traits.RefusesMCPEnvDefaultReferences, definition.ID == ClientAmp; got != want {
			t.Errorf("%s default-reference refusal=%v want=%v", definition.ID, got, want)
		}
	}
}
