package cursor

import (
	"fmt"
	"path/filepath"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// The project lane uses the existing trusted launcher to establish cwd rather
// than assuming Cursor interprets the portable cwd field or plugin placeholders.
func projectCursorStdio(in clients.ProjectionInput) error {
	if err := shared.DeliverManagedStdio(in.DeliverLauncher(), in.StagingPath, in.Envelope, in.Plan); err != nil {
		return err
	}
	if len(shared.SupportedMCPNames(in.Plan)) == 0 {
		return nil
	}
	file, err := nativeconfig.New().ReadExactFile(filepath.Join(in.StagingPath, "mcp.json"))
	if err != nil {
		return err
	}
	document, err := shared.DecodeStrictJSONObject(file.Body)
	if err != nil {
		return err
	}
	servers, ok := document["mcpServers"].(map[string]any)
	if !ok {
		return fmt.Errorf("cursor package has no MCP collection")
	}
	for _, name := range shared.SupportedMCPNames(in.Plan) {
		server := in.Envelope.MCP.Servers[name]
		if server.Type != "stdio" {
			continue
		}
		entry, ok := servers[name].(map[string]any)
		if !ok {
			return fmt.Errorf("cursor projected stdio entry is missing")
		}
		if err := bindCursorStdio(entry, server, in.Plan.ActivePath, in.PluginDataPath); err != nil {
			return err
		}
	}
	return shared.WriteJSON(filepath.Join(in.StagingPath, "mcp.json"), document)
}

// bindCursorStdio uses the encoded launcher binding it shares with Zed: the
// child command and arguments travel base64-encoded, so no expansion of
// relative paths or environment-looking strings in MCP arguments reaches them.
func bindCursorStdio(entry map[string]any, server domain.MCPServer, activePath, dataPath string) error {
	if err := shared.BindEncodedManagedLauncher(entry, server.Decoded, activePath, dataPath); err != nil {
		return fmt.Errorf("cursor stdio MCP server: %w", err)
	}
	return nil
}
