package domain

import (
	"reflect"
	"strings"
	"testing"
)

// SettleInterruptedAttempt is the only place that turns what a killed run
// left on disk into ownership. Every branch here is a crash state: an object
// is adopted only with an exact planned match plus prior ownership or a
// recorded absence proof, and any state that needs a guess adopts nothing.
func TestSettleInterruptedAttemptBranches(t *testing.T) {
	skill := NativeObjectOwnership{ObjectID: "skill:guide", Kind: "skill_directory", LogicalName: "guide", ManagedDigest: "sha256:new-skill"}
	mcp := NativeObjectOwnership{ObjectID: "mcp:guide", Kind: "mcp_server", LogicalName: "guide", ManagedDigest: "sha256:new-mcp"}
	oldMCP := mcp
	oldMCP.ManagedDigest = "sha256:old-mcp"
	movedMCP := oldMCP
	movedMCP.Path = "/other/settings.json"
	pkg := NativeObjectOwnership{ObjectID: "package:guide", Kind: ManagedPackageDirectoryKind, ManagedDigest: "sha256:package"}
	plan := func(absent ...string) NativeAttemptPlan {
		return NativeAttemptPlan{Version: NativeAttemptPlanVersion, AttemptID: "op-1", InstallationID: "i", BindingID: "b", ClientID: "gemini", Scope: "user", Planned: []NativeObjectOwnership{skill, mcp}, AbsentBefore: absent}
	}
	disk := func(states map[string]NativeObjectPresence) func(NativeObjectOwnership) (NativeObjectPresence, error) {
		return func(object NativeObjectOwnership) (NativeObjectPresence, error) {
			if state, ok := states[object.ObjectID+"@"+object.ManagedDigest]; ok {
				return state, nil
			}
			if state, ok := states[object.ObjectID]; ok {
				return state, nil
			}
			return NativeObjectAbsent, nil
		}
	}
	for _, tc := range []struct {
		name     string
		plan     NativeAttemptPlan
		previous []NativeObjectOwnership
		disk     map[string]NativeObjectPresence
		want     []NativeObjectOwnership
		refusal  string
	}{
		{name: "killed before any native write", plan: plan(skill.ObjectID, mcp.ObjectID), previous: []NativeObjectOwnership{pkg}},
		{name: "roll forward after the skill swap, before the MCP write", plan: plan(skill.ObjectID, mcp.ObjectID), previous: []NativeObjectOwnership{pkg},
			disk: map[string]NativeObjectPresence{skill.ObjectID: NativeObjectExact}, want: []NativeObjectOwnership{skill}},
		{name: "roll forward after every write", plan: plan(skill.ObjectID, mcp.ObjectID), previous: []NativeObjectOwnership{pkg},
			disk: map[string]NativeObjectPresence{skill.ObjectID: NativeObjectExact, mcp.ObjectID: NativeObjectExact}, want: []NativeObjectOwnership{mcp, skill}},
		{name: "identical copy that existed before the attempt is not adopted", plan: plan(mcp.ObjectID), previous: []NativeObjectOwnership{pkg},
			disk: map[string]NativeObjectPresence{skill.ObjectID: NativeObjectExact}, refusal: "not proven absent"},
		{name: "foreign object at a planned location is not adopted", plan: plan(skill.ObjectID, mcp.ObjectID), previous: []NativeObjectOwnership{pkg},
			disk: map[string]NativeObjectPresence{mcp.ObjectID: NativeObjectDifferent}, refusal: "did not plan"},
		{name: "update not yet written keeps the recorded object", plan: plan(skill.ObjectID), previous: []NativeObjectOwnership{pkg, oldMCP},
			disk: map[string]NativeObjectPresence{mcp.ObjectID + "@" + mcp.ManagedDigest: NativeObjectDifferent, mcp.ObjectID + "@" + oldMCP.ManagedDigest: NativeObjectExact}, want: []NativeObjectOwnership{oldMCP}},
		{name: "update written replaces the recorded object", plan: plan(skill.ObjectID), previous: []NativeObjectOwnership{pkg, oldMCP},
			disk: map[string]NativeObjectPresence{mcp.ObjectID: NativeObjectExact}, want: []NativeObjectOwnership{mcp}},
		{name: "recorded object edited outside agentplugins", plan: plan(skill.ObjectID), previous: []NativeObjectOwnership{pkg, oldMCP},
			disk: map[string]NativeObjectPresence{mcp.ObjectID: NativeObjectDifferent}, refusal: "differs from both"},
		{name: "recorded and planned objects with one id at different locations", plan: plan(skill.ObjectID, mcp.ObjectID), previous: []NativeObjectOwnership{pkg, movedMCP},
			disk: map[string]NativeObjectPresence{mcp.ObjectID: NativeObjectExact}, refusal: "but planned as"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			owned, err := SettleInterruptedAttempt(tc.plan, tc.previous, disk(tc.disk))
			if tc.refusal != "" {
				if err == nil || !strings.Contains(err.Error(), tc.refusal) || owned != nil {
					t.Fatalf("guess was not refused with %q: %v %+v", tc.refusal, err, owned)
				}
				return
			}
			if err != nil || !reflect.DeepEqual(owned, tc.want) {
				t.Fatalf("owned = %+v, %v; want %+v", owned, err, tc.want)
			}
		})
	}
}

func TestNativeAttemptPlanValidateAndMatch(t *testing.T) {
	object := NativeObjectOwnership{ObjectID: "skill:guide", Kind: "skill_directory", ManagedDigest: "sha256:x"}
	valid := NativeAttemptPlan{Version: NativeAttemptPlanVersion, AttemptID: "op-1", InstallationID: "i", BindingID: "b", ClientID: "gemini", Scope: "user", Planned: []NativeObjectOwnership{object}, AbsentBefore: []string{"skill:guide"}}
	binding := ClientBinding{ClientBindingID: "b", ClientID: "gemini", Scope: "user", NativeActivationAttempt: "op-1"}
	if err := valid.Matches("i", binding); err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(*NativeAttemptPlan, *ClientBinding){
		"absence proof for an unplanned object": func(p *NativeAttemptPlan, _ *ClientBinding) { p.AbsentBefore = []string{"other"} },
		"package directory in the plan": func(p *NativeAttemptPlan, _ *ClientBinding) {
			p.Planned = []NativeObjectOwnership{{ObjectID: "pkg", Kind: ManagedPackageDirectoryKind, ManagedDigest: "sha256:p"}}
			p.AbsentBefore = nil
		},
		"unknown version":       func(p *NativeAttemptPlan, _ *ClientBinding) { p.Version = 2 },
		"another attempt":       func(_ *NativeAttemptPlan, b *ClientBinding) { b.NativeActivationAttempt = "op-2" },
		"another binding":       func(_ *NativeAttemptPlan, b *ClientBinding) { b.ClientBindingID = "c" },
		"selected intent owner": func(_ *NativeAttemptPlan, b *ClientBinding) { b.PendingNativeIntent = &PendingNativeIntent{} },
	} {
		plan, current := valid, binding
		plan.Planned = append([]NativeObjectOwnership(nil), valid.Planned...)
		mutate(&plan, &current)
		if err := plan.Matches("i", current); err == nil {
			t.Fatalf("%s: plan was accepted", name)
		}
	}
}
