package planner

import "github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"

// Codes for a client's administrator policy, read during detection. The
// first is a component's reason and a plan warning, the second only a plan
// warning: a policy the installer cannot evaluate never withholds anything.
const (
	ManagedPolicyBlocksComponent = "managed_policy_blocks_component"
	ManagedPolicyNotEvaluated    = "managed_policy_not_evaluated"
)

// applyManagedPolicy withholds every component the client's administrator
// policy keeps from loading, so a new installation does not write something
// the client silently ignores, and names each policy it applied or could not
// evaluate. A plan left with nothing to deliver is then rejected by the
// generic component verdict. An update or repair of an existing binding only
// warns: policy read from outside never removes what is already installed.
func applyManagedPolicy(plan *domain.DeliveryPlan, findings []domain.ManagedPolicyFinding, withhold bool) {
	for _, finding := range findings {
		switch finding.Effect {
		case domain.ManagedPolicyBlocks:
			applyBlockingPolicy(plan, finding, withhold)
		case domain.ManagedPolicyNotEvaluated:
			if managedPolicyConcernsPlan(*plan, finding) {
				addManagedPolicyDiagnostic(plan, finding, ManagedPolicyNotEvaluated)
			}
		}
	}
}

// applyBlockingPolicy withholds (or, for an existing binding, only reports)
// the components one blocking finding keeps from loading.
func applyBlockingPolicy(plan *domain.DeliveryPlan, finding domain.ManagedPolicyFinding, withhold bool) {
	blocked := false
	for index := range plan.Components {
		component := &plan.Components[index]
		if component.Support == domain.SupportUnsupported || !finding.Blocks(plan.Scope, component.Kind, component.Name) {
			continue
		}
		if withhold {
			component.Support, component.Reason = domain.SupportUnsupported, ManagedPolicyBlocksComponent
		}
		blocked = true
	}
	if !blocked {
		return
	}
	addManagedPolicyDiagnostic(plan, finding, ManagedPolicyBlocksComponent)
	if withhold {
		plan.UserActions = appendUnique(plan.UserActions, "ask the administrator who manages "+finding.Path+" to allow the withheld components, or install for another client")
	}
}

func managedPolicyConcernsPlan(plan domain.DeliveryPlan, finding domain.ManagedPolicyFinding) bool {
	if !finding.AppliesTo(plan.Scope, "") {
		return false
	}
	if finding.Component == "" {
		return true
	}
	for _, component := range plan.Components {
		if component.Kind == finding.Component && component.Support != domain.SupportUnsupported {
			return true
		}
	}
	return false
}

func addManagedPolicyDiagnostic(plan *domain.DeliveryPlan, finding domain.ManagedPolicyFinding, code string) {
	boundary := domain.BoundaryPlugin
	switch finding.Component {
	case domain.ComponentMCPServer:
		boundary = domain.BoundaryMCPServer
	case domain.ComponentSkill:
		boundary = domain.BoundarySkill
	}
	plan.Diagnostics = append(plan.Diagnostics, domain.Diagnostic{
		Severity: domain.SeverityWarning, Boundary: boundary, Code: code,
		Path: finding.Path, Item: finding.Setting, Message: finding.Message + " (" + finding.Path + ")",
	})
	plan.Warnings = appendUnique(plan.Warnings, code)
}
