package shared

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// managedPackageKind belongs to the generic stager, which verifies it itself.
const managedPackageKind = "managed_package_directory"

// ProjectActiveNative rebuilds the ownership Project recorded from a
// committed package.
func (c SettingsClient) ProjectActiveNative(ctx context.Context, root string, envelope domain.PackageEnvelope, plan domain.DeliveryPlan, _ string) ([]domain.NativeObjectOwnership, error) {
	if root != plan.ActivePath {
		return nil, fmt.Errorf("%s active package differs from the recorded installation", c.Tag)
	}
	return c.NativeObjects(ctx, root, envelope, plan)
}

// NativeObjects records the exact Skill directories and MCP entries that
// activation of this plan will own, from the projected package at packageRoot.
func (c SettingsClient) NativeObjects(ctx context.Context, packageRoot string, envelope domain.PackageEnvelope, plan domain.DeliveryPlan) ([]domain.NativeObjectOwnership, error) {
	root, err := c.PlanRoot(plan)
	if err != nil {
		return nil, err
	}
	layout := c.Layout(plan.Scope, root, packageRoot)
	servers, err := c.ProjectedServers(packageRoot, SupportedMCPNames(plan))
	if err != nil {
		return nil, err
	}
	settings := SettingsFile(layout)
	objects := make([]domain.NativeObjectOwnership, 0, len(plan.Components))
	for _, component := range plan.Components {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if component.Support == domain.SupportUnsupported {
			continue
		}
		if component.Kind == domain.ComponentSkill && plan.Scope == domain.ScopeProject && !c.ProjectSkills {
			return nil, fmt.Errorf("%s project skills are not supported", c.Tag)
		}
		object, err := c.componentObject(layout, packageRoot, settings, envelope, servers, component)
		if err != nil {
			return nil, err
		}
		objects = append(objects, object)
	}
	sort.Slice(objects, func(i, j int) bool { return objects[i].ObjectID < objects[j].ObjectID })
	return objects, layout.ValidateObjects(objects)
}

func (c SettingsClient) componentObject(layout ProjectComponents, packageRoot, settings string, envelope domain.PackageEnvelope, servers map[string]nativeconfig.Server, component domain.ComponentDecision) (domain.NativeObjectOwnership, error) {
	switch component.Kind {
	case domain.ComponentSkill:
		skill, ok := envelope.Skills[component.Name]
		if !ok {
			return domain.NativeObjectOwnership{}, fmt.Errorf("planned %s skill %q is missing", c.Name, component.Name)
		}
		relative := "skills/" + component.Name
		if skill.RelativePath != "" {
			relative = filepath.ToSlash(filepath.Dir(filepath.FromSlash(skill.RelativePath)))
		}
		return layout.SkillObject(component.Name, relative, packageRoot)
	case domain.ComponentMCPServer:
		server, ok := servers[component.Name]
		if !ok {
			return domain.NativeObjectOwnership{}, fmt.Errorf("planned %s MCP server %q is not selected", c.Name, component.Name)
		}
		return layout.MCPObject(component.Name, server, settings)
	default:
		return domain.NativeObjectOwnership{}, fmt.Errorf("%s does not support component kind %q", c.Tag, component.Kind)
	}
}

// ProjectedSelection reads the package's projected mcp.json once and returns
// the whole document and its server table.
func ProjectedSelection(packageRoot string) (map[string]any, map[string]any, error) {
	file, err := nativeconfig.New().ReadExactFile(filepath.Join(packageRoot, "mcp.json"))
	if err != nil {
		return nil, nil, err
	}
	document, err := DecodeStrictJSONObject(file.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("decode projected MCP selection: %w", err)
	}
	entries, ok := document["mcpServers"].(map[string]any)
	if !ok {
		return nil, nil, fmt.Errorf("projected MCP selection has no mcpServers object")
	}
	return document, entries, nil
}

