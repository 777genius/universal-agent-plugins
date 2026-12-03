package claude

import (
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

var _ clients.ManagedPolicySource = (*Adapter)(nil)

// ManagedPolicyDocuments describes Claude Code's file-based managed policy
// (https://code.claude.com/docs/en/managed-settings, managed-mcp,
// plugins/loading). User installs are skills-directory plugins, which the
// documented marketplace and customization locks skip. A project install can
// also be a marketplace plugin, so those locks are reported there, not applied.
// MDM profiles, the Windows registry and server-managed settings are not read.
func (*Adapter) ManagedPolicyDocuments(host clients.Host) []clients.ManagedPolicyDocument {
	dir, ok := shared.ClaudeCodeManagedDir(host)
	if !ok {
		return nil
	}
	userScope, projectScope := []domain.InstallScope{domain.ScopeUser}, []domain.InstallScope{domain.ScopeProject}
	return []clients.ManagedPolicyDocument{
		{
			Path: clients.ManagedPolicyPath(host, dir, "managed-mcp.json"), Format: clients.ManagedPolicyJSON,
			Rules: []clients.ManagedPolicyRule{{
				When: clients.PolicyDocumentPresent, Effect: domain.ManagedPolicyBlocks, Component: domain.ComponentMCPServer,
				Message: "managed-mcp.json takes exclusive control of MCP servers, so Claude Code does not load servers from plugins, .mcp.json or ~/.claude.json",
			}},
		},
		{
			Path: clients.ManagedPolicyPath(host, dir, "managed-settings.json"), Format: clients.ManagedPolicyJSON,
			DropIns: clients.ManagedPolicyPath(host, dir, "managed-settings.d"),
			Rules: []clients.ManagedPolicyRule{
				{Setting: "strictPluginOnlyCustomization", When: clients.PolicySettingEnabled, Effect: domain.ManagedPolicyBlocks, Scopes: userScope,
					Message: "strictPluginOnlyCustomization locks customization to marketplace plugins, so Claude Code skips skills-directory plugins such as this one"},
				{Setting: "strictPluginOnlyCustomization", When: clients.PolicySettingEnabled, Effect: domain.ManagedPolicyNotEvaluated, Scopes: projectScope,
					Message: "strictPluginOnlyCustomization locks customization to marketplace plugins; agentplugins does not evaluate it for project installs"},
				{Setting: "strictKnownMarketplaces", When: clients.PolicyListOmits, Field: "source", Value: "skills-dir", Effect: domain.ManagedPolicyBlocks, Scopes: userScope,
					Message: "strictKnownMarketplaces has no skills-dir source, so Claude Code skips skills-directory plugins such as this one"},
				{Setting: "strictKnownMarketplaces", When: clients.PolicySettingPresent, Effect: domain.ManagedPolicyNotEvaluated, Scopes: projectScope,
					Message: "strictKnownMarketplaces limits plugin sources; agentplugins does not match its entries for project installs"},
				{Setting: "blockedMarketplaces", When: clients.PolicyListNames, Field: "source", Value: "skills-dir", Effect: domain.ManagedPolicyBlocks, Scopes: userScope,
					Message: "blockedMarketplaces blocks the skills-dir source, so Claude Code skips skills-directory plugins such as this one"},
				{Setting: "blockedMarketplaces", When: clients.PolicySettingEnabled, Effect: domain.ManagedPolicyNotEvaluated, Scopes: projectScope,
					Message: "blockedMarketplaces blocks some plugin sources; agentplugins does not match its entries for project installs"},
				{Setting: "allowedMcpServers", When: clients.PolicySettingPresent, Effect: domain.ManagedPolicyNotEvaluated, Component: domain.ComponentMCPServer,
					Message: "allowedMcpServers admits only matching MCP servers; agentplugins does not match server URLs, commands or plugin server names"},
				{Setting: "deniedMcpServers", When: clients.PolicySettingEnabled, Effect: domain.ManagedPolicyNotEvaluated, Component: domain.ComponentMCPServer,
					Message: "deniedMcpServers blocks matching MCP servers; agentplugins does not match server URLs, commands or plugin server names"},
			},
		},
	}
}
