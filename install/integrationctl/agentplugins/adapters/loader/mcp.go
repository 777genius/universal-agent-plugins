package loader

import (
	"encoding/json"
	"fmt"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/conformance"
	"path/filepath"
	"sort"
	"strings"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/pathcontract"
)

func (loader Loader) loadMCP(filename, pluginSchema string) (domain.MCPComponent, []domain.Diagnostic) {
	body, exists, err := readRegularFile(filename)
	if !exists {
		return domain.MCPComponent{}, nil
	} // Preserve AUD-009 installer disposition.
	if err != nil {
		return domain.MCPComponent{Present: true, Raw: append(json.RawMessage(nil), body...), Servers: map[string]domain.MCPServer{}, InvalidServer: map[string]domain.Diagnostic{}}, []domain.Diagnostic{mcpDiagnostic("mcp_read_failed", "read root mcp.json", err)}
	}
	component, diagnostics := (conformance.InstallerDecoder{Registry: loader.Registry}).MCP(body, pluginSchema, func(config map[string]any) (*domain.StdioRequirement, error) {
		return validateStdioServer(filepath.Dir(filename), config)
	})
	return rejectUnusableServerNames(component, diagnostics)
}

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

func validateStdioServer(root string, config map[string]any) (*domain.StdioRequirement, error) {
	return conformance.ParseStdio(config, func(command string) (string, error) {
		relative, err := bundledCommandPath(command)
		if err != nil {
			return "", err
		}
		observed := pathcontract.Resolve(root, relative)
		if observed.State == pathcontract.Invalid {
			return "", observed.Err
		}
		return relative, nil
	}, func(value string) error {
		parsed, err := pathcontract.ParseCWD(value)
		if err != nil {
			return err
		}
		if parsed.Anchor == pathcontract.Data {
			return nil
		}
		observed := pathcontract.Resolve(root, parsed.Relative)
		if observed.State == pathcontract.Invalid {
			return observed.Err
		}
		return nil
	})
}
func bundledCommandPath(command string) (string, error) { return pathcontract.ParseCommand(command) }
func validateCWD(value string) error                    { _, err := pathcontract.ParseCWD(value); return err }

func (loader Loader) loadOpenAIMCP(path string, declared bool) (domain.MCPComponent, []domain.Diagnostic) {
	body, exists, err := readRegularFile(path)
	component := domain.MCPComponent{
		Present: exists, Raw: append(json.RawMessage(nil), body...),
		Servers: map[string]domain.MCPServer{}, InvalidServer: map[string]domain.Diagnostic{},
	}
	if !exists {
		if declared {
			return component, []domain.Diagnostic{openAIMCPDiagnostic("mcp_manifest_missing", "official manifest declares .mcp.json but the file is missing", nil)}
		}
		return component, nil
	}
	if err != nil {
		return component, []domain.Diagnostic{openAIMCPDiagnostic("mcp_read_failed", "read root .mcp.json", err)}
	}
	if !declared {
		return component, []domain.Diagnostic{{
			Severity: domain.SeverityWarning, Boundary: domain.BoundaryMCP,
			Code: "undeclared_mcp_manifest_ignored", Path: ".mcp.json",
			Message: "root .mcp.json is ignored because .codex-plugin/plugin.json does not declare mcpServers",
		}}
	}
	rawFields, _, err := decodeJSONObject(body)
	if err != nil {
		return component, []domain.Diagnostic{openAIMCPDiagnostic("mcp_malformed", "parse root .mcp.json", err)}
	}
	serverDocuments := rawFields
	for _, wrapper := range []string{"mcp_servers", "mcpServers"} {
		if wrapped, ok := rawFields[wrapper]; ok {
			if len(rawFields) != 1 {
				return component, []domain.Diagnostic{openAIMCPDiagnostic("mcp_servers_invalid", "wrapped .mcp.json cannot contain sibling fields", nil)}
			}
			if err := decodeRawJSONObject(wrapped, &serverDocuments); err != nil || serverDocuments == nil {
				return component, []domain.Diagnostic{openAIMCPDiagnostic("mcp_servers_invalid", wrapper+" must be an object", err)}
			}
			break
		}
	}
	component.Enabled = true
	names := make([]string, 0, len(serverDocuments))
	for name := range serverDocuments {
		names = append(names, name)
	}
	sort.Strings(names)
	var diagnostics []domain.Diagnostic
	for _, name := range names {
		raw := serverDocuments[name]
		var config map[string]any
		if err := decodeJSON(raw, &config); err != nil || config == nil {
			diagnostic := invalidOfficialMCP(name, "server config must be an object")
			component.InvalidServer[name] = diagnostic
			diagnostics = append(diagnostics, diagnostic)
			continue
		}
		typeName, valid := officialMCPType(config)
		if !valid {
			diagnostic := invalidOfficialMCP(name, "server requires a command for stdio or a URL for http/sse")
			component.InvalidServer[name] = diagnostic
			diagnostics = append(diagnostics, diagnostic)
			continue
		}
		component.Servers[name] = domain.MCPServer{Name: name, Type: typeName, Raw: append(json.RawMessage(nil), raw...), Decoded: config}
	}
	return rejectUnusableServerNames(component, diagnostics)
}

func openAIMCPDiagnostic(code, message string, cause error) domain.Diagnostic {
	if cause != nil {
		message += ": " + cause.Error()
	}
	return domain.Diagnostic{Severity: domain.SeverityError, Boundary: domain.BoundaryMCP, Code: code, Path: ".mcp.json", Message: message}
}

func officialMCPType(config map[string]any) (string, bool) {
	typeName, _ := config["type"].(string)
	switch strings.ToLower(strings.TrimSpace(typeName)) {
	case "stdio":
		_, ok := config["command"].(string)
		return "stdio", ok
	case "http", "streamable-http":
		_, ok := config["url"].(string)
		return "streamable-http", ok
	case "sse":
		_, ok := config["url"].(string)
		return "sse", ok
	case "":
		if _, ok := config["command"].(string); ok {
			return "stdio", true
		}
		if _, ok := config["url"].(string); ok {
			return "streamable-http", true
		}
	}
	return "", false
}

func invalidOfficialMCP(name, message string) domain.Diagnostic {
	return domain.Diagnostic{
		Severity: domain.SeverityError, Boundary: domain.BoundaryMCPServer,
		Code: "mcp_server_invalid", Path: ".mcp.json", Item: name,
		Message: fmt.Sprintf("MCP server %q was skipped because %s", name, message),
	}
}

func mcpDiagnostic(code, message string, cause error) domain.Diagnostic {
	if cause != nil {
		message += ": " + cause.Error()
	}
	return domain.Diagnostic{
		Severity: domain.SeverityError,
		Boundary: domain.BoundaryMCP,
		Code:     code,
		Path:     "mcp.json",
		Message:  message,
	}
}
