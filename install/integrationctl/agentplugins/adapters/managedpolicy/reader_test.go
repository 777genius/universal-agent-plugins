package managedpolicy

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

const policyPath = "/etc/example/settings.json"

func allowlistDocument(format clients.ManagedPolicyFormat) clients.ManagedPolicyDocument {
	return clients.ManagedPolicyDocument{
		Path: policyPath, Format: format, DropIns: "/etc/example/settings.d",
		Rules: []clients.ManagedPolicyRule{
			{Setting: "mcp.allowed", When: clients.PolicyListOmits, Effect: domain.ManagedPolicyBlocks, Component: domain.ComponentMCPServer, Message: "allowlist"},
			{Setting: "locked", When: clients.PolicySettingEnabled, Effect: domain.ManagedPolicyBlocks, Message: "locked"},
		},
	}
}

func writePolicy(t *testing.T, root, documented, body string) string {
	t.Helper()
	path := Reader{Root: root}.locate(documented)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// A policy file agentplugins cannot fully read must never turn into a block:
// a rule applied to part of a policy could claim what the rest lifts.
func TestReaderReportsUnreadablePolicyWithoutBlocking(t *testing.T) {
	cases := map[string]struct {
		format  clients.ManagedPolicyFormat
		prepare func(t *testing.T, root string)
		want    string
	}{
		"malformed JSON": {clients.ManagedPolicyJSON, func(t *testing.T, root string) { writePolicy(t, root, policyPath, `{"mcp":`) }, "not a valid JSON object"},
		"JSON array":     {clients.ManagedPolicyJSON, func(t *testing.T, root string) { writePolicy(t, root, policyPath, `[]`) }, "not a valid JSON object"},
		"JSON null":      {clients.ManagedPolicyJSON, func(t *testing.T, root string) { writePolicy(t, root, policyPath, `null`) }, "not a valid JSON object"},
		"malformed TOML": {clients.ManagedPolicyTOML, func(t *testing.T, root string) { writePolicy(t, root, policyPath, "mcp = [") }, "not a valid TOML object"},
		"too large": {clients.ManagedPolicyJSON, func(t *testing.T, root string) {
			writePolicy(t, root, policyPath, `{"locked":true,"pad":"`+strings.Repeat("x", MaxDocumentBytes)+`"}`)
		}, "larger than"},
		"directory": {clients.ManagedPolicyJSON, func(t *testing.T, root string) {
			if err := os.MkdirAll(Reader{Root: root}.locate(policyPath), 0o700); err != nil {
				t.Fatal(err)
			}
		}, "not a regular file"},
		"unexpected value type": {clients.ManagedPolicyJSON, func(t *testing.T, root string) {
			writePolicy(t, root, policyPath, `{"mcp":{"allowed":"docs"}}`)
		}, "format agentplugins does not recognize"},
		"name patterns": {clients.ManagedPolicyJSON, func(t *testing.T, root string) {
			writePolicy(t, root, policyPath, `{"mcp":{"allowed":["doc*"]}}`)
		}, "name patterns"},
		"malformed drop-in": {clients.ManagedPolicyJSON, func(t *testing.T, root string) {
			writePolicy(t, root, policyPath, `{"locked":true}`)
			writePolicy(t, root, "/etc/example/settings.d/20-broken.json", `{"locked":`)
		}, "20-broken.json is not a valid JSON object"},
		"drop-in directory full of other files": {clients.ManagedPolicyJSON, func(t *testing.T, root string) {
			writePolicy(t, root, policyPath, `{"locked":true}`)
			for index := 0; index <= maxDropInEntries; index++ {
				writePolicy(t, root, fmt.Sprintf("/etc/example/settings.d/%03d.bak", index), "")
			}
		}, fmt.Sprintf("holds more than %d entries", maxDropInEntries)},
		"object where a list is documented": {clients.ManagedPolicyJSON, func(t *testing.T, root string) {
			writePolicy(t, root, policyPath, `{"mcp":{"allowed":{"docs":true}}}`)
		}, "format agentplugins does not recognize"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			tc.prepare(t, root)
			findings := Reader{Root: root}.ReadManagedPolicy([]clients.ManagedPolicyDocument{allowlistDocument(tc.format)})
			if len(findings) != 1 || findings[0].Effect != domain.ManagedPolicyNotEvaluated || !strings.Contains(findings[0].Message, tc.want) || findings[0].Path != policyPath {
				t.Fatalf("findings = %+v, want one not_evaluated finding mentioning %q", findings, tc.want)
			}
			if findings[0].Blocks(domain.ScopeUser, domain.ComponentMCPServer, "docs") {
				t.Fatal("an unevaluated policy must not block")
			}
		})
	}
}

