package zed

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/managedstdio"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/pathcontract"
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
// directory, and Zed runs the command through the user's shell from the project
// root, so the launcher sets the package's cwd. The child command and arguments
// travel base64-encoded, so no shell's quoting rules can change them.
func bindStdioLauncher(in clients.ProjectionInput) error {
	path := filepath.Join(in.StagingPath, stagedSelectionFile)
	var document map[string]any
	for _, name := range shared.SupportedMCPNames(in.Plan) {
		source := in.Envelope.MCP.Servers[name]
		if source.Type != "stdio" {
			continue
		}
		if document == nil {
			body, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("read staged Zed MCP selection: %w", err)
			}
			if document, err = shared.DecodeStrictJSONObject(body); err != nil {
				return err
			}
		}
		server, err := shared.StagedSelectionServer(in.StagingPath, name)
		if err != nil {
			return err
		}
		rawCWD, _ := source.Decoded["cwd"].(string)
		cwd, err := pathcontract.ExpandCWD(rawCWD, in.Plan.ActivePath, in.PluginDataPath)
		if err != nil {
			return err
		}
		command, _ := source.Decoded["command"].(string)
		servers, _ := document["mcpServers"].(map[string]any)
		entry, ok := servers[name].(map[string]any)
		if command == "" || !ok || server.CWD == "" {
			return fmt.Errorf("zed selected stdio projection is incomplete")
		}
		entry["command"] = filepath.Join(in.Plan.ActivePath, filepath.FromSlash(managedstdio.RelativeDirectory), managedstdio.ExecutableName)
		entry["args"] = managedstdio.EncodedArguments(in.Plan.ActivePath, in.PluginDataPath, server.CWD, cwd.Anchor, command, server.Args)
		delete(entry, "cwd")
	}
	if document == nil {
		return nil
	}
	return shared.WriteJSON(path, document)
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
