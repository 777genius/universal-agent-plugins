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
// policy keeps from loading, so an installation does not write something the
// client silently ignores, and names each policy it applied or could not
// evaluate. A plan left with nothing to deliver is then rejected by the
// generic component verdict. An update or repair never withholds a component
// the binding may already deliver: policy read from outside never removes
// what is installed, so for those it only warns.
func applyManagedPolicy(plan *domain.DeliveryPlan, findings []domain.ManagedPolicyFinding, installed func(domain.ComponentDecision) bool) {
	for _, finding := range findings {
		switch finding.Effect {
		case domain.ManagedPolicyBlocks:
			applyBlockingPolicy(plan, finding, installed)
		case domain.ManagedPolicyNotEvaluated:
			if managedPolicyConcernsPlan(*plan, finding) {
				addManagedPolicyDiagnostic(plan, finding, ManagedPolicyNotEvaluated)
			}
		}
	}
}

// applyBlockingPolicy withholds the components one blocking finding keeps
// from loading, and only reports those the binding may already deliver.
func applyBlockingPolicy(plan *domain.DeliveryPlan, finding domain.ManagedPolicyFinding, installed func(domain.ComponentDecision) bool) {
	blocked, withheld := false, false
	for index := range plan.Components {
		component := &plan.Components[index]
		if component.Support == domain.SupportUnsupported || !finding.Blocks(plan.Scope, component.Kind, component.Name) {
			continue
		}
		blocked = true
		if !installed(*component) {
			component.Support, component.Reason = domain.SupportUnsupported, ManagedPolicyBlocksComponent
			withheld = true
		}
	}
	if !blocked {
		return
	}
	addManagedPolicyDiagnostic(plan, finding, ManagedPolicyBlocksComponent)
	if withheld {
		action := finding.Action
		if action == "" {
			action = "ask the administrator who manages " + finding.Path + " to allow the withheld components, or install for another client"
		}
		plan.UserActions = appendUnique(plan.UserActions, action)
	}
}

// installedBefore reports which components an update or repair must keep
// even when a policy blocks them. A new installation keeps none. A binding
// that records its components by name, as native skill directories and MCP
// entries do, keeps the ones it records, so only a component the new revision
// adds is withheld. A binding that records only the package (a plugin
// directory or registration) cannot tell which components it delivers, so it
// keeps them all and only warns.
func installedBefore(request domain.PlanRequest, plan domain.DeliveryPlan) func(domain.ComponentDecision) bool {
	if !request.PreviousBindingRecorded {
		return func(domain.ComponentDecision) bool { return false }
	}
	recorded := map[string]bool{}
	for _, object := range request.PreviousNativeObjects {
		if object.Kind != domain.ManagedPackageDirectoryKind {
			recorded[object.LogicalName] = true
		}
	}
	// A package-level record carries the package name, which a component may
	// share, so only a record named after another component proves that the
	// binding records its components.
	byName := false
	for _, component := range plan.Components {
		if component.Name != "" && component.Name != plan.DeclaredName && recorded[component.Name] {
			byName = true
		}
	}
	return func(component domain.ComponentDecision) bool { return !byName || recorded[component.Name] }
}

// managedPolicyConcernsPlan reports whether an unevaluated finding names
// something this plan delivers: the package as a whole, or a component its
// names select.
func managedPolicyConcernsPlan(plan domain.DeliveryPlan, finding domain.ManagedPolicyFinding) bool {
	if !finding.AppliesTo(plan.Scope, "") {
		return false
	}
	if finding.Component == "" && len(finding.Names) == 0 && !finding.Except {
		return true
	}
	for _, component := range plan.Components {
		if component.Support != domain.SupportUnsupported && finding.Selects(plan.Scope, component.Kind, component.Name) {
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
