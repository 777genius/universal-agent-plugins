package amp

import (
	"fmt"
	"path/filepath"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
)

// bindStagedStdio rewrites each staged stdio entry to start through the
// managed launcher, which enters the package or data cwd Amp would ignore.
// The child command and arguments stay plain launcher arguments, so Amp still
// expands a ${NAME} reference in them, as it does in env values.
func bindStagedStdio(in clients.ProjectionInput) error {
	names := shared.SupportedMCPNames(in.Plan)
	if len(names) == 0 {
		return nil
	}
	document, entries, err := shared.ProjectedSelection(in.StagingPath)
	if err != nil {
		return err
	}
	for _, name := range names {
		source := in.Envelope.MCP.Servers[name]
		if source.Type != "stdio" {
			continue
		}
		entry, ok := entries[name].(map[string]any)
		if !ok {
			return fmt.Errorf("projected Amp MCP server %q is missing", name)
		}
		if err := shared.BindManagedLauncher(entry, source.Decoded, in.Plan.ActivePath, in.PluginDataPath); err != nil {
			return fmt.Errorf("amp stdio MCP server %s: %w", name, err)
		}
	}
	return shared.WriteJSON(filepath.Join(in.StagingPath, "mcp.json"), document)
}