func TestReaderReportsPolicyItCannotOpen(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("file modes do not deny the owner here")
	}
	root := t.TempDir()
	path := writePolicy(t, root, policyPath, `{"locked":true}`)
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o600) })
	findings := Reader{Root: root}.ReadManagedPolicy([]clients.ManagedPolicyDocument{allowlistDocument(clients.ManagedPolicyJSON)})
	if len(findings) != 1 || findings[0].Effect != domain.ManagedPolicyNotEvaluated || !strings.Contains(findings[0].Message, "not readable by this user") {
		t.Fatalf("findings = %+v", findings)
	}
}

func TestReaderEvaluatesMergedDropInsInNameOrder(t *testing.T) {
	root := t.TempDir()
	writePolicy(t, root, policyPath, "{\n  // comments and trailing commas are accepted\n  \"mcp\": {\"allowed\": [\"alpha\"]},\n  \"locked\": true,\n}")
	writePolicy(t, root, "/etc/example/settings.d/10-more.json", `{"mcp":{"allowed":["beta"]}}`)
	writePolicy(t, root, "/etc/example/settings.d/20-unlock.json", `{"locked":false}`)
	writePolicy(t, root, "/etc/example/settings.d/.hidden.json", `not json`)
	writePolicy(t, root, "/etc/example/settings.d/notes.txt", `not json`)
	findings := Reader{Root: root}.ReadManagedPolicy([]clients.ManagedPolicyDocument{allowlistDocument(clients.ManagedPolicyJSON)})
	if len(findings) != 1 {
		t.Fatalf("findings = %+v, want only the allowlist", findings)
	}
	allowlist := findings[0]
	if allowlist.Effect != domain.ManagedPolicyBlocks || !allowlist.Except || !slices.Equal(allowlist.Names, []string{"alpha", "beta"}) {
		t.Fatalf("allowlist = %+v", allowlist)
	}
	if allowlist.Blocks(domain.ScopeUser, domain.ComponentMCPServer, "beta") || !allowlist.Blocks(domain.ScopeProject, domain.ComponentMCPServer, "gamma") || allowlist.Blocks(domain.ScopeUser, domain.ComponentSkill, "gamma") {
		t.Fatal("the merged allowlist must admit alpha and beta, block other servers and leave skills alone")
	}
}

func TestReaderTreatsAbsentPolicyAsNoPolicy(t *testing.T) {
	root := t.TempDir()
	if findings := (Reader{Root: root}).ReadManagedPolicy([]clients.ManagedPolicyDocument{allowlistDocument(clients.ManagedPolicyJSON)}); len(findings) != 0 {
		t.Fatalf("findings = %+v", findings)
	}
	writePolicy(t, root, "/etc/example/settings.d/10-lock.json", `{"locked":true}`)
	findings := Reader{Root: root}.ReadManagedPolicy([]clients.ManagedPolicyDocument{allowlistDocument(clients.ManagedPolicyJSON)})
	if len(findings) != 1 || !findings[0].Blocks(domain.ScopeUser, domain.ComponentSkill, "any") {
		t.Fatalf("a drop-in without the main file still applies: %+v", findings)
	}
}

// An empty allowlist that names entries by more than a name is only reported;
// an empty one disables the whole component kind.
func TestReaderListEmptyBlocksOnlyWhenEmpty(t *testing.T) {
	document := clients.ManagedPolicyDocument{Path: "/etc/example/requirements.toml", Format: clients.ManagedPolicyTOML, Rules: []clients.ManagedPolicyRule{
		{Setting: "mcp_servers", When: clients.PolicyListEmpty, Table: true, Effect: domain.ManagedPolicyBlocks, Component: domain.ComponentMCPServer},
	}}
	for body, want := range map[string]domain.ManagedPolicyEffect{
		"[mcp_servers]\n": domain.ManagedPolicyBlocks,
		"[mcp_servers.docs.identity]\ncommand = \"docs\"\n": domain.ManagedPolicyNotEvaluated,
		// A list where a table is documented is not guessed at.
		"mcp_servers = []\n": domain.ManagedPolicyNotEvaluated,
	} {
		root := t.TempDir()
		writePolicy(t, root, document.Path, body)
		findings := Reader{Root: root}.ReadManagedPolicy([]clients.ManagedPolicyDocument{document})
		if len(findings) != 1 || findings[0].Effect != want {
			t.Fatalf("%q: findings = %+v, want %s", body, findings, want)
		}
	}
}
