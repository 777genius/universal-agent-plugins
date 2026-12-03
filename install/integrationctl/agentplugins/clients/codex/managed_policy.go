package codex

import (
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

var _ clients.ManagedPolicySource = (*Adapter)(nil)

// ManagedPolicyDocuments describes Codex's admin-enforced requirements.toml
// and legacy managed_config.toml
// (https://learn.chatgpt.com/docs/enterprise/managed-configuration). User
// installs are plugins from a local marketplace; project installs write native
// skills and MCP servers. macOS MDM payloads and cloud requirements are not
// read.
func (*Adapter) ManagedPolicyDocuments(host clients.Host) []clients.ManagedPolicyDocument {
	requirements := clients.ManagedPolicyPath(host, "/etc/codex", "requirements.toml")
	managed := clients.ManagedPolicyPath(host, "/etc/codex", "managed_config.toml")
	if host.GOOS() == "windows" {
		requirements = clients.ManagedPolicyPath(host, clients.ManagedPolicyWindowsDir(host, "ProgramData", `C:\ProgramData`), "OpenAI", "Codex", "requirements.toml")
		managed = clients.ManagedPolicyPath(host, host.HomeDir(), ".codex", "managed_config.toml")
	}
	user := []domain.InstallScope{domain.ScopeUser}
	return []clients.ManagedPolicyDocument{
		{
			Path: requirements, Format: clients.ManagedPolicyTOML,
			Rules: []clients.ManagedPolicyRule{
				{Setting: "mcp_servers", When: clients.PolicyListEmpty, Effect: domain.ManagedPolicyBlocks, Component: domain.ComponentMCPServer,
					Message: "the mcp_servers allowlist in requirements.toml limits which MCP servers Codex enables, and an empty one disables all of them"},
				{Setting: "features.plugins", When: clients.PolicySettingFalse, Effect: domain.ManagedPolicyBlocks, Scopes: user,
					Message: "requirements.toml sets features.plugins = false, so Codex turns plugins off"},
				{Setting: "marketplaces.restrict_to_allowed_sources", When: clients.PolicySettingEnabled, Effect: domain.ManagedPolicyNotEvaluated, Scopes: user,
					Message: "requirements.toml restricts plugin marketplace sources; agentplugins does not match its source rules"},
				{Setting: "plugins", When: clients.PolicySettingEnabled, Effect: domain.ManagedPolicyNotEvaluated, Component: domain.ComponentMCPServer, Scopes: user,
					Message: "requirements.toml lists approved plugin MCP server identities; agentplugins does not match them"},
			},
		},
		{
			Path: managed, Format: clients.ManagedPolicyTOML,
			Rules: []clients.ManagedPolicyRule{
				{Setting: "mcp_servers", When: clients.PolicySettingEnabled, Effect: domain.ManagedPolicyNotEvaluated, Component: domain.ComponentMCPServer,
					Message: "managed_config.toml sets MCP servers that Codex applies over config.toml at every start; agentplugins does not compare them"},
				{Setting: "features.plugins", When: clients.PolicySettingFalse, Effect: domain.ManagedPolicyNotEvaluated, Scopes: user,
					Message: "managed_config.toml turns plugins off at every Codex start; a user can turn them back on for one run"},
				{Setting: "plugins", When: clients.PolicySettingEnabled, Effect: domain.ManagedPolicyNotEvaluated, Scopes: user,
					Message: "managed_config.toml sets plugin entries that Codex applies over config.toml at every start; agentplugins does not compare them"},
			},
		},
	}
}
