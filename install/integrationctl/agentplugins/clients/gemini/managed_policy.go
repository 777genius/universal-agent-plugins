package gemini

import (
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

var _ clients.ManagedPolicySource = (*Adapter)(nil)

// ManagedPolicyDocuments describes the Gemini CLI system settings file, which
// overrides user and project settings
// (https://github.com/google-gemini/gemini-cli/blob/main/docs/reference/configuration.md,
// docs/cli/enterprise.md). system-defaults.json is a base layer users
// override. admin settings are read only from the Management Console:
// settings.ts ignores admin in every file, so the file's admin key is not a
// policy.
//
// mcp.allowed is the intersection of the lists in the system, system-defaults,
// user and workspace settings, and an empty intersection allows every server
// (LoadedSettings.getConsolidatedAllowedMcpServers and
// McpClientManager.isBlockedBySettings). Only the system list is read here, so
// a server it omits is reported, not withheld, and an empty list is no
// restriction at all.
func (*Adapter) ManagedPolicyDocuments(host clients.Host) []clients.ManagedPolicyDocument {
	path, ok := shared.SystemPolicyPath(host, "/Library/Application Support/GeminiCli/settings.json", "/etc/gemini-cli/settings.json", `C:\ProgramData\gemini-cli\settings.json`)
	if !ok {
		return nil
	}
	rules := append(shared.GeminiFamilySystemSettingsRules("Gemini CLI"),
		clients.ManagedPolicyRule{Setting: "mcp.allowed", When: clients.PolicyListOmits, EmptyUnrestricted: true,
			Effect: domain.ManagedPolicyNotEvaluated, Component: domain.ComponentMCPServer,
			Message: "the Gemini CLI system settings allow only the MCP servers named in mcp.allowed, but Gemini CLI intersects that list with mcp.allowed in the system-defaults, user and workspace settings, which agentplugins does not read, and an empty intersection allows every server"},
		clients.ManagedPolicyRule{Setting: "skills.enabled", When: clients.PolicySettingFalse, Effect: domain.ManagedPolicyBlocks, Component: domain.ComponentSkill,
			Message: "the Gemini CLI system settings turn Agent Skills off (skills.enabled = false)"},
	)
	return []clients.ManagedPolicyDocument{clients.ManagedPolicyEnvDocument(host, "GEMINI_CLI_SYSTEM_SETTINGS_PATH",
		clients.ManagedPolicyDocument{Path: path, Format: clients.ManagedPolicyJSON, Rules: rules})}
}
