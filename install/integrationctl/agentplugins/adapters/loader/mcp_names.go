package loader

import (
	"sort"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// rejectUnusableServerNames moves servers whose name cannot safely become a key
// in a native client config to the invalid set. The Agent Plugins standard
// accepts any name, so this is the installer's own admission rule, applied after
// decoding and shared by every MCP source.
func rejectUnusableServerNames(component domain.MCPComponent, diagnostics []domain.Diagnostic) (domain.MCPComponent, []domain.Diagnostic) {
	names := make([]string, 0, len(component.Servers))
	for name := range component.Servers {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if err := domain.ValidateMCPServerName(name); err != nil {
			diagnostic := invalidOfficialMCP(name, err.Error())
			delete(component.Servers, name)
			component.InvalidServer[name] = diagnostic
			diagnostics = append(diagnostics, diagnostic)
		}
	}
	return component, diagnostics
}
