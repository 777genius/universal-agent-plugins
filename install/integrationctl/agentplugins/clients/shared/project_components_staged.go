package shared

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// StagedObject builds the ownership receipt of one selected Skill or MCP
// server from a staged or active package. MCP servers are read back from the
// MCPDialectKiro selection that ProjectMCPServers wrote into packageRoot.
func (layout ProjectComponents) StagedObject(component domain.ComponentDecision, envelope domain.PackageEnvelope, packageRoot string) (domain.NativeObjectOwnership, error) {
	switch component.Kind {
	case domain.ComponentSkill:
		skill, ok := envelope.Skills[component.Name]
		if !ok {
			return domain.NativeObjectOwnership{}, fmt.Errorf("selected skill %q is missing from the verified package", component.Name)
		}
		relative := "skills/" + component.Name
		if skill.RelativePath != "" {
			relative = filepath.ToSlash(filepath.Dir(filepath.FromSlash(skill.RelativePath)))
		}
		return layout.SkillObject(component.Name, relative, packageRoot)
	case domain.ComponentMCPServer:
		server, err := StagedSelectionServer(packageRoot, component.Name)
		if err != nil {
			return domain.NativeObjectOwnership{}, err
		}
		return layout.MCPObject(component.Name, server, layout.ConfigPaths.JSON)
	default:
		return domain.NativeObjectOwnership{}, fmt.Errorf("component %q is neither a Skill nor an MCP server", component.Name)
	}
}

// StagedSelectionServer reads one server back from the MCPDialectKiro document
// in root. Its values were expanded when that document was projected, so the
// server is marked resolved and never expanded again. Remote entries keep
// their authored transport for the codec to accept or refuse.
func StagedSelectionServer(root, name string) (nativeconfig.Server, error) {
	rules, err := MCPDialectKiro.rules()
	if err != nil {
		return nativeconfig.Server{}, err
	}
	body, err := os.ReadFile(filepath.Join(root, rules.file))
	if err != nil {
		return nativeconfig.Server{}, fmt.Errorf("read staged MCP selection: %w", err)
	}
	document, err := DecodeStrictJSONObject(body)
	if err != nil {
		return nativeconfig.Server{}, err
	}
	servers, ok := document["mcpServers"].(map[string]any)
	if !ok {
		return nativeconfig.Server{}, fmt.Errorf("staged MCP selection is missing mcpServers")
	}
	entry, ok := servers[name].(map[string]any)
	if !ok {
		return nativeconfig.Server{}, fmt.Errorf("MCP server %q is absent from the staged selection", name)
	}
	encoded, err := json.Marshal(entry)
	if err != nil {
		return nativeconfig.Server{}, err
	}
	var server nativeconfig.Server
	if err := json.Unmarshal(encoded, &server); err != nil {
		return nativeconfig.Server{}, err
	}
	switch kind, _ := entry["type"].(string); kind {
	case "stdio":
	case "streamable-http", "sse":
		server.Type, server.RemoteTransport = "remote", kind
	default:
		return nativeconfig.Server{}, fmt.Errorf("MCP server %q has an unsupported staged transport", name)
	}
	server.StdioValuesResolved, server.CWDResolved = true, true
	return server, nil
}

// StagedSelectionServers reads every owned MCP object of kind from the same
// staged selection, keyed by server name.
func StagedSelectionServers(root string, objects []domain.NativeObjectOwnership, kind string) (map[string]nativeconfig.Server, error) {
	servers := map[string]nativeconfig.Server{}
	for _, object := range objects {
		if object.Kind != kind {
			continue
		}
		server, err := StagedSelectionServer(root, object.LogicalName)
		if err != nil {
			return nil, err
		}
		servers[object.LogicalName] = server
	}
	return servers, nil
}
