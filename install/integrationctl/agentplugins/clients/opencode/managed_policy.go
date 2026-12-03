package opencode

import (
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

var _ clients.ManagedPolicySource = (*Adapter)(nil)

// ManagedPolicyDocuments describes the OpenCode system configuration whose
// policies outrank user and project configuration
// (https://opencode.ai/docs/enterprise, https://opencode.ai/docs/policies).
// Policy statements use patterns and last-match-wins order, so they are
// reported, not evaluated. macOS managed preferences are not read.
func (*Adapter) ManagedPolicyDocuments(host clients.Host) []clients.ManagedPolicyDocument {
	programData := clients.ManagedPolicyWindowsDir(host, "ProgramData", `C:\ProgramData`)
	path, ok := shared.SystemPolicyPath(host, "/Library/Application Support/opencode/opencode.json", "/etc/opencode/opencode.json",
		clients.ManagedPolicyPath(host, programData, "opencode", "opencode.json"))
	if !ok {
		return nil
	}
	return []clients.ManagedPolicyDocument{{
		Path: path, Format: clients.ManagedPolicyJSON,
		Rules: []clients.ManagedPolicyRule{{
			Setting: "policies", When: clients.PolicySettingEnabled, Effect: domain.ManagedPolicyNotEvaluated,
			Message: "the OpenCode system configuration has policies that can deny MCP servers, skills and plugins; agentplugins does not evaluate them",
		}},
	}}
}
