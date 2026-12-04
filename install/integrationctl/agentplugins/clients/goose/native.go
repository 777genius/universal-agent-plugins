package goose

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

const (
	skillKind  = "goose_user_skill"
	mcpKind    = "goose_user_mcp"
	configFile = "config.yaml"
)

var (
	_ clients.Projector             = (*Adapter)(nil)
	_ clients.ActiveNativeProjector = (*Adapter)(nil)
	_ clients.ReadOnlyVerifier      = (*Adapter)(nil)
)

// components is the selected config directory: Skills in skills/<name>,
// extensions in config.yaml. managedPackage is the staged or active package.
func components(plan domain.DeliveryPlan, managedPackage string) (shared.ProjectComponents, error) {
	root := plan.NativeRegistryRoot
	if !cleanRoot(root) {
		return shared.ProjectComponents{}, fmt.Errorf("goose config directory must be canonical and absolute")
	}
	if plan.Scope != domain.ScopeUser {
		return shared.ProjectComponents{}, fmt.Errorf("goose supports User installation only")
	}
	if plan.TargetContext.UserConfigRoot != "" && plan.TargetContext.UserConfigRoot != root {
		return shared.ProjectComponents{}, fmt.Errorf("goose User profile authority differs")
	}
	return shared.ProjectComponents{
		ProjectRoot: root, SkillsRoot: filepath.Join(root, "skills"),
		ManagedPackagePath: managedPackage,
		ConfigPaths:        nativeconfig.Paths{JSON: filepath.Join(root, configFile)},
		Codec:              nativeconfig.CodecGoose,
		SkillKind:          skillKind, MCPKind: mcpKind,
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
			return nil, fmt.Errorf("goose package contains an unsupported component")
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

func (*Adapter) Project(ctx context.Context, in clients.ProjectionInput) ([]domain.NativeObjectOwnership, error) {
	if err := shared.ProjectMCPServers(shared.MCPProjection{
		Root: in.StagingPath, Envelope: in.Envelope,
		Names:   shared.SupportedMCPNames(in.Plan),
		Dialect: shared.MCPDialectKiro, PluginRoot: in.Plan.ActivePath,
		DataPath: in.PluginDataPath,
	}); err != nil {
		return nil, err
	}
	return buildObjects(ctx, in.StagingPath, in.Envelope, in.Plan)
}

func (*Adapter) ProjectActiveNative(ctx context.Context, root string, envelope domain.PackageEnvelope, plan domain.DeliveryPlan, _ string) ([]domain.NativeObjectOwnership, error) {
	if root != plan.ActivePath {
		return nil, fmt.Errorf("goose active package differs from the recorded installation")
	}
	return buildObjects(ctx, root, envelope, plan)
}

func (*Adapter) VerifierAvailable(_ domain.DetectedClient, plan domain.DeliveryPlan, _ string) bool {
	return plan.NativeRegistryRoot != "" && len(plan.Components) > 0
}

// ownedObjects keeps the Skill and extension receipts; the managed package
// directory belongs to the installer, anything else is refused.
func ownedObjects(objects []domain.NativeObjectOwnership) ([]domain.NativeObjectOwnership, error) {
	result := make([]domain.NativeObjectOwnership, 0, len(objects))
	for _, object := range objects {
		switch object.Kind {
		case "managed_package_directory":
		case skillKind, mcpKind:
			result = append(result, object)
		default:
			return nil, fmt.Errorf("goose refused foreign native ownership type")
		}
	}
	return result, nil
}
