package copilot

import (
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

var _ clients.ManagedPolicySource = (*Adapter)(nil)

// ManagedPolicyDocuments describes the file-based enterprise managed settings
// of GitHub Copilot CLI
// (https://docs.github.com/en/copilot/reference/enterprise-administrators/enterprise-managed-settings).
// User installs are plugins from a local marketplace. MDM preferences, the
// Windows registry and server-managed settings are not read.
func (*Adapter) ManagedPolicyDocuments(host clients.Host) []clients.ManagedPolicyDocument {
	programFiles := clients.ManagedPolicyWindowsDir(host, "ProgramFiles", `C:\Program Files`)
	path, ok := shared.SystemPolicyPath(host, "/Library/Application Support/GitHubCopilot/managed-settings.json", "/etc/github-copilot/managed-settings.json",
		clients.ManagedPolicyPath(host, programFiles, "GitHubCopilot", "managed-settings.json"))
	if !ok {
		return nil
	}
	mcp, user, project := domain.ComponentMCPServer, []domain.InstallScope{domain.ScopeUser}, []domain.InstallScope{domain.ScopeProject}
	return []clients.ManagedPolicyDocument{{
		Path: path, Format: clients.ManagedPolicyJSON,
		Rules: []clients.ManagedPolicyRule{
			{Setting: "allowedMcpServers", When: clients.PolicyListEmpty, Effect: domain.ManagedPolicyBlocks, Component: mcp,
				Message: "allowedMcpServers admits only matching MCP servers, and an empty list blocks all but built-in servers"},
			{Setting: "deniedMcpServers", When: clients.PolicySettingEnabled, Effect: domain.ManagedPolicyNotEvaluated, Component: mcp,
				Message: "deniedMcpServers blocks matching MCP servers; agentplugins does not match server names, URLs or commands"},
			{Setting: "strictKnownMarketplaces", When: clients.PolicyListEmpty, Effect: domain.ManagedPolicyBlocks, Scopes: user,
				Message: "strictKnownMarketplaces limits plugin installation to listed marketplaces, and an empty list allows none"},
			{Setting: "strictKnownMarketplaces", When: clients.PolicySettingPresent, Effect: domain.ManagedPolicyNotEvaluated, Scopes: project,
				Message: "strictKnownMarketplaces limits plugin installation to listed marketplaces; agentplugins does not match its entries for project installs"},
			{Setting: "strictPluginOnlyCustomization", When: clients.PolicySettingEnabled, Effect: domain.ManagedPolicyNotEvaluated,
				Message: "strictPluginOnlyCustomization requires customizations to come from eligible plugins; agentplugins does not evaluate eligibility"},
		},
	}}
}
