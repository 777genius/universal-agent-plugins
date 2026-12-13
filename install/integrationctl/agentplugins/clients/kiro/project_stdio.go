package kiro

import (
	"fmt"
	"path/filepath"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// The workspace JSON does not need an undocumented cwd field: the trusted
// launcher establishes the selected package/data cwd before starting stdio.
func projectKiroStdio(in clients.ProjectionInput) error {
	if err := shared.DeliverManagedStdio(in.DeliverLauncher(), in.StagingPath, in.Envelope, in.Plan); err != nil {
		return err
	}
	servers := map[string]any{}
	for _, name := range shared.SupportedMCPNames(in.Plan) {
		entry, err := projectedKiroMCPServer(in.StagingPath, name)
		if err != nil {
			return err
		}
		delete(entry, "type") // Kiro selects local/remote from command/url, not portable transport tags.
		source := in.Envelope.MCP.Servers[name]
		if source.Type == "stdio" {
			if err := bindKiroProjectStdio(entry, source, in.Plan.ActivePath, in.PluginDataPath); err != nil {
				return err
			}
		}
		servers[name] = entry
	}
	if len(servers) == 0 {
		return nil
	}
	return shared.WriteJSON(filepath.Join(in.StagingPath, "mcp.json"), map[string]any{"mcpServers": servers})
}

func bindKiroProjectStdio(entry map[string]any, source domain.MCPServer, packageRoot, dataRoot string) error {
	if err := shared.BindManagedLauncher(entry, source.Decoded, packageRoot, dataRoot); err != nil {
		return fmt.Errorf("kiro %w", err)
	}
	return nil
}
