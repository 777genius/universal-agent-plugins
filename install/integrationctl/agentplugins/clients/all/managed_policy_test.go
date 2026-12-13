package all_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/managedpolicy"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/claude"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/codex"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/copilot"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/gemini"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/grok"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/kiro"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/opencode"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/qwen"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// The documented locations must come from the host's OS, not from the OS
// the installer was built for, and environment overrides must be absolute.
func TestManagedPolicyLocationsFollowTheHostOS(t *testing.T) {
	type source = clients.ManagedPolicySource
	cases := []struct {
		name   string
		source source
		goos   string
		env    map[string]string
		want   []string
	}{
		{"claude darwin", &claude.Adapter{}, "darwin", nil, []string{"/Library/Application Support/ClaudeCode/managed-mcp.json", "/Library/Application Support/ClaudeCode/managed-settings.json", "/Library/Managed Preferences/com.anthropic.claudecode.plist", "/Library/Managed Preferences/me/com.anthropic.claudecode.plist"}},
		{"claude linux", &claude.Adapter{}, "linux", nil, []string{"/etc/claude-code/managed-mcp.json", "/etc/claude-code/managed-settings.json"}},
		{"claude windows", &claude.Adapter{}, "windows", nil, []string{`C:\Program Files\ClaudeCode\managed-mcp.json`, `C:\Program Files\ClaudeCode\managed-settings.json`, `HKLM\SOFTWARE\Policies\ClaudeCode`}},
		{"codex linux", &codex.Adapter{}, "linux", nil, []string{"/etc/codex/requirements.toml", "/etc/codex/managed_config.toml"}},
		{"codex windows", &codex.Adapter{}, "windows", map[string]string{"ProgramData": `D:\Data`}, []string{`D:\Data\OpenAI\Codex\requirements.toml`, `HKLM\SOFTWARE\Policies\OpenAI\Codex`}},
		{"codex windows relative ProgramData", &codex.Adapter{}, "windows", map[string]string{"ProgramData": `Data`}, []string{`C:\ProgramData\OpenAI\Codex\requirements.toml`, `HKLM\SOFTWARE\Policies\OpenAI\Codex`}},
		{"gemini linux", &gemini.Adapter{}, "linux", nil, []string{"/etc/gemini-cli/settings.json"}},
		{"gemini override", &gemini.Adapter{}, "linux", map[string]string{"GEMINI_CLI_SYSTEM_SETTINGS_PATH": "/opt/policy/gemini.json"}, []string{"/opt/policy/gemini.json"}},
		{"gemini relative override", &gemini.Adapter{}, "darwin", map[string]string{"GEMINI_CLI_SYSTEM_SETTINGS_PATH": "policy.json"}, []string{"GEMINI_CLI_SYSTEM_SETTINGS_PATH"}},
		{"gemini windows", &gemini.Adapter{}, "windows", nil, []string{`C:\ProgramData\gemini-cli\settings.json`}},
		{"qwen windows override", &qwen.Adapter{}, "windows", map[string]string{"QWEN_CODE_SYSTEM_SETTINGS_PATH": `E:\qwen.json`}, []string{`E:\qwen.json`}},
		{"qwen windows network override", &qwen.Adapter{}, "windows", map[string]string{"QWEN_CODE_SYSTEM_SETTINGS_PATH": `\\server\share\qwen.json`}, []string{"QWEN_CODE_SYSTEM_SETTINGS_PATH"}},
		{"copilot windows", &copilot.Adapter{}, "windows", nil, []string{`C:\Program Files\GitHubCopilot\managed-settings.json`, `HKLM\SOFTWARE\Policies\GitHubCopilot`}},
		{"opencode windows", &opencode.Adapter{}, "windows", map[string]string{"ProgramData": `C:\PD`}, []string{`C:\PD\opencode\opencode.json`}},
		{"kiro linux", &kiro.Adapter{}, "linux", nil, []string{"/etc/kiro/managed-settings.json"}},
		{"grok linux", &grok.Adapter{}, "linux", nil, []string{"/etc/grok/requirements.toml", "/etc/claude-code/managed-settings.json"}},
		{"grok windows", &grok.Adapter{}, "windows", nil, []string{`C:\Program Files\ClaudeCode\managed-settings.json`}},
		{"unknown OS", &claude.Adapter{}, "plan9", nil, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var got []string
			for _, document := range tc.source.ManagedPolicyDocuments(policyHost(tc.goos, tc.env)) {
				got = append(got, document.Path)
				if (document.Path == "GEMINI_CLI_SYSTEM_SETTINGS_PATH" || document.Path == "QWEN_CODE_SYSTEM_SETTINGS_PATH") != (document.Unresolved != "") {
					t.Fatalf("document %q: unresolved = %q", document.Path, document.Unresolved)
				}
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("paths = %q, want %q", got, tc.want)
			}
		})
	}
}

