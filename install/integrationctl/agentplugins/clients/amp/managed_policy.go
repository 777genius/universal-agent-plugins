package amp

import (
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

var _ clients.ManagedPolicySource = (*Adapter)(nil)

// ManagedPolicyDocuments describes Amp's local managed-settings.json, which
// takes precedence over the workspace's managed settings document and over
// user and workspace settings (https://ampcode.com/docs/cli/settings#managed-settings):
// scalars win, lists combine with managed entries first, and objects merge
// key by key with managed values winning.
//
// A server the file defines under the same name therefore replaces this one.
// amp.mcpPermissions applies the first rule whose command, args or url
// pattern matches; those patterns are reported, not matched. They would see
// the managed launcher as the command of a stdio server, not the authored one.
// The workspace document and the enterprise MCP registry live on Amp's
// servers and are not read here.
func (*Adapter) ManagedPolicyDocuments(host clients.Host) []clients.ManagedPolicyDocument {
	programData := clients.ManagedPolicyWindowsDir(host, "ProgramData", `C:\ProgramData`)
	path, ok := shared.SystemPolicyPath(host,
		"/Library/Application Support/ampcode/managed-settings.json",
		"/etc/ampcode/managed-settings.json",
		clients.ManagedPolicyPath(host, programData, "ampcode", "managed-settings.json"))
	if !ok {
		return nil
	}
	mcp := domain.ComponentMCPServer
	rules := []clients.ManagedPolicyRule{
		{Setting: "amp.mcpServers", FlatKey: true, When: clients.PolicyListNames, Table: true, Effect: domain.ManagedPolicyBlocks, Component: mcp,
			Message: "the Amp managed settings define an MCP server with the same name, which Amp runs instead of this one",
			Action:  "use the MCP server of the same name that the administrator defines in the Amp managed settings, or install for another client"},
		{Setting: "amp.mcpPermissions", FlatKey: true, When: clients.PolicySettingEnabled, Effect: domain.ManagedPolicyNotEvaluated, Component: mcp,
			Message: "the Amp managed settings allow or reject MCP servers by command, args or url patterns (amp.mcpPermissions), which agentplugins does not match; " +
				"a stdio server starts through the agentplugins launcher, so a command pattern sees the launcher, not the authored command"},
	}
	return []clients.ManagedPolicyDocument{{Path: path, Format: clients.ManagedPolicyJSON, Rules: rules}}
}
