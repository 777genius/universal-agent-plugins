package shared

import (
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// ClaudeCodeManagedDir is the system directory that holds Claude Code's
// managed-settings.json, managed-settings.d/ and managed-mcp.json
// (https://code.claude.com/docs/en/managed-settings). Grok Build also reads a
// subset of that managed-settings.json for compatibility.
func ClaudeCodeManagedDir(host clients.Host) (string, bool) {
	return SystemPolicyPath(host, "/Library/Application Support/ClaudeCode", "/etc/claude-code", `C:\Program Files\ClaudeCode`)
}

// SystemPolicyPath picks the documented location for the host's OS. Clients
// document a path per OS; an OS they do not name has no policy location.
func SystemPolicyPath(host clients.Host, darwin, linux, windows string) (string, bool) {
	var path string
	switch host.GOOS() {
	case "darwin":
		path = darwin
	case "linux":
		path = linux
	case "windows":
		path = windows
	}
	return path, path != ""
}

// GeminiFamilySystemSettingsRules are the system settings.json keys that
// Gemini CLI and its fork Qwen Code both document. System settings override
// user and project settings, so a server the allowlist omits, the denylist
// names or the system file redefines under the same name does not run as
// installed, and a skill named in skills.disabled is hidden.
func GeminiFamilySystemSettingsRules(product string) []clients.ManagedPolicyRule {
	mcp, skill := domain.ComponentMCPServer, domain.ComponentSkill
	return []clients.ManagedPolicyRule{
		{Setting: "mcp.allowed", When: clients.PolicyListOmits, Effect: domain.ManagedPolicyBlocks, Component: mcp,
			Message: "the " + product + " system settings allow only the MCP servers named in mcp.allowed"},
		{Setting: "mcp.excluded", When: clients.PolicyListNames, Effect: domain.ManagedPolicyBlocks, Component: mcp,
			Message: "the " + product + " system settings exclude this MCP server in mcp.excluded"},
		{Setting: "mcpServers", When: clients.PolicyListNames, Effect: domain.ManagedPolicyBlocks, Component: mcp,
			Message: "the " + product + " system settings define an MCP server with the same name, which replaces this one"},
		{Setting: "skills.disabled", When: clients.PolicyListNames, Effect: domain.ManagedPolicyBlocks, Component: skill,
			Message: "the " + product + " system settings disable this skill in skills.disabled"},
	}
}
