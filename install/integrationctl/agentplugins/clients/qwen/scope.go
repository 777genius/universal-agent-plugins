package qwen

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/pathpolicy"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

const (
	// reloadAction is both the plan notice and the completed-activation step,
	// so an installation reports it once.
	reloadAction  = "restart Qwen Code, or run /mcp in a running session, to load the installed Skills and MCP servers"
	projectAction = "project Skills and MCP settings are written to .qwen in the selected project; " +
		"Qwen Code loads workspace settings only for trusted folders when folder trust is enabled"
	// Qwen Code 0.29.3 lists a new project MCP server as "Pending approval"
	// and stores the decision in its own home. Approval stays with the user.
	projectMCPApprovalAction = "approve the project MCP servers in Qwen Code: run `qwen mcp approve <name>` " +
		"in the project, or accept them in the next interactive session"
)

// NativeRegistry selects the workspace .qwen for Project scope and keeps the
// detected Qwen Code home for User scope.
func (*Adapter) NativeRegistry(in clients.PlanInput) (string, string) {
	if in.TargetContext.Scope == domain.ScopeProject {
		return filepath.Join(in.TargetContext.ProjectRoot, configDirName), in.Client.ExecutablePath
	}
	return in.Client.ConfigRoot, in.Client.ExecutablePath
}

func (*Adapter) ProjectTargetRoot(client domain.DetectedClient, mode domain.PackageMode, managedRoot string, target domain.TargetContext) (string, string, error) {
	if target.Scope != domain.ScopeProject {
		return "", "", fmt.Errorf("qwen project layout requires project scope")
	}
	if _, err := nativeRoot(client, target, ""); err != nil {
		return "", "", err
	}
	if err := pathpolicy.RequireContainedChild(target.ProjectRoot, managedRoot); err != nil {
		return "", "", fmt.Errorf("qwen managed package must stay in the selected project: %w", err)
	}
	return shared.ManagedTargetRoot(client, mode, managedRoot)
}

func (*Adapter) CheckPlanPrecondition(in clients.PlanInput, plan *domain.DeliveryPlan) error {
	_, err := nativeRoot(in.Client, in.TargetContext, plan.NativeRegistryRoot)
	return err
}

func (*Adapter) RefinePlan(_ context.Context, in clients.PlanInput, plan *domain.DeliveryPlan) error {
	root := in.Client.ConfigRoot
	if in.TargetContext.Scope == domain.ScopeProject {
		root = plan.NativeRegistryRoot
	}
	shared.PromoteNativeReady(plan, root, shared.OnlyNativeComponents(plan.Components))
	if in.TargetContext.Scope != domain.ScopeProject {
		plan.UserActions = shared.AppendUnique(plan.UserActions, reloadAction)
		return nil
	}
	plan.UserActions = shared.AppendUnique(plan.UserActions, projectAction)
	if shared.HasSupportedMCP(plan.Components) {
		plan.UserActions = shared.AppendUnique(plan.UserActions, projectMCPApprovalAction)
	}
	return nil
}

// nativeRoot derives the only native root a request may write: the detected
// Qwen Code home for User scope, <project>/.qwen for Project scope. A planned
// root that differs is refused rather than followed.
func nativeRoot(client domain.DetectedClient, target domain.TargetContext, planned string) (string, error) {
	validated, err := domain.NewTargetContext(target.Scope, target.ProjectRoot, target.UserConfigRoot)
	if err != nil {
		return "", err
	}
	if validated.Scope == domain.ScopeLocal {
		return "", fmt.Errorf("qwen code supports only user and project scope")
	}
	if validated.UserConfigRoot != "" && validated.UserConfigRoot != client.ConfigRoot {
		return "", fmt.Errorf("qwen detected user profile differs from the selected target context")
	}
	root := client.ConfigRoot
	if validated.Scope == domain.ScopeProject {
		root = filepath.Join(validated.ProjectRoot, configDirName)
	}
	if err := profileSpelling(root); err != nil {
		return "", err
	}
	if planned != "" && planned != root {
		return "", fmt.Errorf("qwen planned native root differs from the selected profile")
	}
	return root, nil
}

// planRoot validates a plan on its own, for stages that see no detected client.
func planRoot(plan domain.DeliveryPlan) (string, error) {
	if plan.ClientID != domain.ClientQwen {
		return "", fmt.Errorf("qwen plan belongs to another client")
	}
	if (plan.Scope == domain.ScopeProject) != (plan.TargetContext.Scope == domain.ScopeProject) {
		return "", fmt.Errorf("qwen plan scope differs from its target context")
	}
	if plan.NativeRegistryRoot == "" {
		return "", fmt.Errorf("qwen plan has no native root")
	}
	client := domain.DetectedClient{ConfigRoot: plan.NativeRegistryRoot}
	if plan.Scope == domain.ScopeProject {
		client.ConfigRoot = plan.TargetContext.UserConfigRoot
	}
	return nativeRoot(client, plan.TargetContext, plan.NativeRegistryRoot)
}

// componentLayout names the native files one scope owns. User scope keeps the
// managed package outside the Qwen Code home, so it binds the exact package
// path; Project scope keeps both inside the selected project.
func componentLayout(scope domain.InstallScope, root, packagePath string) shared.ProjectComponents {
	layout := shared.ProjectComponents{
		ProjectRoot: root, SkillsRoot: filepath.Join(root, "skills"), ManagedPackagePath: packagePath,
		ConfigPaths: nativeconfig.Paths{JSON: filepath.Join(root, "settings.json")},
		Codec:       nativeconfig.CodecQwen, SkillKind: userSkillKind, MCPKind: userMCPKind,
	}
	if scope == domain.ScopeProject {
		layout.ProjectRoot, layout.ManagedPackagePath = filepath.Dir(root), ""
		layout.SkillKind, layout.MCPKind = projectSkillKind, projectMCPKind
	}
	return layout
}
