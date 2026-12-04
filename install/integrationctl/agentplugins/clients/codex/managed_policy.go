package codex

import (
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

var _ clients.ManagedPolicySource = (*Adapter)(nil)

// ManagedPolicyDocuments describes Codex's admin-enforced requirements.toml
// and legacy managed_config.toml
// (https://learn.chatgpt.com/docs/enterprise/managed-configuration). User
// installs are plugins from a local marketplace; project installs write native
// skills and MCP servers.
//
// The system requirements.toml is the lowest requirements layer: requirements
// from the cloud config bundle, legacy managed_config.toml fields and macOS
// MDM merge over it, higher layers override its values and tables merge by
// key (codex-rs/config/src/requirements_layers/stack.rs). An empty
// mcp_servers table or features.plugins = false can therefore be lifted by a
// layer agentplugins cannot read, so they are reported, not applied. On
// Windows the HKLM key can also point Codex at another requirements file.
// Codex no longer reads CODEX_HOME/managed_config.toml on Windows
// (codex-rs/config/src/loader/layer_io.rs), so only /etc/codex is read there.
func (*Adapter) ManagedPolicyDocuments(host clients.Host) []clients.ManagedPolicyDocument {
	requirements := clients.ManagedPolicyPath(host, "/etc/codex", "requirements.toml")
	if host.GOOS() == "windows" {
		requirements = clients.ManagedPolicyPath(host, clients.ManagedPolicyWindowsDir(host, "ProgramData", `C:\ProgramData`), "OpenAI", "Codex", "requirements.toml")
	}
	user, notEvaluated := []domain.InstallScope{domain.ScopeUser}, domain.ManagedPolicyNotEvaluated
	const lifted = "; cloud requirements, managed_config.toml or an MDM profile, which agentplugins does not read, can lift it"
	documents := []clients.ManagedPolicyDocument{{
		Path: requirements, Format: clients.ManagedPolicyTOML,
		Rules: []clients.ManagedPolicyRule{
			{Setting: "mcp_servers", When: clients.PolicyListEmpty, Table: true, Effect: notEvaluated, Component: domain.ComponentMCPServer,
				Message: "the mcp_servers allowlist in requirements.toml limits which MCP servers Codex enables, and an empty one disables all of them" + lifted},
			{Setting: "features.plugins", Alias: "feature_requirements.plugins", When: clients.PolicySettingFalse, Effect: notEvaluated, Scopes: user,
				Message: "requirements.toml turns plugins off (features.plugins = false)" + lifted},
			{Setting: "marketplaces.restrict_to_allowed_sources", When: clients.PolicySettingEnabled, Effect: notEvaluated, Scopes: user,
				Message: "requirements.toml restricts plugin marketplace sources; agentplugins does not match its source rules"},
			{Setting: "plugins", When: clients.PolicySettingEnabled, Effect: notEvaluated, Component: domain.ComponentMCPServer, Scopes: user,
				Message: "requirements.toml lists approved plugin MCP server identities; agentplugins does not match them"},
		},
	}}
	if host.GOOS() != "windows" {
		documents = append(documents, clients.ManagedPolicyDocument{
			Path: "/etc/codex/managed_config.toml", Format: clients.ManagedPolicyTOML,
			Rules: []clients.ManagedPolicyRule{
				{Setting: "mcp_servers", When: clients.PolicySettingEnabled, Effect: notEvaluated, Component: domain.ComponentMCPServer,
					Message: "managed_config.toml sets MCP servers that Codex applies over config.toml at every start; agentplugins does not compare them"},
				{Setting: "features.plugins", When: clients.PolicySettingFalse, Effect: notEvaluated, Scopes: user,
					Message: "managed_config.toml turns plugins off over the user's config.toml; an MDM profile, which agentplugins does not read, can turn them back on"},
				{Setting: "plugins", When: clients.PolicySettingEnabled, Effect: notEvaluated, Scopes: user,
					Message: "managed_config.toml sets plugin entries that Codex applies over config.toml at every start; agentplugins does not compare them"},
			},
		})
	}
	return append(documents, shared.MDMPolicyDocuments(host, "com.openai.codex", `SOFTWARE\Policies\OpenAI\Codex`, "Codex")...)
}
