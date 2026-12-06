package shared

import (
	"strings"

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

// MDMPolicyDocuments are the locations where an MDM profile or Group Policy
// delivers a client's policy outside its files: forced macOS managed
// preferences for the domain, device-wide and for the user, and the HKLM
// policy key on Windows. They are not parsed. Their presence is reported as not
// evaluated, because such a policy can restrict the client and can take
// precedence over the files that are read.
func MDMPolicyDocuments(host clients.Host, domainName, registryKey, product string) []clients.ManagedPolicyDocument {
	rule := []clients.ManagedPolicyRule{{
		When: clients.PolicyDocumentPresent, Effect: domain.ManagedPolicyNotEvaluated,
		Message: "an MDM or Group Policy profile delivers " + product + " policy, which agentplugins does not read; it can restrict what this client loads and take precedence over the policy files",
	}}
	switch host.GOOS() {
	case "darwin":
		documents := []clients.ManagedPolicyDocument{{Path: "/Library/Managed Preferences/" + domainName + ".plist", Format: clients.ManagedPolicyOpaque, Rules: rule}}
		// A per-user profile lives under the user's short name, which is the
		// last element of a standard macOS home directory.
		if user, ok := strings.CutPrefix(strings.TrimRight(host.HomeDir(), "/"), "/Users/"); ok && user != "" && !strings.Contains(user, "/") {
			documents = append(documents, clients.ManagedPolicyDocument{
				Path: "/Library/Managed Preferences/" + user + "/" + domainName + ".plist", Format: clients.ManagedPolicyOpaque, Rules: rule,
			})
		}
		return documents
	case "windows":
		return []clients.ManagedPolicyDocument{{Path: `HKLM\` + registryKey, Format: clients.ManagedPolicyRegistry, Rules: rule}}
	}
	return nil
}

// GeminiFamilySystemSettingsRules are the system settings.json rules whose
// effect Gemini CLI and its fork Qwen Code share. Both merge the system file
// over user and project settings and combine these lists across every layer,
// so a server the system denylist names or the system file redefines under
// the same name does not run as installed, and a skill named in
// skills.disabled (compared without regard to case) is hidden. mcp.allowed
// differs between the two and is described by each client.
func GeminiFamilySystemSettingsRules(product string) []clients.ManagedPolicyRule {
	mcp, skill := domain.ComponentMCPServer, domain.ComponentSkill
	return []clients.ManagedPolicyRule{
		{Setting: "mcp.excluded", When: clients.PolicyListNames, Effect: domain.ManagedPolicyBlocks, Component: mcp,
			Message: "the " + product + " system settings exclude this MCP server in mcp.excluded"},
		{Setting: "mcpServers", When: clients.PolicyListNames, Table: true, Effect: domain.ManagedPolicyBlocks, Component: mcp,
			Message: "the " + product + " system settings define an MCP server with the same name, which " + product + " runs instead of this one",
			Action:  "use the MCP server of the same name that the administrator defines in the " + product + " system settings, or install for another client"},
		{Setting: "skills.disabled", When: clients.PolicyListNames, FoldCase: true, Effect: domain.ManagedPolicyBlocks, Component: skill,
			Message: "the " + product + " system settings disable this skill in skills.disabled"},
	}
}