// policyCase is one administrator policy fixture and what it must do to one
// component. Wrong blocks live in these rule sets, so every client keeps one
// table of them: want is "blocks", "not_evaluated" or "" (no effect).
type policyCase struct {
	name  string
	goos  string
	env   map[string]string
	files map[string]string
	// registry lists the registry keys that exist.
	registry []string
	// mode, when set, is applied to every fixture file; foreign makes the
	// fixtures look owned by another user.
	mode    os.FileMode
	foreign bool
	scope   domain.InstallScope
	kind    domain.ComponentKind
	want    string
}

func policyHost(goos string, env map[string]string) clients.Host {
	home := "/home/me"
	switch goos {
	case "windows":
		home = `C:\Users\me`
	case "darwin":
		home = "/Users/me"
	}
	return clients.NewHost(clients.HostProbes{GOOS: goos, HomeDir: home, Environment: env})
}

func runPolicyCases(t *testing.T, source clients.ManagedPolicySource, cases []policyCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for documented, body := range tc.files {
				path := filepath.Join(root, strings.TrimPrefix(documented, filepath.VolumeName(documented)))
				if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
					t.Fatal(err)
				}
				if tc.mode != 0 {
					if err := os.Chmod(path, tc.mode); err != nil {
						t.Fatal(err)
					}
				}
			}
			reader := managedpolicy.Reader{Root: root, AdminUID: uint32(os.Getuid()), RegistryKey: func(key string) (bool, error) {
				return slices.Contains(tc.registry, key), nil
			}}
			if tc.foreign {
				reader.AdminUID++
			}
			goos := tc.goos
			if goos == "" {
				goos = "linux"
			}
			findings := reader.ReadManagedPolicy(source.ManagedPolicyDocuments(policyHost(goos, tc.env)))
			scope := tc.scope
			if scope == "" {
				scope = domain.ScopeUser
			}
			if got := policyVerdict(findings, scope, tc.kind, "docs"); got != tc.want {
				t.Fatalf("verdict for %s %q in %s scope = %q, want %q; findings = %+v", tc.kind, "docs", scope, got, tc.want, findings)
			}
		})
	}
}

// policyVerdict is what the planner makes of the findings for one component.
func policyVerdict(findings []domain.ManagedPolicyFinding, scope domain.InstallScope, kind domain.ComponentKind, name string) string {
	verdict := ""
	for _, finding := range findings {
		if finding.Blocks(scope, kind, name) {
			return string(domain.ManagedPolicyBlocks)
		}
		if finding.Effect == domain.ManagedPolicyNotEvaluated && finding.Selects(scope, kind, name) {
			verdict = string(domain.ManagedPolicyNotEvaluated)
		}
	}
	return verdict
}

const (
	blocks       = "blocks"
	notEvaluated = "not_evaluated"
	mcpServer    = domain.ComponentMCPServer
	skill        = domain.ComponentSkill
)

