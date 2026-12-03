package clients_test

import (
	"slices"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/claude"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/codex"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/copilot"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/gemini"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/grok"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/kiro"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/opencode"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/qwen"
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
		{"claude darwin", &claude.Adapter{}, "darwin", nil, []string{"/Library/Application Support/ClaudeCode/managed-mcp.json", "/Library/Application Support/ClaudeCode/managed-settings.json"}},
		{"claude linux", &claude.Adapter{}, "linux", nil, []string{"/etc/claude-code/managed-mcp.json", "/etc/claude-code/managed-settings.json"}},
		{"claude windows", &claude.Adapter{}, "windows", nil, []string{`C:\Program Files\ClaudeCode\managed-mcp.json`, `C:\Program Files\ClaudeCode\managed-settings.json`}},
		{"codex darwin", &codex.Adapter{}, "darwin", nil, []string{"/etc/codex/requirements.toml", "/etc/codex/managed_config.toml"}},
		{"codex windows", &codex.Adapter{}, "windows", map[string]string{"ProgramData": `D:\Data`}, []string{`D:\Data\OpenAI\Codex\requirements.toml`, `C:\Users\me\.codex\managed_config.toml`}},
		{"codex windows relative ProgramData", &codex.Adapter{}, "windows", map[string]string{"ProgramData": `Data`}, []string{`C:\ProgramData\OpenAI\Codex\requirements.toml`, `C:\Users\me\.codex\managed_config.toml`}},
		{"gemini linux", &gemini.Adapter{}, "linux", nil, []string{"/etc/gemini-cli/settings.json"}},
		{"gemini override", &gemini.Adapter{}, "linux", map[string]string{"GEMINI_CLI_SYSTEM_SETTINGS_PATH": "/opt/policy/gemini.json"}, []string{"/opt/policy/gemini.json"}},
		{"gemini relative override", &gemini.Adapter{}, "darwin", map[string]string{"GEMINI_CLI_SYSTEM_SETTINGS_PATH": "policy.json"}, []string{"/Library/Application Support/GeminiCli/settings.json"}},
		{"gemini windows", &gemini.Adapter{}, "windows", nil, []string{`C:\ProgramData\gemini-cli\settings.json`}},
		{"qwen windows override", &qwen.Adapter{}, "windows", map[string]string{"QWEN_CODE_SYSTEM_SETTINGS_PATH": `E:\qwen.json`}, []string{`E:\qwen.json`}},
		{"copilot windows", &copilot.Adapter{}, "windows", nil, []string{`C:\Program Files\GitHubCopilot\managed-settings.json`}},
		{"opencode windows", &opencode.Adapter{}, "windows", map[string]string{"ProgramData": `C:\PD`}, []string{`C:\PD\opencode\opencode.json`}},
		{"kiro linux", &kiro.Adapter{}, "linux", nil, []string{"/etc/kiro/managed-settings.json"}},
		{"grok linux", &grok.Adapter{}, "linux", nil, []string{"/etc/grok/requirements.toml", "/etc/claude-code/managed-settings.json"}},
		{"grok windows", &grok.Adapter{}, "windows", nil, []string{`C:\Program Files\ClaudeCode\managed-settings.json`}},
		{"unknown OS", &claude.Adapter{}, "plan9", nil, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			home := "/home/me"
			if tc.goos == "windows" {
				home = `C:\Users\me`
			}
			host := clients.NewHost(clients.HostProbes{GOOS: tc.goos, HomeDir: home, Environment: tc.env})
			var got []string
			for _, document := range tc.source.ManagedPolicyDocuments(host) {
				got = append(got, document.Path)
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("paths = %q, want %q", got, tc.want)
			}
		})
	}
}
