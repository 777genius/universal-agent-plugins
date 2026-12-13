package claude

import (
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

func TestClaudeNameConflictIsOnlyAnExplanationForExactDisabledEntry(t *testing.T) {
	cases := []struct {
		name, body string
		want       bool
	}{
		{"conflict", `[{"id":"playwright@skills-dir","scope":"user","enabled":false,"installPath":"","errors":["Not loaded — the name \"playwright\" is already taken by an installed plugin (playwright@other), which takes precedence. Give the plugin a different name."]}]`, true},
		{"different name", `[{"id":"other@skills-dir","scope":"user","enabled":false,"installPath":"","errors":["Not loaded — the name \"playwright\" is already taken by an installed plugin (x), which takes precedence."]}]`, false},
		{"unrelated error", `[{"id":"playwright@skills-dir","scope":"user","enabled":false,"installPath":"","errors":["other error"]}]`, false},
		{"wrong scope", `[{"id":"playwright@skills-dir","scope":"project","enabled":false,"installPath":"","errors":["Not loaded — the name \"playwright\" is already taken by an installed plugin (x), which takes precedence."]}]`, false},
		{"malformed fields", `[{"id":"playwright@skills-dir","scope":[],"enabled":[],"installPath":[],"errors":[]}]`, false},
		{"duplicate", `[{"id":"playwright@skills-dir","scope":"user","enabled":false,"installPath":"","errors":["Not loaded — the name \"playwright\" is already taken by an installed plugin (x), which takes precedence."]},{"id":"playwright@skills-dir"}]`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := claudeNameConflict([]byte(tc.body), "playwright", domain.ScopeUser); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
