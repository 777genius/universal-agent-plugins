package amp

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/managedstdio"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/pathcontract"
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
		if err := bindLauncher(entry, source.Decoded, in.Plan.ActivePath, in.PluginDataPath); err != nil {
			return fmt.Errorf("amp stdio MCP server %s: %w", name, err)
		}
	}
	return shared.WriteJSON(filepath.Join(in.StagingPath, "mcp.json"), document)
}

func bindLauncher(entry, authored map[string]any, packageRoot, dataRoot string) error {
	if !filepath.IsAbs(packageRoot) || !filepath.IsAbs(dataRoot) {
		return fmt.Errorf("stdio requires absolute package and data roots")
	}
	rawCWD, _ := authored["cwd"].(string)
	cwd, err := pathcontract.ExpandCWD(rawCWD, packageRoot, dataRoot)
	if err != nil {
		return err
	}
	absoluteCWD, ok := entry["cwd"].(string)
	if !ok {
		return fmt.Errorf("projected stdio cwd is missing")
	}
	args, err := stringArguments(entry["args"])
	if err != nil {
		return err
	}
	// The launcher resolves a package-relative command against the package
	// root itself, so it receives the authored spelling.
	command, _ := authored["command"].(string)
	if strings.HasPrefix(command, "${package.root}/") {
		command = "./" + strings.TrimPrefix(command, "${package.root}/")
	}
	entry["command"] = filepath.Join(packageRoot, filepath.FromSlash(managedstdio.RelativeDirectory), managedstdio.ExecutableName)
	entry["args"] = managedstdio.Arguments(packageRoot, dataRoot, absoluteCWD, cwd.Anchor, command, args)
	delete(entry, "cwd")
	return nil
}

func stringArguments(raw any) ([]string, error) {
	if raw == nil {
		return nil, nil
	}
	values, ok := raw.([]any)
	if !ok {
		return nil, fmt.Errorf("stdio args must be an array")
	}
	args := make([]string, len(values))
	for index, value := range values {
		text, ok := value.(string)
		if !ok {
			return nil, fmt.Errorf("stdio args must contain strings")
		}
		args[index] = text
	}
	return args, nil
}
