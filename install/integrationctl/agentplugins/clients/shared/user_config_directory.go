package shared

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/pathpolicy"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// UserConfigDirectory is the whole install contract of a client that reads
// User Skills from <root>/skills/<name> and its MCP servers from one config
// file in the same directory, and has no Project scope (Goose, Continue). An
// adapter embeds it, names its own ID and supplies only detection; every
// receipt stays inside the selected directory and foreign settings are kept.
type UserConfigDirectory struct {
	Client     domain.ClientID
	SkillKind  string
	MCPKind    string
	ConfigFile string
	Codec      nativeconfig.Codec
	Text       UserConfigDirectoryText
	// Preflight optionally refuses an activation before anything is staged,
	// for example while the client has not created its config file yet.
	Preflight func(layout ProjectComponents, plan domain.DeliveryPlan) error
}

// UserConfigDirectoryText is the client's wording. Name, lowercased, also
// starts every error, so a failure names the client it came from.
type UserConfigDirectoryText struct {
	Name              string
	Unsupported       string
	PlanAction        string
	UnavailableAction string
	RepairAction      string
	RetryAction       string
	CompletedAction   string
	RemovalNotice     string
	RemovedAction     string
}

const managedPackageDirectoryKind = "managed_package_directory"

var (
	_ clients.ProfileResolver         = (*UserConfigDirectory)(nil)
	_ clients.ProfileBindingValidator = (*UserConfigDirectory)(nil)
	_ clients.PlanQualifier           = (*UserConfigDirectory)(nil)
	_ clients.PlanRefiner             = (*UserConfigDirectory)(nil)
	_ clients.Projector               = (*UserConfigDirectory)(nil)
	_ clients.ActiveNativeProjector   = (*UserConfigDirectory)(nil)
	_ clients.ReadOnlyVerifier        = (*UserConfigDirectory)(nil)
)

func (dir *UserConfigDirectory) fail(message string) error {
	return errors.New(strings.ToLower(dir.Text.Name) + " " + message)
}

// CleanUserConfigRoot accepts only a clean absolute directory below the
// filesystem root, spelled without padding or control characters.
func CleanUserConfigRoot(path string) bool {
	return path != "" && filepath.IsAbs(path) && filepath.Clean(path) == path &&
		filepath.Dir(path) != path && strings.TrimSpace(path) == path &&
		utf8.ValidString(path) && strings.IndexFunc(path, unicode.IsControl) < 0
}

func (dir *UserConfigDirectory) ResolveProfileRoot(root string) (string, error) {
	if !CleanUserConfigRoot(root) {
		return "", dir.fail("profile root is not a clean absolute directory")
	}
	canonical, err := clients.CanonicalDirectory(root, os.Lstat, filepath.EvalSymlinks)
	if err != nil {
		return "", err
	}
	if !CleanUserConfigRoot(canonical) {
		return "", dir.fail("canonical profile root is invalid")
	}
	return canonical, nil
}

// ValidateBindingProfile refuses a recorded binding that names another client,
// another config directory, a Project scope or a path the client would not read.
func (dir *UserConfigDirectory) ValidateBindingProfile(root string, binding domain.ClientBinding) error {
	if binding.ClientID != string(dir.Client) || domain.InstallScope(binding.Scope) != domain.ScopeUser {
		return dir.fail("binding has a different client or scope")
	}
	selected, err := dir.ResolveProfileRoot(root)
	if err != nil {
		return err
	}
	if selected != root || binding.NativeProfileRoot != root {
		return dir.fail("binding has no exact native profile proof")
	}
	for _, item := range binding.NativeObjects {
		var expected string
		switch item.Kind {
		case managedPackageDirectoryKind:
			continue
		case dir.SkillKind:
			if err := pathpolicy.ValidateLeafID(item.LogicalName); err != nil {
				return err
			}
			expected = filepath.Join(root, "skills", item.LogicalName)
		case dir.MCPKind:
			expected = filepath.Join(root, dir.ConfigFile)
		default:
			return dir.fail("binding contains foreign native ownership")
		}
		if item.Path != expected {
			return dir.fail("binding owns a path outside the selected config directory")
		}
	}
	return nil
}

func nativeComponent(component domain.ComponentDecision) bool {
	return (component.Kind == domain.ComponentSkill || component.Kind == domain.ComponentMCPServer) &&
		component.Support != domain.SupportUnsupported
}

