package qwen

import (
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

var _ clients.ManagedPolicySource = (*Adapter)(nil)

// ManagedPolicyDocuments describes the Qwen Code system settings file, which
// overrides user and project settings
// (https://github.com/QwenLM/qwen-code/blob/main/docs/users/configuration/settings.md).
// Its MCP lists accept glob patterns; those are reported, not matched.
func (*Adapter) ManagedPolicyDocuments(host clients.Host) []clients.ManagedPolicyDocument {
	path, ok := shared.SystemPolicyPath(host, "/Library/Application Support/QwenCode/settings.json", "/etc/qwen-code/settings.json", `C:\ProgramData\qwen-code\settings.json`)
	if !ok {
		return nil
	}
	rules := shared.GeminiFamilySystemSettingsRules("Qwen Code")
	for _, scope := range []domain.InstallScope{domain.ScopeUser, domain.ScopeProject} {
		rules = append(rules, clients.ManagedPolicyRule{
			Setting: "skills.disabledLevels", When: clients.PolicyListNames, Value: string(scope),
			Effect: domain.ManagedPolicyBlocks, Component: domain.ComponentSkill, Scopes: []domain.InstallScope{scope},
			Message: "the Qwen Code system settings skip every " + string(scope) + "-level skill (skills.disabledLevels)",
		})
	}
	return []clients.ManagedPolicyDocument{{
		Path: clients.ManagedPolicyEnvPath(host, "QWEN_CODE_SYSTEM_SETTINGS_PATH", path), Format: clients.ManagedPolicyJSON, Rules: rules,
	}}
}
