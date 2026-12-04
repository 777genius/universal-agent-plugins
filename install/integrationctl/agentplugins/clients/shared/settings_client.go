package shared

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/pathpolicy"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// SettingsClient is the shared body of a client that keeps owned Skill
// directories and owned MCP entries of one settings file per scope: User scope
// in its detected home, Project scope in a dot-directory of the project (Qwen
// Code, Amp). MCP entries are read back from the package's projected mcp.json.
// An adapter embeds it and adds only detection, projection and policy; the
// plan, inspection and lifecycle are this one implementation.
type SettingsClient struct {
	Client domain.ClientID
	// Name is the product name in messages; Tag starts error messages.
	Name, Tag string
	// ConfigDir is the Project dot-directory, such as ".qwen".
	ConfigDir string
	Codec     nativeconfig.Codec
	// Spelling refuses an ambiguous native root before it is used.
	Spelling func(root string) error
	// Kinds of the owned objects in each scope.
	UserSkillKind, UserMCPKind, ProjectSkillKind, ProjectMCPKind string
	// ReadsJSONC means the client reads settings.jsonc when settings.json is
	// absent, so receipts bind whichever of the two it reads.
	ReadsJSONC bool
	// ProjectSkills means Project scope owns Skill directories too.
	ProjectSkills bool
	// StdioViaLauncher means the client ignores a stdio cwd, so each stdio
	// entry must already start through the managed launcher.
	StdioViaLauncher bool
	// ReloadAction is both the User plan notice and the completed step.
	ReloadAction, ProjectAction, ProjectApprovalAction string
}

// NativeRegistry selects the Project dot-directory for Project scope and
// keeps the detected home for User scope.
func (c SettingsClient) NativeRegistry(in clients.PlanInput) (string, string) {
	if in.TargetContext.Scope == domain.ScopeProject {
		return filepath.Join(in.TargetContext.ProjectRoot, c.ConfigDir), in.Client.ExecutablePath
	}
	return in.Client.ConfigRoot, in.Client.ExecutablePath
}

func (c SettingsClient) ProjectTargetRoot(client domain.DetectedClient, mode domain.PackageMode, managedRoot string, target domain.TargetContext) (string, string, error) {
	if target.Scope != domain.ScopeProject {
		return "", "", fmt.Errorf("%s project layout requires project scope", c.Tag)
	}
	if _, err := c.NativeRoot(client, target, ""); err != nil {
		return "", "", err
	}
	if err := pathpolicy.RequireContainedChild(target.ProjectRoot, managedRoot); err != nil {
		return "", "", fmt.Errorf("%s managed package must stay in the selected project: %w", c.Tag, err)
	}
	return ManagedTargetRoot(client, mode, managedRoot)
}

func (c SettingsClient) CheckPlanPrecondition(in clients.PlanInput, plan *domain.DeliveryPlan) error {
	_, err := c.NativeRoot(in.Client, in.TargetContext, plan.NativeRegistryRoot)
	return err
}

func (c SettingsClient) RefinePlan(_ context.Context, in clients.PlanInput, plan *domain.DeliveryPlan) error {
	root := in.Client.ConfigRoot
	if in.TargetContext.Scope == domain.ScopeProject {
		root = plan.NativeRegistryRoot
	}
	PromoteNativeReady(plan, root, OnlyNativeComponents(plan.Components))
	if in.TargetContext.Scope != domain.ScopeProject {
		plan.UserActions = AppendUnique(plan.UserActions, c.ReloadAction)
		return nil
	}
	plan.UserActions = AppendUnique(plan.UserActions, c.ProjectAction)
	if HasSupportedMCP(plan.Components) {
		plan.UserActions = AppendUnique(plan.UserActions, c.ProjectApprovalAction)
	}
	return nil
}

// NativeRoot derives the only native root a request may write: the detected
// home for User scope, <project>/<ConfigDir> for Project scope. A planned root
// that differs is refused rather than followed.
func (c SettingsClient) NativeRoot(client domain.DetectedClient, target domain.TargetContext, planned string) (string, error) {
	validated, err := domain.NewTargetContext(target.Scope, target.ProjectRoot, target.UserConfigRoot)
	if err != nil {
		return "", err
	}
	if validated.Scope == domain.ScopeLocal {
		return "", fmt.Errorf("%s supports only user and project scope", c.Tag)
	}
	if validated.UserConfigRoot != "" && validated.UserConfigRoot != client.ConfigRoot {
		return "", fmt.Errorf("%s detected user profile differs from the selected target context", c.Tag)
	}
	root := client.ConfigRoot
	if validated.Scope == domain.ScopeProject {
		root = filepath.Join(validated.ProjectRoot, c.ConfigDir)
	}
	if err := c.Spelling(root); err != nil {
		return "", err
	}
	if planned != "" && planned != root {
		return "", fmt.Errorf("%s planned native root differs from the selected profile", c.Tag)
	}
	return root, nil
}

// PlanRoot validates a plan on its own, for stages that see no detected client.
func (c SettingsClient) PlanRoot(plan domain.DeliveryPlan) (string, error) {
	if plan.ClientID != c.Client {
		return "", fmt.Errorf("%s plan belongs to another client", c.Tag)
	}
	if (plan.Scope == domain.ScopeProject) != (plan.TargetContext.Scope == domain.ScopeProject) {
		return "", fmt.Errorf("%s plan scope differs from its target context", c.Tag)
	}
	if plan.NativeRegistryRoot == "" {
		return "", fmt.Errorf("%s plan has no native root", c.Tag)
	}
	client := domain.DetectedClient{ConfigRoot: plan.NativeRegistryRoot}
	if plan.Scope == domain.ScopeProject {
		client.ConfigRoot = plan.TargetContext.UserConfigRoot
	}
	return c.NativeRoot(client, plan.TargetContext, plan.NativeRegistryRoot)
}

// Layout names the native files one scope owns. User scope keeps the managed
// package outside the home, so it binds the exact package path; Project scope
// keeps both inside the selected project.
func (c SettingsClient) Layout(scope domain.InstallScope, root, packagePath string) ProjectComponents {
	layout := ProjectComponents{
		ProjectRoot: root, SkillsRoot: filepath.Join(root, "skills"), ManagedPackagePath: packagePath,
		ConfigPaths: nativeconfig.Paths{JSON: filepath.Join(root, "settings.json")},
		Codec:       c.Codec, SkillKind: c.UserSkillKind, MCPKind: c.UserMCPKind,
	}
	if c.ReadsJSONC {
		layout.ConfigPaths.JSONC = filepath.Join(root, "settings.jsonc")
	}
	if scope == domain.ScopeProject {
		layout.ProjectRoot, layout.ManagedPackagePath = filepath.Dir(root), ""
		layout.SkillKind, layout.MCPKind = c.ProjectSkillKind, c.ProjectMCPKind
	}
	return layout
}

// SettingsFile is the file an MCP receipt binds: settings.jsonc when the
// client reads it and it is the only one present, otherwise settings.json.
// The kernel refuses when both exist, and a selection that changes before
// activation fails its receipt check instead of writing.
func SettingsFile(layout ProjectComponents) string {
	if layout.ConfigPaths.JSONC == "" {
		return layout.ConfigPaths.JSON
	}
	if _, err := os.Lstat(layout.ConfigPaths.JSON); err != nil && os.IsNotExist(err) {
		if _, err := os.Lstat(layout.ConfigPaths.JSONC); err == nil {
			return layout.ConfigPaths.JSONC
		}
	}
	return layout.ConfigPaths.JSON
}
