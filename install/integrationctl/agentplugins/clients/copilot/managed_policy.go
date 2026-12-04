package copilot

import (
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

var _ clients.ManagedPolicySource = (*Adapter)(nil)

// ManagedPolicyDocuments describes the file-based enterprise managed settings
// of GitHub Copilot CLI
// (https://docs.github.com/en/copilot/reference/enterprise-administrators/enterprise-managed-settings,
// https://docs.github.com/en/copilot/how-tos/administer-copilot/manage-for-enterprise/use-managed-settings/deploy-managed-settings).
// User installs are plugins from a local marketplace.
//
// MDM-managed and server-managed settings take precedence over the file, but
// allowedMcpServers is the intersection of every source, so an empty file list
// blocks plugin servers whatever the other sources say. strictKnownMarketplaces
// follows the ordinary precedence, so a higher source can replace it and it is
// reported, not applied. On macOS and Linux the CLI rejects a file that is not
// a regular file owned by root and writable only by root. Server-managed
// settings cannot be seen from the machine; the presence of an MDM profile or
// the HKLM policy key is reported.
func (*Adapter) ManagedPolicyDocuments(host clients.Host) []clients.ManagedPolicyDocument {
	programFiles := clients.ManagedPolicyWindowsDir(host, "ProgramFiles", `C:\Program Files`)
	path, ok := shared.SystemPolicyPath(host, "/Library/Application Support/GitHubCopilot/managed-settings.json", "/etc/github-copilot/managed-settings.json",
		clients.ManagedPolicyPath(host, programFiles, "GitHubCopilot", "managed-settings.json"))
	if !ok {
		return nil
	}
	mcp, user, project := domain.ComponentMCPServer, []domain.InstallScope{domain.ScopeUser}, []domain.InstallScope{domain.ScopeProject}
	notEvaluated := domain.ManagedPolicyNotEvaluated
	return append([]clients.ManagedPolicyDocument{{
		Path: path, Format: clients.ManagedPolicyJSON, AdminOwned: host.GOOS() != "windows",
		Rules: []clients.ManagedPolicyRule{
			{Setting: "allowedMcpServers", When: clients.PolicyListEmpty, Effect: domain.ManagedPolicyBlocks, Component: mcp,
				Message: "allowedMcpServers admits only matching MCP servers, and an empty list blocks all but built-in servers"},
			{Setting: "deniedMcpServers", When: clients.PolicySettingEnabled, Effect: notEvaluated, Component: mcp,
				Message: "deniedMcpServers blocks matching MCP servers; agentplugins does not match server names, URLs or commands"},
			{Setting: "strictKnownMarketplaces", When: clients.PolicyListEmpty, Effect: notEvaluated, Scopes: user,
				Message: "strictKnownMarketplaces limits plugin installation to listed marketplaces, and an empty list allows none; MDM-managed or server-managed settings, which agentplugins does not read, take precedence over it"},
			{Setting: "strictKnownMarketplaces", When: clients.PolicySettingPresent, Effect: notEvaluated, Scopes: project,
				Message: "strictKnownMarketplaces limits plugin installation to listed marketplaces; agentplugins does not match its entries for project installs"},
			{Setting: "strictPluginOnlyCustomization", When: clients.PolicySettingEnabled, Effect: notEvaluated,
				Message: "strictPluginOnlyCustomization requires customizations to come from eligible plugins; agentplugins does not evaluate eligibility"},
		},
	}}, shared.MDMPolicyDocuments(host, "com.github.copilot", `SOFTWARE\Policies\GitHubCopilot`, "GitHub Copilot")...)
}
