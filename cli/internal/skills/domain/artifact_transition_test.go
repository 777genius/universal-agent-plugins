package domain

import (
	"reflect"
	"strings"
	"testing"
)

func TestArtifactRecoveryJournalDecisions(t *testing.T) {
	old := &ArtifactObject{FileID: "old", SHA256: strings.Repeat("a", 64)}
	next := &ArtifactObject{FileID: "new", SHA256: strings.Repeat("b", 64)}
	for _, pair := range []struct {
		name          string
		before, after *ArtifactObject
	}{
		{"create", nil, next}, {"replace", old, next}, {"remove", old, nil},
	} {
		t.Run(pair.name, func(t *testing.T) {
			entry := ArtifactTransition{Path: "commands/demo.md", RootID: "root", ParentID: "parent", Before: pair.before, After: pair.after}
			initial := ArtifactSlots{Active: pair.before, Stage: pair.after}
			forward, err := PlanArtifactRecovery(entry, initial, ArtifactForward)
			if err != nil || len(forward.Moves) == 0 {
				t.Fatalf("initial forward: %+v %v", forward, err)
			}
			// Reopen after every possible move, including the crash between backup
			// and publication. The immutable journal must recover the same initial
			// state rather than treating new output bytes as an ownership decision.
			for crash := 0; crash <= len(forward.Moves); crash++ {
				slots := applyTestArtifactMoves(t, initial, forward.Moves[:crash])
				rollback, err := PlanArtifactRecovery(entry, slots, ArtifactRollback)
				if err != nil || rollback.RemoveBackup {
					t.Fatalf("rollback at %d: %+v %v", crash, rollback, err)
				}
				for restart := 0; restart <= len(rollback.Moves); restart++ {
					partial := applyTestArtifactMoves(t, slots, rollback.Moves[:restart])
					resume, err := PlanArtifactRecovery(entry, partial, ArtifactRollback)
					if err != nil || !reflect.DeepEqual(applyTestArtifactMoves(t, partial, resume.Moves), initial) {
						t.Fatalf("rollback restart %d/%d: %+v %v", crash, restart, resume, err)
					}
				}
				resumed, err := PlanArtifactRecovery(entry, slots, ArtifactForward)
				want := ArtifactSlots{Active: pair.after, Backup: pair.before}
				if err != nil || !reflect.DeepEqual(applyTestArtifactMoves(t, slots, resumed.Moves), want) {
					t.Fatalf("forward restart at %d: %+v %v", crash, resumed, err)
				}
			}
			published := applyTestArtifactMoves(t, initial, forward.Moves)
			commit, err := PlanArtifactRecovery(entry, published, ArtifactCommit)
			if err != nil || len(commit.Moves) != 0 || commit.RemoveBackup != (pair.before != nil) {
				t.Fatalf("commit: %+v %v", commit, err)
			}
			published.Backup = nil
			commit, err = PlanArtifactRecovery(entry, published, ArtifactCommit)
			if err != nil || commit.RemoveBackup || len(commit.Moves) != 0 {
				t.Fatalf("commit cleanup restart: %+v %v", commit, err)
			}
		})
	}
}

func TestArtifactRecoveryRefusesUncertainObjects(t *testing.T) {
	old := &ArtifactObject{FileID: "old", SHA256: strings.Repeat("a", 64)}
	next := &ArtifactObject{FileID: "new", SHA256: strings.Repeat("b", 64)}
	foreign := &ArtifactObject{FileID: "foreign", SHA256: old.SHA256}
	edited := &ArtifactObject{FileID: old.FileID, SHA256: next.SHA256}
	entry := ArtifactTransition{Path: "commands/demo.md", RootID: "root", ParentID: "parent", Before: old, After: next}
	for _, tc := range []struct {
		name     string
		slots    ArtifactSlots
		decision ArtifactDecision
	}{
		{"foreign active", ArtifactSlots{Active: foreign, Stage: next}, ArtifactRollback},
		{"foreign backup", ArtifactSlots{Active: next, Backup: foreign}, ArtifactCommit},
		{"foreign stage", ArtifactSlots{Active: old, Stage: foreign}, ArtifactForward},
		{"edited backup", ArtifactSlots{Active: next, Backup: edited}, ArtifactRollback},
		{"lost stage", ArtifactSlots{Active: old}, ArtifactForward},
		{"lost backup", ArtifactSlots{Active: next}, ArtifactRollback},
		{"duplicate identity", ArtifactSlots{Active: next, Stage: next, Backup: old}, ArtifactRollback},
		{"uncommitted cleanup", ArtifactSlots{Stage: next, Backup: old}, ArtifactCommit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan, err := PlanArtifactRecovery(entry, tc.slots, tc.decision)
			if err == nil || len(plan.Moves) != 0 || plan.RemoveBackup {
				t.Fatalf("unsafe recovery plan: %+v %v", plan, err)
			}
		})
	}
}

func applyTestArtifactMoves(t *testing.T, state ArtifactSlots, moves []ArtifactMove) ArtifactSlots {
	t.Helper()
	slots := map[ArtifactSlot]**ArtifactObject{ArtifactActiveSlot: &state.Active, ArtifactStageSlot: &state.Stage, ArtifactBackupSlot: &state.Backup}
	for _, move := range moves {
		from, to := slots[move.From], slots[move.To]
		if from == nil || to == nil || *from == nil || *to != nil {
			t.Fatalf("nonexclusive move: %+v", move)
		}
		*to, *from = *from, nil
	}
	return state
}
