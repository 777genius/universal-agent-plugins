package grok

import (
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

var _ clients.ManagedPolicySource = (*Adapter)(nil)

// ManagedPolicyDocuments describes the Grok Build TUI system requirements
// file, whose pinned values no lower layer overrides, and the subset of
// Claude Code managed settings Grok honors: permission rules, MCP server
// allowlists and marketplace restrictions (https://docs.x.ai/build/enterprise).
// Which keys a pin covers, and where and how Grok reads the Claude file, is not
// documented, so everything here is reported, not applied. Grok documents
// only /etc/grok, so Windows has no location; /etc/grok/managed_config.toml
// is the lowest layer, under user config, and cannot neutralize it.
func (*Adapter) ManagedPolicyDocuments(host clients.Host) []clients.ManagedPolicyDocument {
	mcp, skill := domain.ComponentMCPServer, domain.ComponentSkill
	var documents []clients.ManagedPolicyDocument
	if host.GOOS() != "windows" {
		documents = append(documents, clients.ManagedPolicyDocument{
			Path: "/etc/grok/requirements.toml", Format: clients.ManagedPolicyTOML,
			Rules: []clients.ManagedPolicyRule{
				{Setting: "mcp_servers", When: clients.PolicySettingEnabled, Effect: domain.ManagedPolicyNotEvaluated, Component: mcp,
					Message: "/etc/grok/requirements.toml pins MCP server settings; agentplugins does not compare them"},
				{Setting: "permission", When: clients.PolicySettingEnabled, Effect: domain.ManagedPolicyNotEvaluated, Component: mcp,
					Message: "/etc/grok/requirements.toml pins permission rules that can deny MCP tools; agentplugins does not match them"},
				{Setting: "skills", When: clients.PolicySettingEnabled, Effect: domain.ManagedPolicyNotEvaluated, Component: skill,
					Message: "/etc/grok/requirements.toml pins skill settings; agentplugins does not compare them"},
				{Setting: "plugins", When: clients.PolicySettingEnabled, Effect: domain.ManagedPolicyNotEvaluated,
					Message: "/etc/grok/requirements.toml pins plugin settings; agentplugins does not compare them"},
			},
		})
	}
	if dir, ok := shared.ClaudeCodeManagedDir(host); ok {
		documents = append(documents, clients.ManagedPolicyDocument{
			Path: clients.ManagedPolicyPath(host, dir, "managed-settings.json"), Format: clients.ManagedPolicyJSON,
			Rules: []clients.ManagedPolicyRule{
				{Setting: "allowedMcpServers", When: clients.PolicySettingPresent, Effect: domain.ManagedPolicyNotEvaluated, Component: mcp,
					Message: "Grok honors the Claude Code managed MCP server allowlist; agentplugins does not match its entries"},
				{Setting: "deniedMcpServers", When: clients.PolicySettingEnabled, Effect: domain.ManagedPolicyNotEvaluated, Component: mcp,
					Message: "Grok honors the Claude Code managed MCP server denylist; agentplugins does not match its entries"},
				{Setting: "permissions.deny", When: clients.PolicySettingEnabled, Effect: domain.ManagedPolicyNotEvaluated, Component: mcp,
					Message: "Grok honors the Claude Code managed permission rules, which can deny MCP tools; agentplugins does not match them"},
				{Setting: "strictKnownMarketplaces", Alias: "allowedMarketplaces", When: clients.PolicySettingPresent, Effect: domain.ManagedPolicyNotEvaluated,
					Message: "Grok honors the Claude Code managed marketplace allowlist; agentplugins does not match its entries"},
				{Setting: "blockedMarketplaces", When: clients.PolicySettingEnabled, Effect: domain.ManagedPolicyNotEvaluated,
					Message: "Grok honors the Claude Code managed marketplace denylist; agentplugins does not match its entries"},
			},
		})
	}
	return documents
}
