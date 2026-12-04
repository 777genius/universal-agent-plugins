package kiro

import (
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

var _ clients.ManagedPolicySource = (*Adapter)(nil)

// ManagedPolicyDocuments describes Kiro's admin permission policy, which can
// deny or force prompts for MCP and skill use whatever the user allows
// (https://kiro.dev/docs/enterprise/governance/permissions). Its rules match
// glob patterns, so they are reported, not evaluated.
func (*Adapter) ManagedPolicyDocuments(host clients.Host) []clients.ManagedPolicyDocument {
	path, ok := shared.SystemPolicyPath(host, "/Library/Application Support/Kiro/managed-settings.json", "/etc/kiro/managed-settings.json", `C:\ProgramData\Kiro\managed-settings.json`)
	if !ok {
		return nil
	}
	rule := func(capability string, component domain.ComponentKind, noun string) clients.ManagedPolicyRule {
		return clients.ManagedPolicyRule{
			Setting: "rules", When: clients.PolicyListNames, Field: "capability", Values: []string{capability},
			Effect: domain.ManagedPolicyNotEvaluated, Component: component,
			Message: "the Kiro permission policy has " + capability + " rules that can deny or prompt for " + noun + "; agentplugins does not match their patterns",
		}
	}
	return []clients.ManagedPolicyDocument{{
		Path: path, Format: clients.ManagedPolicyJSON,
		Rules: []clients.ManagedPolicyRule{
			rule("mcp", domain.ComponentMCPServer, "MCP tools"),
			rule("skill", domain.ComponentSkill, "skills"),
			rule("all", "", "every capability"),
		},
	}}
}
