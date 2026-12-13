package zed

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"sort"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

const (
	mcpKind      = "zed_user_mcp"
	settingsFile = "settings.json"
	// stagedSelectionFile is the MCPDialectKiro selection in the package.
	stagedSelectionFile = "mcp.json"
	// managedPackageKind belongs to the generic stager, which verifies it itself.
	managedPackageKind = "managed_package_directory"
)

var (
	_ clients.Projector             = (*Adapter)(nil)
	_ clients.ActiveNativeProjector = (*Adapter)(nil)
	_ clients.ReadOnlyVerifier      = (*Adapter)(nil)
)

// components is the selected config directory's settings.json, with no Skill
// root: the layout refuses every Skill. managedPackage is the staged or active
// package, which lives outside the Zed config directory.
func components(plan domain.DeliveryPlan, managedPackage string) (shared.ProjectComponents, error) {
	root := plan.NativeRegistryRoot
	if !cleanRoot(root) {
		return shared.ProjectComponents{}, fmt.Errorf("zed config directory must be canonical and absolute")
	}
	if plan.Scope != domain.ScopeUser || plan.TargetContext.Scope == domain.ScopeProject {
		return shared.ProjectComponents{}, fmt.Errorf("zed supports User installation only")
	}
	if plan.TargetContext.UserConfigRoot != "" && plan.TargetContext.UserConfigRoot != root {
		return shared.ProjectComponents{}, fmt.Errorf("zed User profile authority differs")
	}
	return shared.ProjectComponents{
		ProjectRoot: root, ManagedPackagePath: managedPackage,
		ConfigPaths: nativeconfig.Paths{JSON: filepath.Join(root, settingsFile)},
		Codec:       nativeconfig.CodecZed, MCPKind: mcpKind,
	}, nil
}

func buildObjects(ctx context.Context, packageRoot string, envelope domain.PackageEnvelope, plan domain.DeliveryPlan) ([]domain.NativeObjectOwnership, error) {
	layout, err := components(plan, packageRoot)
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
		if component.Kind != domain.ComponentMCPServer {
			return nil, fmt.Errorf("zed takes only MCP servers, not %s %q", component.Kind, component.Name)
		}
		object, err := layout.StagedObject(component, envelope, packageRoot)
		if err != nil {
			return nil, err
		}
		objects = append(objects, object)
	}
	sort.Slice(objects, func(i, j int) bool { return objects[i].ObjectID < objects[j].ObjectID })
	return objects, layout.ValidateObjects(objects)
}

// Project writes the selected servers into the staged mcp.json selection,
// bound to the future package and data roots, and returns the exact
// context_servers entries activation will own. Nothing outside staging changes.
func (*Adapter) Project(ctx context.Context, in clients.ProjectionInput) ([]domain.NativeObjectOwnership, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := shared.DeliverManagedStdio(in.DeliverLauncher(), in.StagingPath, in.Envelope, in.Plan); err != nil {
		return nil, err
	}
	if err := shared.ProjectMCPServers(shared.MCPProjection{
		Root: in.StagingPath, Envelope: in.Envelope,
		Names:   shared.SupportedMCPNames(in.Plan),
		Dialect: shared.MCPDialectKiro, PluginRoot: in.Plan.ActivePath,
		DataPath: in.PluginDataPath,
	}); err != nil {
		return nil, err
	}
	if err := bindStdioLauncher(in); err != nil {
		return nil, err
	}
	return buildObjects(ctx, in.StagingPath, in.Envelope, in.Plan)
}

// bindStdioLauncher points every selected stdio server of the staged selection
// at the managed launcher. Zed's context_servers entry has no working
// directory, so the launcher sets the package's cwd. Zed 1.31.0 runs the
// command through the user's shell, quoting the command and each argument for
// that shell's kind without variable substitution (ShellBuilder literal_args).
// The launcher path and its plain root arguments rely on that quoting; the
// child command and arguments travel base64-encoded, so no difference between
// the quoting rules of sh, fish, nu, PowerShell or cmd can change them.
func bindStdioLauncher(in clients.ProjectionInput) error {
	names := shared.SupportedMCPNames(in.Plan)
	if !slices.ContainsFunc(names, func(name string) bool { return in.Envelope.MCP.Servers[name].Type == "stdio" }) {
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
			return fmt.Errorf("projected Zed MCP server %q is missing", name)
		}
		if err := shared.BindEncodedManagedLauncher(entry, source.Decoded, in.Plan.ActivePath, in.PluginDataPath); err != nil {
			return fmt.Errorf("zed stdio MCP server %s: %w", name, err)
		}
	}
	return shared.WriteJSON(filepath.Join(in.StagingPath, stagedSelectionFile), document)
}

func (*Adapter) ProjectActiveNative(ctx context.Context, root string, envelope domain.PackageEnvelope, plan domain.DeliveryPlan, _ string) ([]domain.NativeObjectOwnership, error) {
	if root != plan.ActivePath {
		return nil, fmt.Errorf("zed active package differs from the recorded installation")
	}
	return buildObjects(ctx, root, envelope, plan)
}

// VerifierAvailable reports that owned entries can be checked without Zed.
func (*Adapter) VerifierAvailable(_ domain.DetectedClient, plan domain.DeliveryPlan, _ string) bool {
	return plan.NativeRegistryRoot != "" && len(plan.Components) > 0
}

// ownedObjects keeps the context_servers receipts; the managed package
// directory belongs to the installer, anything else is refused.
func ownedObjects(objects []domain.NativeObjectOwnership) ([]domain.NativeObjectOwnership, error) {
	result := make([]domain.NativeObjectOwnership, 0, len(objects))
	for _, object := range objects {
		switch object.Kind {
		case managedPackageKind:
		case mcpKind:
			result = append(result, object)
		default:
			return nil, fmt.Errorf("zed refused foreign native ownership type")
		}
	}
	return result, nil
}
