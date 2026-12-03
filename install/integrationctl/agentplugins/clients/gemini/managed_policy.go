package gemini

import (
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

var _ clients.ManagedPolicySource = (*Adapter)(nil)

// ManagedPolicyDocuments describes the Gemini CLI system settings file, which
// overrides user and project settings
// (https://github.com/google-gemini/gemini-cli/blob/main/docs/reference/configuration.md,
// docs/cli/enterprise.md). system-defaults.json is a base layer users
// override, and Management Console admin controls are not local files.
func (*Adapter) ManagedPolicyDocuments(host clients.Host) []clients.ManagedPolicyDocument {
	path, ok := shared.SystemPolicyPath(host, "/Library/Application Support/GeminiCli/settings.json", "/etc/gemini-cli/settings.json", `C:\ProgramData\gemini-cli\settings.json`)
	if !ok {
		return nil
	}
	rules := append(shared.GeminiFamilySystemSettingsRules("Gemini CLI"),
		clients.ManagedPolicyRule{Setting: "skills.enabled", When: clients.PolicySettingFalse, Effect: domain.ManagedPolicyBlocks, Component: domain.ComponentSkill,
			Message: "the Gemini CLI system settings turn Agent Skills off (skills.enabled = false)"},
		clients.ManagedPolicyRule{Setting: "admin", When: clients.PolicySettingEnabled, Effect: domain.ManagedPolicyNotEvaluated,
			Message: "the Gemini CLI system settings set admin controls, which agentplugins does not evaluate"},
	)
	return []clients.ManagedPolicyDocument{{
		Path: clients.ManagedPolicyEnvPath(host, "GEMINI_CLI_SYSTEM_SETTINGS_PATH", path), Format: clients.ManagedPolicyJSON, Rules: rules,
	}}
}
