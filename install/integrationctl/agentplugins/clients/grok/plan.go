package grok

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

var (
	_ clients.TargetLayout = (*Adapter)(nil)
	_ clients.PlanRefiner  = (*Adapter)(nil)
)

func (*Adapter) TargetRoot(client domain.DetectedClient, mode domain.PackageMode, managedRoot string) (string, string, error) {
	if mode != domain.PackageNative {
		return shared.ManagedTargetRoot(client, mode, managedRoot)
	}
	if strings.TrimSpace(client.ConfigRoot) == "" {
		return "", "", fmt.Errorf("grok config root is unavailable")
	}
	return client.ConfigRoot, filepath.Join(client.ConfigRoot, "plugins"), nil
}

func (adapter *Adapter) RefinePlan(_ context.Context, in clients.PlanInput, plan *domain.DeliveryPlan) error {
	*plan = plan.WithNativeProjectionRefresh(false)
	if plan.Scope == domain.ScopeProject || in.TargetContext.Scope == domain.ScopeProject || in.TargetContext.ProjectRoot != "" {
		if _, err := grokPlanRoot(in.Client, *plan); err != nil {
			return err
		}
		if plan.Status != domain.PlanUnsupported && shared.OnlyNativeComponents(plan.Components) {
			plan.Status = domain.PlanReady
			plan.Activation = domain.ActivationPrepared
			plan.Verification = domain.VerificationPackageValid
			plan.UserActions = shared.AppendUnique(plan.UserActions, projectPreparationAction(plan.Components))
		}
		return nil
	}
	// This only requests ordinary update staging. The lifecycle still verifies
	// the recorded managed digest before replacing any installed bytes.
	for _, object := range in.PreviousNativeObjects {
		if object.Kind == "managed_package_directory" && object.Path == plan.ActivePath {
			if adapter.RequiresProjectionRefresh(domain.ScopeUser, plan.ActivePath) {
				*plan = plan.WithNativeProjectionRefresh(true)
			}
		}
	}
	// Grok Build installs and lists a raw Skill wrapper in User scope without a
	// login, so its installation needs no authentication. Project Skills keep
	// their observation-based qualification in project_skill_observation.go.
	shared.QualifyRawSkillInstallationAuthentication(in.Envelope, plan)
	shared.PromoteNativeReady(plan, in.Client.ConfigRoot, shared.OnlyNativeComponents(plan.Components))
	if plan.Status == domain.PlanUnsupported {
		return nil
	}
	if in.Client.ExecutablePath == "" {
		plan.UserActions = shared.AppendUnique(plan.UserActions, "install Grok Build CLI to verify and manage this native plugin, then rerun agentplugins update")
	} else {
		plan.UserActions = shared.AppendUnique(plan.UserActions, "agentplugins will register and verify the plugin through Grok Build CLI; reload Grok Build to use it")
	}
	return nil
}