func TestClaudeManagedPolicyRules(t *testing.T) {
	settings, servers := "/etc/claude-code/managed-settings.json", "/etc/claude-code/managed-mcp.json"
	one := func(body string) map[string]string { return map[string]string{settings: body} }
	runPolicyCases(t, &claude.Adapter{}, []policyCase{
		{name: "managed-mcp.json withholds MCP servers", files: map[string]string{servers: `{"mcpServers":{}}`}, kind: mcpServer, want: blocks},
		{name: "managed-mcp.json leaves skills", files: map[string]string{servers: `{"mcpServers":{}}`}, kind: skill},
		{name: "managed-mcp.json withholds project servers", files: map[string]string{servers: `{}`}, scope: domain.ScopeProject, kind: mcpServer, want: blocks},
		{name: "customization lock is reported, not applied", files: one(`{"strictPluginOnlyCustomization":true}`), kind: skill, want: notEvaluated},
		{name: "customization lock on a known surface", files: one(`{"strictPluginOnlyCustomization":["mcp"]}`), kind: skill, want: notEvaluated},
		{name: "customization lock on unknown surfaces only", files: one(`{"strictPluginOnlyCustomization":["commands"]}`), kind: skill, want: notEvaluated},
		{name: "customization lock off", files: one(`{"strictPluginOnlyCustomization":false}`), kind: skill},
		{name: "customization lock with no surfaces", files: one(`{"strictPluginOnlyCustomization":[]}`), kind: skill},
		{name: "marketplace allowlist with skills-dir", files: one(`{"strictKnownMarketplaces":[{"source":"skills-dir"}]}`), kind: skill},
		{name: "marketplace allowlist with skills-dir, project install", files: one(`{"strictKnownMarketplaces":[{"source":"skills-dir"}]}`), scope: domain.ScopeProject, kind: skill, want: notEvaluated},
		{name: "empty marketplace allowlist", files: one(`{"strictKnownMarketplaces":[]}`), kind: skill, want: notEvaluated},
		{name: "allowedMarketplaces alias", files: one(`{"allowedMarketplaces":[{"source":"github","repo":"acme/tools"}]}`), kind: skill, want: notEvaluated},
		{name: "canonical spelling wins over the alias", files: one(`{"strictKnownMarketplaces":[{"source":"skills-dir"}],"allowedMarketplaces":[]}`), kind: skill},
		{name: "marketplace allowlist as an object", files: one(`{"strictKnownMarketplaces":{"source":"skills-dir"}}`), kind: skill, want: notEvaluated},
		{name: "blocked skills-dir source", files: one(`{"blockedMarketplaces":[{"source":"skills-dir"}]}`), kind: skill, want: notEvaluated},
		{name: "blocked other source", files: one(`{"blockedMarketplaces":[{"source":"github","repo":"acme/tools"}]}`), kind: skill},
		{name: "MCP allowlist is reported", files: one(`{"allowedMcpServers":[{"serverName":"docs"}]}`), kind: mcpServer, want: notEvaluated},
		{name: "drop-in lock", files: map[string]string{"/etc/claude-code/managed-settings.d/10-lock.json": `{"strictPluginOnlyCustomization":true}`}, kind: skill, want: notEvaluated},
		{name: "MDM profile is reported", goos: "darwin", files: map[string]string{"/Library/Managed Preferences/com.anthropic.claudecode.plist": "bplist00"}, kind: skill, want: notEvaluated},
		{name: "HKLM policy is reported", goos: "windows", registry: []string{`HKLM\SOFTWARE\Policies\ClaudeCode`}, kind: mcpServer, want: notEvaluated},
		{name: "no policy", kind: mcpServer},
	})
}

func TestGeminiManagedPolicyRules(t *testing.T) {
	settings := "/etc/gemini-cli/settings.json"
	one := func(body string) map[string]string { return map[string]string{settings: body} }
	runPolicyCases(t, &gemini.Adapter{}, []policyCase{
		{name: "empty allowlist restricts nothing", files: one(`{"mcp":{"allowed":[]}}`), kind: mcpServer},
		{name: "allowlist naming the server", files: one(`{"mcp":{"allowed":["docs"]}}`), kind: mcpServer},
		{name: "allowlist omitting the server is reported", files: one(`{"mcp":{"allowed":["search"]}}`), kind: mcpServer, want: notEvaluated},
		{name: "excluded server", files: one(`{"mcp":{"excluded":["docs"]}}`), kind: mcpServer, want: blocks},
		{name: "excluded with another case", files: one(`{"mcp":{"excluded":["Docs"]}}`), kind: mcpServer},
		{name: "same-name server", files: one(`{"mcpServers":{"docs":{"command":"docs-server"}}}`), kind: mcpServer, want: blocks},
		{name: "mcpServers as a list", files: one(`{"mcpServers":["docs"]}`), kind: mcpServer, want: notEvaluated},
		{name: "disabled skill in another case", files: one(`{"skills":{"disabled":["DOCS"]}}`), kind: skill, want: blocks},
		{name: "skills turned off", files: one(`{"skills":{"enabled":false}}`), kind: skill, want: blocks},
		{name: "admin in the file is ignored by Gemini CLI", files: one(`{"admin":{"skills":{"enabled":false},"mcp":{"enabled":false}}}`), kind: skill},
		{name: "relative override is reported", env: map[string]string{"GEMINI_CLI_SYSTEM_SETTINGS_PATH": "policy.json"}, files: one(`{"mcp":{"excluded":["docs"]}}`), kind: mcpServer, want: notEvaluated},
		{name: "absolute override is read", env: map[string]string{"GEMINI_CLI_SYSTEM_SETTINGS_PATH": "/opt/gemini.json"}, files: map[string]string{"/opt/gemini.json": `{"mcp":{"excluded":["docs"]}}`}, kind: mcpServer, want: blocks},
	})
}

