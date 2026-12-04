package claude

import (
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

var _ clients.ManagedPolicySource = (*Adapter)(nil)

// claudeLockedSurfaces are the strictPluginOnlyCustomization surface names
// Claude Code documents. It ignores names it does not recognize, and locking
// any one of these skips skills-directory plugins as a whole
// (https://code.claude.com/docs/en/settings-reference,
// https://code.claude.com/docs/en/plugins/loading).
var claudeLockedSurfaces = []string{"skills", "agents", "hooks", "mcp"}

// ManagedPolicyDocuments describes Claude Code's managed policy
// (https://code.claude.com/docs/en/managed-settings, managed-mcp,
// plugins/loading).
//
// managed-mcp.json is read on its own, whichever managed settings source is in
// effect, so it is applied. managed-settings.json is only the lowest managed
// settings source: by default Claude Code uses the first source that delivers
// a policy (server-managed settings, then an MDM profile or the HKLM key, then
// the files) and ignores the rest. Server-managed settings cannot be seen
// from the machine, so the file's marketplace and customization locks are
// reported, not applied. User installs are skills-directory plugins; a
// project install can also be a marketplace plugin, so there the locks are
// reported whatever their entries. The presence of an MDM profile or the
// HKLM policy key is reported, because they are not parsed.
func (*Adapter) ManagedPolicyDocuments(host clients.Host) []clients.ManagedPolicyDocument {
	dir, ok := shared.ClaudeCodeManagedDir(host)
	if !ok {
		return nil
	}
	userScope, projectScope := []domain.InstallScope{domain.ScopeUser}, []domain.InstallScope{domain.ScopeProject}
	notEvaluated := domain.ManagedPolicyNotEvaluated
	const precedence = "; it applies only if no server-managed settings, MDM profile or HKLM policy delivers Claude Code policy, and agentplugins cannot see server-managed settings"
	return append([]clients.ManagedPolicyDocument{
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
				{Setting: "strictPluginOnlyCustomization", When: clients.PolicyLockList, Values: claudeLockedSurfaces, Effect: notEvaluated, Scopes: userScope,
					Message: "strictPluginOnlyCustomization locks customization to marketplace plugins, so Claude Code skips skills-directory plugins such as this one" + precedence},
				{Setting: "strictPluginOnlyCustomization", When: clients.PolicySettingEnabled, Effect: notEvaluated, Scopes: projectScope,
					Message: "strictPluginOnlyCustomization locks customization to marketplace plugins; agentplugins does not evaluate it for project installs"},
				{Setting: "strictKnownMarketplaces", Alias: "allowedMarketplaces", When: clients.PolicyListOmits, Field: "source", Values: []string{"skills-dir"}, Effect: notEvaluated, Scopes: userScope,
					Message: "strictKnownMarketplaces has no skills-dir source, so Claude Code skips skills-directory plugins such as this one" + precedence},
				{Setting: "strictKnownMarketplaces", Alias: "allowedMarketplaces", When: clients.PolicySettingPresent, Effect: notEvaluated, Scopes: projectScope,
					Message: "strictKnownMarketplaces limits plugin sources; agentplugins does not match its entries for project installs"},
				{Setting: "blockedMarketplaces", When: clients.PolicyListNames, Field: "source", Values: []string{"skills-dir"}, Effect: notEvaluated, Scopes: userScope,
					Message: "blockedMarketplaces blocks the skills-dir source, so Claude Code skips skills-directory plugins such as this one" + precedence},
				{Setting: "blockedMarketplaces", When: clients.PolicySettingEnabled, Effect: notEvaluated, Scopes: projectScope,
					Message: "blockedMarketplaces blocks some plugin sources; agentplugins does not match its entries for project installs"},
				{Setting: "allowedMcpServers", When: clients.PolicySettingPresent, Effect: notEvaluated, Component: domain.ComponentMCPServer,
					Message: "allowedMcpServers admits only matching MCP servers; agentplugins does not match server URLs, commands or plugin server names"},
				{Setting: "deniedMcpServers", When: clients.PolicySettingEnabled, Effect: notEvaluated, Component: domain.ComponentMCPServer,
					Message: "deniedMcpServers blocks matching MCP servers; agentplugins does not match server URLs, commands or plugin server names"},
			},
		},
	}, shared.MDMPolicyDocuments(host, "com.anthropic.claudecode", `SOFTWARE\Policies\ClaudeCode`, "Claude Code")...)
}
