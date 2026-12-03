package planner

import (
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

func managedPolicyPlan(scope domain.InstallScope) domain.DeliveryPlan {
	return domain.DeliveryPlan{Scope: scope, Components: []domain.ComponentDecision{
		{Kind: domain.ComponentMCPServer, Name: "docs", Support: domain.SupportNative},
		{Kind: domain.ComponentMCPServer, Name: "search", Support: domain.SupportNative},
		{Kind: domain.ComponentSkill, Name: "review", Support: domain.SupportNative},
	}}
}

// Only a policy that was fully evaluated withholds a component, and only the
// components, kinds and scope it covers.
func TestApplyManagedPolicyWithholdsOnlyWhatThePolicyBlocks(t *testing.T) {
	plan := managedPolicyPlan(domain.ScopeUser)
	applyManagedPolicy(&plan, []domain.ManagedPolicyFinding{
		{Path: "/etc/x/settings.json", Setting: "mcp.allowed", Effect: domain.ManagedPolicyBlocks, Component: domain.ComponentMCPServer, Names: []string{"docs"}, Except: true, Message: "allowlist"},
		{Path: "/etc/x/settings.json", Setting: "skills", Effect: domain.ManagedPolicyBlocks, Component: domain.ComponentSkill, Scopes: []domain.InstallScope{domain.ScopeProject}, Message: "project only"},
		{Path: "/etc/x/settings.json", Setting: "admin", Effect: domain.ManagedPolicyNotEvaluated, Component: domain.ComponentSkill, Message: "unknown"},
	}, true)
	support := map[string]domain.SupportLevel{}
	for _, component := range plan.Components {
		support[component.Name] = component.Support
	}
	if support["docs"] == domain.SupportUnsupported || support["search"] != domain.SupportUnsupported || support["review"] == domain.SupportUnsupported {
		t.Fatalf("components = %+v", plan.Components)
	}
	if plan.Components[1].Reason != ManagedPolicyBlocksComponent {
		t.Fatalf("reason = %q", plan.Components[1].Reason)
	}
	codes := map[string]int{}
	for _, diagnostic := range plan.Diagnostics {
		codes[diagnostic.Code]++
	}
	if codes[ManagedPolicyBlocksComponent] != 1 || codes[ManagedPolicyNotEvaluated] != 1 || len(plan.Warnings) != 2 {
		t.Fatalf("diagnostics = %+v, warnings = %q", plan.Diagnostics, plan.Warnings)
	}
}

func TestApplyManagedPolicyIgnoresUnrelatedUnevaluatedPolicy(t *testing.T) {
	plan := managedPolicyPlan(domain.ScopeProject)
	plan.Components = plan.Components[2:]
	applyManagedPolicy(&plan, []domain.ManagedPolicyFinding{
		{Path: "/etc/x/requirements.toml", Effect: domain.ManagedPolicyNotEvaluated, Component: domain.ComponentMCPServer, Message: "servers"},
		{Path: "/etc/x/requirements.toml", Effect: domain.ManagedPolicyNotEvaluated, Scopes: []domain.InstallScope{domain.ScopeUser}, Message: "user plugins"},
	}, true)
	if len(plan.Diagnostics) != 0 || len(plan.Warnings) != 0 || plan.Components[0].Support == domain.SupportUnsupported {
		t.Fatalf("plan = %+v", plan)
	}
}

// Updating or repairing an existing binding must not drop what is already
// installed because of a policy read from outside; it only warns.
func TestApplyManagedPolicyOnlyWarnsForAnExistingBinding(t *testing.T) {
	plan := managedPolicyPlan(domain.ScopeUser)
	applyManagedPolicy(&plan, []domain.ManagedPolicyFinding{
		{Path: "/etc/x/managed-mcp.json", Effect: domain.ManagedPolicyBlocks, Component: domain.ComponentMCPServer, Message: "exclusive"},
	}, false)
	for _, component := range plan.Components {
		if component.Support == domain.SupportUnsupported {
			t.Fatalf("component %s was withheld: %+v", component.Name, plan.Components)
		}
	}
	if len(plan.Diagnostics) != 1 || plan.Diagnostics[0].Code != ManagedPolicyBlocksComponent {
		t.Fatalf("diagnostics = %+v", plan.Diagnostics)
	}
}