// ProjectedServers decodes the named servers from one read of the package's
// projected mcp.json, so a mutation never mixes two revisions of that file.
// Its values were bound by Project and are never expanded again.
func (c SettingsClient) ProjectedServers(packageRoot string, names []string) (map[string]nativeconfig.Server, error) {
	servers := make(map[string]nativeconfig.Server, len(names))
	if len(names) == 0 {
		return servers, nil
	}
	_, entries, err := ProjectedSelection(packageRoot)
	if err != nil {
		return nil, err
	}
	for _, name := range names {
		entry, ok := entries[name].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("projected %s MCP server %q is missing", c.Name, name)
		}
		server, err := c.projectedServer(entry)
		if err != nil {
			return nil, fmt.Errorf("projected %s MCP server %q: %w", c.Name, name, err)
		}
		servers[name] = server
	}
	return servers, nil
}

func (c SettingsClient) projectedServer(entry map[string]any) (nativeconfig.Server, error) {
	transport, _ := entry["type"].(string)
	body, err := json.Marshal(entry)
	if err != nil {
		return nativeconfig.Server{}, err
	}
	var server nativeconfig.Server
	if err := json.Unmarshal(body, &server); err != nil {
		return server, err
	}
	switch transport {
	case "stdio":
		if c.StdioViaLauncher && server.CWD != "" {
			return server, fmt.Errorf("stdio entry is not bound to the managed launcher")
		}
		server.StdioValuesResolved, server.CWDResolved = true, true
	case "streamable-http", "sse":
		server.Type, server.RemoteTransport = "remote", transport
	default:
		return server, fmt.Errorf("unsupported transport %q", transport)
	}
	return server, nil
}

func componentNames(objects []domain.NativeObjectOwnership, kind string) []string {
	names := []string{}
	for _, object := range objects {
		if object.Kind == kind {
			names = append(names, object.LogicalName)
		}
	}
	return names
}

// ownedComponents drops the generic package directory; every other kind must
// belong to the selected layout, which ValidateObjects then enforces.
func ownedComponents(objects []domain.NativeObjectOwnership) []domain.NativeObjectOwnership {
	owned := make([]domain.NativeObjectOwnership, 0, len(objects))
	for _, object := range objects {
		if object.Kind != managedPackageKind {
			owned = append(owned, object)
		}
	}
	return owned
}

func (SettingsClient) UsesNativeRegistryExecutable() bool { return false }

// InspectNativeRegistry reports whether the selected Skill directories and
// MCP entries are free, exactly owned by this binding, or taken by someone
// else. It reads files only and never starts the client.
func (c SettingsClient) InspectNativeRegistry(ctx context.Context, env clients.Env, client domain.DetectedClient, plan domain.DeliveryPlan, managed *domain.ClientBinding) (clients.RegistryFinding, error) {
	if err := ctx.Err(); err != nil {
		return clients.RegistryIndeterminate, err
	}
	if plan.NativeRegistryRoot == "" {
		return clients.RegistryIndeterminate, fmt.Errorf("%s plan has no native root", c.Tag)
	}
	if (plan.Scope == domain.ScopeProject) != (plan.TargetContext.Scope == domain.ScopeProject) {
		return clients.RegistryIndeterminate, fmt.Errorf("%s plan scope differs from its target context", c.Tag)
	}
	root, err := c.NativeRoot(client, plan.TargetContext, plan.NativeRegistryRoot)
	if err != nil {
		return clients.RegistryIndeterminate, err
	}
	if managed != nil {
		if managed.NativeProfileRoot != "" && managed.NativeProfileRoot != root {
			return clients.RegistryIndeterminate, fmt.Errorf("%s recorded native root differs from the selected profile", c.Tag)
		}
		selected := *managed
		selected.NativeObjects = ownedComponents(managed.NativeObjects)
		managed = &selected
	}
	return c.Layout(plan.Scope, root, plan.ActivePath).Inspect(plan.Components, managed, env.NativeConfig)
}

// VerifierAvailable reports that owned files can be checked without the client.
func (SettingsClient) VerifierAvailable(_ domain.DetectedClient, plan domain.DeliveryPlan, _ string) bool {
	return plan.NativeRegistryRoot != "" && len(plan.Components) > 0
}
