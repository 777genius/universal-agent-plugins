package domain

import "fmt"

// ArtifactObject identifies one original file independent of its current slot.
// The effect adapter must observe the actual object through held roots.
type ArtifactObject struct {
	FileID string `json:"file_id"`
	SHA256 string `json:"sha256"`
}

// ArtifactTransition is the immutable part of a prepared journal entry. Before
// and After are the original active and staged objects respectively, not facts
// learned after an effect. ParentID binds all active-slot observations.
type ArtifactTransition struct {
	Path     string          `json:"path"`
	RootID   string          `json:"root_id"`
	ParentID string          `json:"parent_id"`
	Before   *ArtifactObject `json:"before"`
	After    *ArtifactObject `json:"after"`
}

type ArtifactSlots struct {
	Active *ArtifactObject
	Stage  *ArtifactObject
	Backup *ArtifactObject
}

type ArtifactSlot string

const (
	ArtifactActiveSlot ArtifactSlot = "active"
	ArtifactStageSlot  ArtifactSlot = "stage"
	ArtifactBackupSlot ArtifactSlot = "backup"
)

type ArtifactDecision string

const (
	ArtifactForward  ArtifactDecision = "forward"
	ArtifactRollback ArtifactDecision = "rollback"
	ArtifactCommit   ArtifactDecision = "commit"
	ArtifactDiscard  ArtifactDecision = "discard"
)

// ArtifactMove is an exclusive move of a verified original object into an
// observed absent slot. It never authorizes overwriting another object.
type ArtifactMove struct {
	From ArtifactSlot
	To   ArtifactSlot
}

// ArtifactRecoveryPlan contains only effects justified by the original journal
// facts. Cleanup is permitted only after a separately durable commit decision.
type ArtifactRecoveryPlan struct {
	Moves        []ArtifactMove
	RemoveBackup bool
	RemoveStage  bool
}

func (entry ArtifactTransition) Validate() error {
	path, err := CanonicalArtifactPath(entry.Path)
	if err != nil || path != entry.Path || len(path) > maxArtifactReceiptPath || !artifactIdentity(entry.RootID) || !artifactIdentity(entry.ParentID) {
		return fmt.Errorf("invalid artifact transition destination")
	}
	if entry.Before == nil && entry.After == nil || entry.Before != nil && entry.After != nil && entry.Before.FileID == entry.After.FileID {
		return fmt.Errorf("artifact transition lacks distinct original objects")
	}
	for _, object := range []*ArtifactObject{entry.Before, entry.After} {
		if object == nil {
			continue
		}
		facts := ArtifactFacts{Path: entry.Path, RootID: entry.RootID, ParentID: entry.ParentID, FileID: object.FileID, SHA256: object.SHA256}
		if err := validateArtifactFacts(path, &facts); err != nil {
			return err
		}
	}
	return nil
}

// PlanArtifactRecovery accepts only states reachable by exclusive moves of the
// original objects. A missing observation is not permission to infer absence;
// callers must refuse read errors and namespace drift before calling this.
// The journal decision, not active file contents, selects rollback or commit.
func PlanArtifactRecovery(entry ArtifactTransition, slots ArtifactSlots, decision ArtifactDecision) (ArtifactRecoveryPlan, error) {
	if err := entry.Validate(); err != nil {
		return ArtifactRecoveryPlan{}, err
	}
	initial := sameArtifactSlots(slots, ArtifactSlots{Active: entry.Before, Stage: entry.After})
	backed := entry.Before != nil && sameArtifactSlots(slots, ArtifactSlots{Stage: entry.After, Backup: entry.Before})
	published := sameArtifactSlots(slots, ArtifactSlots{Active: entry.After, Backup: entry.Before})
	cleaned := sameArtifactSlots(slots, ArtifactSlots{Active: entry.After})
	switch decision {
	case ArtifactForward:
		switch {
		case published:
			return ArtifactRecoveryPlan{}, nil
		case initial:
			return forwardArtifactMoves(entry, false), nil
		case backed:
			return forwardArtifactMoves(entry, true), nil
		}
	case ArtifactRollback:
		switch {
		case initial:
			return ArtifactRecoveryPlan{}, nil
		case published:
			return rollbackArtifactMoves(entry, true), nil
		case backed:
			return rollbackArtifactMoves(entry, false), nil
		}
	case ArtifactCommit:
		if published || cleaned {
			return ArtifactRecoveryPlan{RemoveBackup: slots.Backup != nil}, nil
		}
	case ArtifactDiscard:
		if initial || sameArtifactSlots(slots, ArtifactSlots{Active: entry.Before}) {
			return ArtifactRecoveryPlan{RemoveStage: slots.Stage != nil}, nil
		}
	}
	return ArtifactRecoveryPlan{}, fmt.Errorf("artifact %q has an uncertain %s transition; retain journal and all objects", entry.Path, decision)
}

func forwardArtifactMoves(entry ArtifactTransition, alreadyBacked bool) ArtifactRecoveryPlan {
	var plan ArtifactRecoveryPlan
	if entry.Before != nil && !alreadyBacked {
		plan.Moves = append(plan.Moves, ArtifactMove{From: ArtifactActiveSlot, To: ArtifactBackupSlot})
	}
	if entry.After != nil {
		plan.Moves = append(plan.Moves, ArtifactMove{From: ArtifactStageSlot, To: ArtifactActiveSlot})
	}
	return plan
}

func rollbackArtifactMoves(entry ArtifactTransition, alreadyPublished bool) ArtifactRecoveryPlan {
	var plan ArtifactRecoveryPlan
	if entry.After != nil && alreadyPublished {
		plan.Moves = append(plan.Moves, ArtifactMove{From: ArtifactActiveSlot, To: ArtifactStageSlot})
	}
	if entry.Before != nil {
		plan.Moves = append(plan.Moves, ArtifactMove{From: ArtifactBackupSlot, To: ArtifactActiveSlot})
	}
	return plan
}

func sameArtifactSlots(a, b ArtifactSlots) bool {
	return sameArtifactObject(a.Active, b.Active) && sameArtifactObject(a.Stage, b.Stage) && sameArtifactObject(a.Backup, b.Backup)
}

func sameArtifactObject(a, b *ArtifactObject) bool {
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}
