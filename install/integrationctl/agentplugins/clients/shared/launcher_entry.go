package shared

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/managedstdio"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/pathcontract"
)

// BindManagedLauncher rewrites one projected stdio entry to start through the
// managed launcher installed in the package, for clients that have no cwd
// field or ignore it. The launcher enters the authored cwd (package or data
// root) itself, so the entry loses its cwd. A package-relative command keeps
// its authored spelling, because the launcher resolves it against the package
// root; the projected arguments become plain launcher arguments. Amp and Kiro
// use this plain form.
func BindManagedLauncher(entry, authored map[string]any, packageRoot, dataRoot string) error {
	return bindManagedLauncher(entry, authored, packageRoot, dataRoot, managedstdio.Arguments)
}

// BindEncodedManagedLauncher is BindManagedLauncher with the child command and
// arguments base64-encoded, for clients that may rewrite or reinterpret MCP
// arguments. Cursor and Zed use it. The launcher path and its package, data
// and cwd arguments stay plain absolute paths.
func BindEncodedManagedLauncher(entry, authored map[string]any, packageRoot, dataRoot string) error {
	return bindManagedLauncher(entry, authored, packageRoot, dataRoot, managedstdio.EncodedArguments)
}

type launcherArguments func(plugin, data, cwd string, anchor pathcontract.Anchor, command string, args []string) []string

func bindManagedLauncher(entry, authored map[string]any, packageRoot, dataRoot string, arguments launcherArguments) error {
	if !filepath.IsAbs(packageRoot) || !filepath.IsAbs(dataRoot) {
		return fmt.Errorf("stdio requires absolute package/data roots")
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
	args, err := ProjectedStdioArguments(entry)
	if err != nil {
		return err
	}
	command, _ := authored["command"].(string)
	if strings.HasPrefix(command, "${package.root}/") {
		command = "./" + strings.TrimPrefix(command, "${package.root}/")
	}
	entry["command"] = filepath.Join(packageRoot, filepath.FromSlash(managedstdio.RelativeDirectory), managedstdio.ExecutableName)
	entry["args"] = arguments(packageRoot, dataRoot, absoluteCWD, cwd.Anchor, command, args)
	delete(entry, "cwd")
	return nil
}

// ProjectedStdioArguments returns the string arguments of a projected stdio
// entry; an entry without args has none.
func ProjectedStdioArguments(entry map[string]any) ([]string, error) {
	raw, present := entry["args"]
	if !present {
		return nil, nil
	}
	array, ok := raw.([]any)
	if !ok {
		return nil, fmt.Errorf("projected stdio args must be an array")
	}
	result := make([]string, len(array))
	for i, value := range array {
		text, ok := value.(string)
		if !ok {
			return nil, fmt.Errorf("stdio args must contain strings")
		}
		result[i] = text
	}
	return result, nil
}