func TestQwenManagedPolicyRules(t *testing.T) {
	settings := "/etc/qwen-code/settings.json"
	one := func(body string) map[string]string { return map[string]string{settings: body} }
	runPolicyCases(t, &qwen.Adapter{}, []policyCase{
		{name: "empty allowlist is reported", files: one(`{"mcp":{"allowed":[]}}`), kind: mcpServer, want: notEvaluated},
		{name: "allowlist naming the server", files: one(`{"mcp":{"allowed":["docs"]}}`), kind: mcpServer},
		{name: "allowlist omitting the server is reported", files: one(`{"mcp":{"allowed":["search"]}}`), kind: mcpServer, want: notEvaluated},
		{name: "excluded server", files: one(`{"mcp":{"excluded":["docs"]}}`), kind: mcpServer, want: blocks},
		{name: "excluded pattern is reported", files: one(`{"mcp":{"excluded":["doc*"]}}`), kind: mcpServer, want: notEvaluated},
		{name: "same-name server", files: one(`{"mcpServers":{"docs":{"command":"docs-server"}}}`), kind: mcpServer, want: blocks},
		{name: "disabled skill in another case", files: one(`{"skills":{"disabled":["Docs"]}}`), kind: skill, want: blocks},
		{name: "default-disabled skill is reported", files: one(`{"skills":{"defaultDisabled":["docs"]}}`), kind: skill, want: notEvaluated},
		{name: "user level disabled", files: one(`{"skills":{"disabledLevels":["user"]}}`), kind: skill, want: blocks},
		{name: "user level disabled, project install", files: one(`{"skills":{"disabledLevels":["user"]}}`), scope: domain.ScopeProject, kind: skill},
		{name: "network override is reported", goos: "windows", env: map[string]string{"QWEN_CODE_SYSTEM_SETTINGS_PATH": `\\server\share\qwen.json`}, kind: skill, want: notEvaluated},
	})
}

func TestCodexManagedPolicyRules(t *testing.T) {
	requirements := "/etc/codex/requirements.toml"
	one := func(body string) map[string]string { return map[string]string{requirements: body} }
	runPolicyCases(t, &codex.Adapter{}, []policyCase{
		{name: "empty mcp_servers is reported, a higher layer can add servers", files: one("[mcp_servers]\n"), kind: mcpServer, want: notEvaluated},
		{name: "mcp_servers allowlist is reported", files: one("[mcp_servers.docs.identity]\ncommand = \"docs\"\n"), kind: mcpServer, want: notEvaluated},
		{name: "plugins off is reported, a higher layer can turn them on", files: one("[features]\nplugins = false\n"), kind: skill, want: notEvaluated},
		{name: "plugins off through the alias", files: one("[feature_requirements]\nplugins = false\n"), kind: skill, want: notEvaluated},
		{name: "plugins off does not concern project installs", files: one("[features]\nplugins = false\n"), scope: domain.ScopeProject, kind: skill},
		{name: "plugins on", files: one("[features]\nplugins = true\n"), kind: skill},
		{name: "HKLM policy is reported", goos: "windows", registry: []string{`HKLM\SOFTWARE\Policies\OpenAI\Codex`}, kind: skill, want: notEvaluated},
		{name: "no policy", kind: mcpServer},
	})
}

func TestCopilotManagedPolicyRules(t *testing.T) {
	settings := "/etc/github-copilot/managed-settings.json"
	one := func(body string) map[string]string { return map[string]string{settings: body} }
	runPolicyCases(t, &copilot.Adapter{}, []policyCase{
		{name: "empty MCP allowlist blocks, sources intersect", files: one(`{"allowedMcpServers":[]}`), kind: mcpServer, want: blocks},
		{name: "empty MCP allowlist in a project", files: one(`{"allowedMcpServers":[]}`), scope: domain.ScopeProject, kind: mcpServer, want: blocks},
		{name: "MCP allowlist entries are reported", files: one(`{"allowedMcpServers":[{"serverName":"docs"}]}`), kind: mcpServer, want: notEvaluated},
		{name: "MCP allowlist as an object", files: one(`{"allowedMcpServers":{}}`), kind: mcpServer, want: notEvaluated},
		{name: "empty marketplace allowlist is reported, MDM and server settings win", files: one(`{"strictKnownMarketplaces":[]}`), kind: skill, want: notEvaluated},
		{name: "group-writable file is rejected by the CLI", files: one(`{"allowedMcpServers":[]}`), mode: 0o664, kind: mcpServer, want: notEvaluated},
		{name: "file owned by another user is rejected by the CLI", files: one(`{"allowedMcpServers":[]}`), foreign: true, kind: mcpServer, want: notEvaluated},
		{name: "MDM profile is reported", goos: "darwin", files: map[string]string{"/Library/Managed Preferences/me/com.github.copilot.plist": "bplist00"}, kind: skill, want: notEvaluated},
	})
}
