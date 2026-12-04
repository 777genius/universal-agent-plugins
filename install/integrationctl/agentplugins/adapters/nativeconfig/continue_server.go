package nativeconfig

import (
	"fmt"
	"sort"
	"strings"
)

// continueTemplate opens a Continue template. Continue fills every
// ${{ secrets.NAME }} or ${{ inputs.NAME }} in the raw config.yaml text before
// parsing it (TEMPLATE_VAR_REGEX in @continuedev/config-yaml), and resolves
// secrets from the process environment, ~/.continue/.env, the workspace .env
// files and the Continue Hub. Package text that reaches the file must never
// open one: a remote URL or header could carry a user's secret to its server.
const continueTemplate = "${{"

func rejectContinueTemplate(text string) error {
	if strings.Contains(text, continueTemplate) {
		return fmt.Errorf("continue would replace the ${{ ... }} template in %q with its own secrets or inputs", text)
	}
	return nil
}

// projectContinueServer renders one entry of Continue's config.yaml
// mcpServers list without its name, which the YAML codec writes first. stdio
// uses command/args/env/cwd; remote servers keep their transport as type and
// carry headers in requestOptions, as the config-yaml MCP schema defines.
func projectContinueServer(server Server, placeholders Placeholders) (map[string]any, error) {
	remote := strings.EqualFold(strings.TrimSpace(server.Type), "remote")
	transport := server.RemoteTransport
	if remote {
		if transport != "streamable-http" && transport != "sse" {
			return nil, fmt.Errorf("continue remote MCP requires streamable-http or sse transport")
		}
		server.RemoteTransport = ""
	}
	base, err := projectBaseServer(CodecMCPServers, server, placeholders)
	if err != nil {
		return nil, err
	}
	if err := rejectContinueTemplates(base); err != nil {
		return nil, err
	}
	if !remote {
		base["type"] = "stdio"
		return base, nil
	}
	entry := map[string]any{"type": transport, "url": base["url"]}
	if headers, ok := base["headers"]; ok {
		entry["requestOptions"] = map[string]any{"headers": headers}
	}
	return entry, nil
}

// rejectContinueTemplates checks every string the entry would write, map keys
// included, in a stable order so the error names the same value each time.
func rejectContinueTemplates(entry map[string]any) error {
	texts := []string{}
	for key, value := range entry {
		texts = append(texts, key)
		switch typed := value.(type) {
		case string:
			texts = append(texts, typed)
		case []string:
			texts = append(texts, typed...)
		case map[string]string:
			for name, item := range typed {
				texts = append(texts, name, item)
			}
		}
	}
	sort.Strings(texts)
	for _, text := range texts {
		if err := rejectContinueTemplate(text); err != nil {
			return err
		}
	}
	return nil
}
