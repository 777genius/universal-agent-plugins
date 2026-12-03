package qwen

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// managedPackageKind belongs to the generic stager, which verifies it itself.
const managedPackageKind = "managed_package_directory"

// Project binds the selected stdio servers to the future package and data
// roots in the staged mcp.json, then records the exact native objects that
// activation will own. It writes nothing outside the staging tree.
func (*Adapter) Project(ctx context.Context, in clients.ProjectionInput) ([]domain.NativeObjectOwnership, error) {
	if err := shared.ProjectMCPServers(shared.MCPProjection{
		Root: in.StagingPath, Envelope: in.Envelope, Names: shared.SupportedMCPNames(in.Plan),
		Dialect: shared.MCPDialectKiro, PluginRoot: in.Plan.ActivePath, DataPath: in.PluginDataPath,
	}); err != nil {
		return nil, err
	}
	return nativeObjects(ctx, in.StagingPath, in.Envelope, in.Plan)
}

// ProjectActiveNative rebuilds the same ownership from a committed package.
func (*Adapter) ProjectActiveNative(ctx context.Context, root string, envelope domain.PackageEnvelope, plan domain.DeliveryPlan, _ string) ([]domain.NativeObjectOwnership, error) {
	if root != plan.ActivePath {
		return nil, fmt.Errorf("qwen active package differs from the recorded installation")
	}
	return nativeObjects(ctx, root, envelope, plan)
}

func nativeObjects(ctx context.Context, packageRoot string, envelope domain.PackageEnvelope, plan domain.DeliveryPlan) ([]domain.NativeObjectOwnership, error) {
	root, err := planRoot(plan)
	if err != nil {
		return nil, err
	}
	layout := componentLayout(plan.Scope, root, packageRoot)
	servers, err := projectedServers(packageRoot, shared.SupportedMCPNames(plan))
	if err != nil {
		return nil, err
	}
	objects := make([]domain.NativeObjectOwnership, 0, len(plan.Components))
	for _, component := range plan.Components {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if component.Support == domain.SupportUnsupported {
			continue
		}
		object, err := componentObject(layout, packageRoot, envelope, servers, component)
		if err != nil {
			return nil, err
		}
		objects = append(objects, object)
	}
	sort.Slice(objects, func(i, j int) bool { return objects[i].ObjectID < objects[j].ObjectID })
	return objects, layout.ValidateObjects(objects)
}

func componentObject(layout shared.ProjectComponents, packageRoot string, envelope domain.PackageEnvelope, servers map[string]nativeconfig.Server, component domain.ComponentDecision) (domain.NativeObjectOwnership, error) {
	switch component.Kind {
	case domain.ComponentSkill:
		skill, ok := envelope.Skills[component.Name]
		if !ok {
			return domain.NativeObjectOwnership{}, fmt.Errorf("planned Qwen Code skill %q is missing", component.Name)
		}
		relative := "skills/" + component.Name
		if skill.RelativePath != "" {
			relative = filepath.ToSlash(filepath.Dir(filepath.FromSlash(skill.RelativePath)))
		}
		return layout.SkillObject(component.Name, relative, packageRoot)
	case domain.ComponentMCPServer:
		server, ok := servers[component.Name]
		if !ok {
			return domain.NativeObjectOwnership{}, fmt.Errorf("planned Qwen Code MCP server %q is not selected", component.Name)
		}
		return layout.MCPObject(component.Name, server, layout.ConfigPaths.JSON)
	default:
		return domain.NativeObjectOwnership{}, fmt.Errorf("qwen code does not support component kind %q", component.Kind)
	}
}

// projectedServers decodes the named servers from one read of the package's
// projected mcp.json, so a mutation never mixes two revisions of that file.
// Its stdio values were expanded by Project and are never expanded again.
func projectedServers(packageRoot string, names []string) (map[string]nativeconfig.Server, error) {
	servers := make(map[string]nativeconfig.Server, len(names))
	if len(names) == 0 {
		return servers, nil
	}
	file, err := nativeconfig.New().ReadExactFile(filepath.Join(packageRoot, "mcp.json"))
	if err != nil {
		return nil, err
	}
	document, err := shared.DecodeStrictJSONObject(file.Body)
	if err != nil {
		return nil, fmt.Errorf("decode projected Qwen Code MCP selection: %w", err)
	}
	entries, ok := document["mcpServers"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("projected Qwen Code MCP selection has no mcpServers object")
	}
	for _, name := range names {
		entry, ok := entries[name].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("projected Qwen Code MCP server %q is missing", name)
		}
		server, err := nativeServer(entry)
		if err != nil {
			return nil, fmt.Errorf("projected Qwen Code MCP server %q: %w", name, err)
		}
		servers[name] = server
	}
	return servers, nil
}

func nativeServer(entry map[string]any) (nativeconfig.Server, error) {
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
		server.StdioValuesResolved, server.CWDResolved = true, true
	case "streamable-http", "sse":
		server.Type, server.RemoteTransport = "remote", transport
	default:
		return server, fmt.Errorf("unsupported transport %q", transport)
	}
	return server, nil
}

func mcpServerNames(objects []domain.NativeObjectOwnership, kind string) []string {
	names := []string{}
	for _, object := range objects {
		if object.Kind == kind {
			names = append(names, object.LogicalName)
		}
	}
	return names
}

// ownedObjects drops the generic package directory; every other kind must
// belong to the selected layout, which ValidateObjects then enforces.
func ownedObjects(objects []domain.NativeObjectOwnership) []domain.NativeObjectOwnership {
	owned := make([]domain.NativeObjectOwnership, 0, len(objects))
	for _, object := range objects {
		if object.Kind != managedPackageKind {
			owned = append(owned, object)
		}
	}
	return owned
}

func (*Adapter) UsesNativeRegistryExecutable() bool { return false }

// InspectNativeRegistry reports whether the selected Skill directories and
// MCP entries are free, exactly owned by this binding, or taken by someone
// else. It reads files only and never starts Qwen Code.
func (*Adapter) InspectNativeRegistry(ctx context.Context, env clients.Env, client domain.DetectedClient, plan domain.DeliveryPlan, managed *domain.ClientBinding) (clients.RegistryFinding, error) {
	if err := ctx.Err(); err != nil {
		return clients.RegistryIndeterminate, err
	}
	if plan.NativeRegistryRoot == "" {
		return clients.RegistryIndeterminate, fmt.Errorf("qwen plan has no native root")
	}
	if (plan.Scope == domain.ScopeProject) != (plan.TargetContext.Scope == domain.ScopeProject) {
		return clients.RegistryIndeterminate, fmt.Errorf("qwen plan scope differs from its target context")
	}
	root, err := nativeRoot(client, plan.TargetContext, plan.NativeRegistryRoot)
	if err != nil {
		return clients.RegistryIndeterminate, err
	}
	if managed != nil {
		if managed.NativeProfileRoot != "" && managed.NativeProfileRoot != root {
			return clients.RegistryIndeterminate, fmt.Errorf("qwen recorded native root differs from the selected profile")
		}
		selected := *managed
		selected.NativeObjects = ownedObjects(managed.NativeObjects)
		managed = &selected
	}
	return componentLayout(plan.Scope, root, plan.ActivePath).Inspect(plan.Components, managed, env.NativeConfig)
}

// VerifierAvailable reports that owned files can be checked without Qwen Code.
func (*Adapter) VerifierAvailable(_ domain.DetectedClient, plan domain.DeliveryPlan, _ string) bool {
	return plan.NativeRegistryRoot != "" && len(plan.Components) > 0
}
