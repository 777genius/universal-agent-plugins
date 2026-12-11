package planner

import (
	"maps"
	"slices"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

func managedPolicyPlan(scope domain.InstallScope) domain.DeliveryPlan {
	return domain.DeliveryPlan{Scope: scope, DeclaredName: "docs", Components: []domain.ComponentDecision{
		{Kind: domain.ComponentMCPServer, Name: "docs", Support: domain.SupportNative},
		{Kind: domain.ComponentMCPServer, Name: "search", Support: domain.SupportNative},
		{Kind: domain.ComponentSkill, Name: "review", Support: domain.SupportNative},
	}}
}

func newInstallation(domain.ComponentDecision) bool { return false }

func supportByName(plan domain.DeliveryPlan) map[string]domain.SupportLevel {
	support := map[string]domain.SupportLevel{}
	for _, component := range plan.Components {
		support[component.Name] = component.Support
	}
	return support
}

// Only a policy that was fully evaluated withholds a component, and only the
// components, kinds and scope it covers.
func TestApplyManagedPolicyWithholdsOnlyWhatThePolicyBlocks(t *testing.T) {
	plan := managedPolicyPlan(domain.ScopeUser)
	applyManagedPolicy(&plan, []domain.ManagedPolicyFinding{
		{Path: "/etc/x/settings.json", Setting: "mcp.allowed", Effect: domain.ManagedPolicyBlocks, Component: domain.ComponentMCPServer, Names: []string{"DOCS"}, Except: true, FoldCase: true, Message: "allowlist"},
		{Path: "/etc/x/settings.json", Setting: "skills", Effect: domain.ManagedPolicyBlocks, Component: domain.ComponentSkill, Scopes: []domain.InstallScope{domain.ScopeProject}, Message: "project only"},
		{Path: "/etc/x/settings.json", Setting: "skills.defaultDisabled", Effect: domain.ManagedPolicyNotEvaluated, Component: domain.ComponentSkill, Names: []string{"review"}, Message: "unknown"},
		// An unevaluated allowlist that names every server of the plan does
		// not concern it.
		{Path: "/etc/x/settings.json", Setting: "mcp.allowed", Effect: domain.ManagedPolicyNotEvaluated, Component: domain.ComponentMCPServer, Names: []string{"docs", "search"}, Except: true, Message: "named"},
	}, newInstallation)
	support := supportByName(plan)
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
	if len(plan.UserActions) != 1 || plan.UserActions[0] != "ask the administrator who manages /etc/x/settings.json to allow the withheld components, or install for another client" {
		t.Fatalf("user actions = %q", plan.UserActions)
	}
}

func TestApplyManagedPolicyIgnoresUnrelatedUnevaluatedPolicy(t *testing.T) {
	plan := managedPolicyPlan(domain.ScopeProject)
	plan.Components = plan.Components[2:]
	applyManagedPolicy(&plan, []domain.ManagedPolicyFinding{
		{Path: "/etc/x/requirements.toml", Effect: domain.ManagedPolicyNotEvaluated, Component: domain.ComponentMCPServer, Message: "servers"},
		{Path: "/etc/x/requirements.toml", Effect: domain.ManagedPolicyNotEvaluated, Scopes: []domain.InstallScope{domain.ScopeUser}, Message: "user plugins"},
		{Path: "/etc/x/settings.json", Effect: domain.ManagedPolicyNotEvaluated, Component: domain.ComponentSkill, Names: []string{"other"}, Message: "another skill"},
	}, newInstallation)
	if len(plan.Diagnostics) != 0 || len(plan.Warnings) != 0 || plan.Components[0].Support == domain.SupportUnsupported {
		t.Fatalf("plan = %+v", plan)
	}
}

// A policy whose remedy is not the administrator's permission names its own.
func TestApplyManagedPolicyUsesTheFindingsAction(t *testing.T) {
	plan := managedPolicyPlan(domain.ScopeUser)
	applyManagedPolicy(&plan, []domain.ManagedPolicyFinding{
		{Path: "/etc/x/settings.json", Setting: "mcpServers", Effect: domain.ManagedPolicyBlocks, Component: domain.ComponentMCPServer, Names: []string{"docs"}, Action: "use the server the administrator defines"},
	}, newInstallation)
	if !slices.Equal(plan.UserActions, []string{"use the server the administrator defines"}) {
		t.Fatalf("user actions = %q", plan.UserActions)
	}
}

// Updating or repairing an existing binding must not drop what is already
// installed because of a policy read from outside, but must not add a
// blocked component the new revision introduces either. A binding that
// records only its package cannot tell them apart, so it only warns.
func TestApplyManagedPolicyOnAnExistingBinding(t *testing.T) {
	blockAllServers := []domain.ManagedPolicyFinding{
		{Path: "/etc/x/managed-mcp.json", Effect: domain.ManagedPolicyBlocks, Component: domain.ComponentMCPServer, Message: "exclusive"},
	}
	cases := []struct {
		name     string
		previous []domain.NativeObjectOwnership
		want     map[string]domain.SupportLevel
	}{
		{
			name: "per-component records keep what was installed and withhold what is new",
			previous: []domain.NativeObjectOwnership{
				{Kind: "example_mcp_server", LogicalName: "docs"},
				{Kind: "example_skill_directory", LogicalName: "review"},
				{Kind: domain.ManagedPackageDirectoryKind, LogicalName: "search"},
			},
			want: map[string]domain.SupportLevel{"docs": domain.SupportNative, "search": domain.SupportUnsupported, "review": domain.SupportNative},
		},
		{
			name:     "a package record named like a component proves nothing",
			previous: []domain.NativeObjectOwnership{{Kind: "example_plugin_cache", LogicalName: "docs"}},
			want:     map[string]domain.SupportLevel{"docs": domain.SupportNative, "search": domain.SupportNative, "review": domain.SupportNative},
		},
		{
			name: "no records",
			want: map[string]domain.SupportLevel{"docs": domain.SupportNative, "search": domain.SupportNative, "review": domain.SupportNative},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			plan := managedPolicyPlan(domain.ScopeUser)
			installed := installedBefore(domain.PlanRequest{PreviousBindingRecorded: true, PreviousNativeObjects: tc.previous}, plan)
			applyManagedPolicy(&plan, blockAllServers, installed)
			if got := supportByName(plan); !maps.Equal(got, tc.want) {
				t.Fatalf("support = %v, want %v", got, tc.want)
			}
			if len(plan.Diagnostics) != 1 || plan.Diagnostics[0].Code != ManagedPolicyBlocksComponent {
				t.Fatalf("diagnostics = %+v", plan.Diagnostics)
			}
		})
	}
}