// QualifyPlan refuses a package whose other components would silently be
// dropped; transports the client cannot load arrive here unsupported.
func (dir *UserConfigDirectory) QualifyPlan(_ clients.PlanInput, plan *domain.DeliveryPlan) error {
	if plan.Status == domain.PlanUnsupported {
		return nil
	}
	for _, component := range plan.Components {
		if !nativeComponent(component) {
			plan.Status = domain.PlanUnsupported
			plan.Warnings = AppendUnique(plan.Warnings, dir.Text.Unsupported)
			return nil
		}
	}
	return nil
}

func (dir *UserConfigDirectory) RefinePlan(ctx context.Context, _ clients.PlanInput, plan *domain.DeliveryPlan) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if plan.Status == domain.PlanUnsupported {
		return nil
	}
	if !CleanUserConfigRoot(plan.NativeRegistryRoot) {
		return dir.fail("config directory is unavailable")
	}
	PromoteNativeReady(plan, plan.NativeRegistryRoot, OnlyNativeComponents(plan.Components))
	plan.Activation = domain.ActivationPrepared
	plan.UserActions = AppendUnique(plan.UserActions, dir.Text.PlanAction)
	return nil
}

// Layout is the selected config directory: Skills in skills/<name>, MCP
// servers in the config file. managedPackage is the staged or active package.
func (dir *UserConfigDirectory) Layout(plan domain.DeliveryPlan, managedPackage string) (ProjectComponents, error) {
	root := plan.NativeRegistryRoot
	if !CleanUserConfigRoot(root) {
		return ProjectComponents{}, dir.fail("config directory must be canonical and absolute")
	}
	if plan.Scope != domain.ScopeUser {
		return ProjectComponents{}, dir.fail("supports User installation only")
	}
	if plan.TargetContext.UserConfigRoot != "" && plan.TargetContext.UserConfigRoot != root {
		return ProjectComponents{}, dir.fail("User profile authority differs")
	}
	return ProjectComponents{
		ProjectRoot: root, SkillsRoot: filepath.Join(root, "skills"),
		ManagedPackagePath: managedPackage,
		ConfigPaths:        nativeconfig.Paths{JSON: filepath.Join(root, dir.ConfigFile)},
		Codec:              dir.Codec,
		SkillKind:          dir.SkillKind, MCPKind: dir.MCPKind,
	}, nil
}

func (dir *UserConfigDirectory) buildObjects(ctx context.Context, packageRoot string, envelope domain.PackageEnvelope, plan domain.DeliveryPlan) ([]domain.NativeObjectOwnership, error) {
	layout, err := dir.Layout(plan, packageRoot)
	if err != nil {
		return nil, err
	}
	objects := make([]domain.NativeObjectOwnership, 0, len(plan.Components))
	for _, component := range plan.Components {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if component.Support == domain.SupportUnsupported {
			return nil, dir.fail("package contains an unsupported component")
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

func (dir *UserConfigDirectory) Project(ctx context.Context, in clients.ProjectionInput) ([]domain.NativeObjectOwnership, error) {
	if err := ProjectMCPServers(MCPProjection{
		Root: in.StagingPath, Envelope: in.Envelope,
		Names:   SupportedMCPNames(in.Plan),
		Dialect: MCPDialectKiro, PluginRoot: in.Plan.ActivePath,
		DataPath: in.PluginDataPath,
	}); err != nil {
		return nil, err
	}
	return dir.buildObjects(ctx, in.StagingPath, in.Envelope, in.Plan)
}

func (dir *UserConfigDirectory) ProjectActiveNative(ctx context.Context, root string, envelope domain.PackageEnvelope, plan domain.DeliveryPlan, _ string) ([]domain.NativeObjectOwnership, error) {
	if root != plan.ActivePath {
		return nil, dir.fail("active package differs from the recorded installation")
	}
	return dir.buildObjects(ctx, root, envelope, plan)
}

func (*UserConfigDirectory) VerifierAvailable(_ domain.DetectedClient, plan domain.DeliveryPlan, _ string) bool {
	return plan.NativeRegistryRoot != "" && len(plan.Components) > 0
}

// ownedObjects keeps the Skill and MCP receipts; the managed package
// directory belongs to the installer, anything else is refused.
func (dir *UserConfigDirectory) ownedObjects(objects []domain.NativeObjectOwnership) ([]domain.NativeObjectOwnership, error) {
	result := make([]domain.NativeObjectOwnership, 0, len(objects))
	for _, object := range objects {
		switch object.Kind {
		case managedPackageDirectoryKind:
		case dir.SkillKind, dir.MCPKind:
			result = append(result, object)
		default:
			return nil, dir.fail("refused foreign native ownership type")
		}
	}
	return result, nil
}
