package all_test

import (
	"slices"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/amp"
)

func TestAmpManagedPolicyLocationsFollowTheHostOS(t *testing.T) {
	for goos, want := range map[string]string{
		"darwin":  "/Library/Application Support/ampcode/managed-settings.json",
		"linux":   "/etc/ampcode/managed-settings.json",
		"windows": `D:\Data\ampcode\managed-settings.json`,
	} {
		documents := (&amp.Adapter{}).ManagedPolicyDocuments(policyHost(goos, map[string]string{"ProgramData": `D:\Data`}))
		got := make([]string, 0, len(documents))
		for _, document := range documents {
			got = append(got, document.Path)
		}
		if !slices.Equal(got, []string{want}) {
			t.Fatalf("%s paths = %q, want %q", goos, got, want)
		}
	}
}

// Amp keys every setting by its whole dotted name, so a nested "amp" object
// is not a setting Amp reads and must restrict nothing.
func TestAmpManagedPolicyRules(t *testing.T) {
	settings := "/etc/ampcode/managed-settings.json"
	one := func(body string) map[string]string { return map[string]string{settings: body} }
	runPolicyCases(t, &amp.Adapter{}, []policyCase{
		{name: "same-name server", files: one(`{"amp.mcpServers":{"docs":{"url":"https://example.test/mcp"}}}`), kind: mcpServer, want: blocks},
		{name: "same-name server in JSONC", files: one("{\n  // admin\n  \"amp.mcpServers\": {\"docs\": {\"command\": \"x\"},},\n}"), kind: mcpServer, want: blocks},
		{name: "another server", files: one(`{"amp.mcpServers":{"search":{"url":"https://example.test/mcp"}}}`), kind: mcpServer},
		{name: "nested object is not an Amp setting", files: one(`{"amp":{"mcpServers":{"docs":{"command":"x"}}}}`), kind: mcpServer},
		{name: "permission rules are reported", files: one(`{"amp.mcpPermissions":[{"matches":{"command":"*"},"action":"reject"}]}`), kind: mcpServer, want: notEvaluated},
		{name: "no permission rules", files: one(`{"amp.mcpPermissions":[]}`), kind: mcpServer},
		{name: "skills are not restricted", files: one(`{"amp.mcpPermissions":[{"matches":{"command":"*"},"action":"reject"}]}`), kind: skill},
		{name: "no policy", kind: mcpServer},
	})
}
