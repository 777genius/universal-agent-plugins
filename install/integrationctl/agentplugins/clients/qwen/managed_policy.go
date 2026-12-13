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
//
// mcp.allowed is concatenated across the system-defaults, user, workspace and
// system settings (settingsSchema.ts, MergeStrategy.CONCAT), so a user's own
// list can admit a server the system list omits, even when the system list
// is empty. Only the system file is read here, so that list is reported, not
// applied. skills.disabled, skills.defaultDisabled and skills.disabledLevels
// are unions, so the system entries always apply; skill names compare without
// regard to case. A skills.defaultDisabled entry is lifted by skills.enabled
// in any layer, so it is reported, not applied.
func (*Adapter) ManagedPolicyDocuments(host clients.Host) []clients.ManagedPolicyDocument {
	path, ok := shared.SystemPolicyPath(host, "/Library/Application Support/QwenCode/settings.json", "/etc/qwen-code/settings.json", `C:\ProgramData\qwen-code\settings.json`)
	if !ok {
		return nil
	}
	mcp, skill := domain.ComponentMCPServer, domain.ComponentSkill
	rules := append(shared.GeminiFamilySystemSettingsRules("Qwen Code"),
		clients.ManagedPolicyRule{Setting: "mcp.allowed", When: clients.PolicyListOmits, Effect: domain.ManagedPolicyNotEvaluated, Component: mcp,
			Message: "the Qwen Code system settings allow only the MCP servers named in mcp.allowed, but Qwen Code adds the mcp.allowed entries of the system-defaults, user and workspace settings, which agentplugins does not read"},
		clients.ManagedPolicyRule{Setting: "skills.defaultDisabled", When: clients.PolicyListNames, FoldCase: true, Effect: domain.ManagedPolicyNotEvaluated, Component: skill,
			Message: "the Qwen Code system settings disable this skill by default (skills.defaultDisabled) unless skills.enabled names it, which agentplugins does not read"},
	)
	for _, scope := range []domain.InstallScope{domain.ScopeUser, domain.ScopeProject} {
		rules = append(rules, clients.ManagedPolicyRule{
			Setting: "skills.disabledLevels", When: clients.PolicyListNames, Values: []string{string(scope)},
			Effect: domain.ManagedPolicyBlocks, Component: skill, Scopes: []domain.InstallScope{scope},
			Message: "the Qwen Code system settings skip every " + string(scope) + "-level skill (skills.disabledLevels)",
		})
	}
	return []clients.ManagedPolicyDocument{clients.ManagedPolicyEnvDocument(host, "QWEN_CODE_SYSTEM_SETTINGS_PATH",
		clients.ManagedPolicyDocument{Path: path, Format: clients.ManagedPolicyJSON, Rules: rules})}
}
