package filesystem

import (
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"

	"github.com/777genius/plugin-kit-ai/cli/internal/skills/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/atomicfile"
)

// The durable decision has already been published. Cleanup verifies the full
// batch before discarding any original, and accepts only the exact same
// journal objects or absence established by an earlier cleanup attempt.
func (owner *artifactStateOwner) cleanupArtifactStage(journal domain.ArtifactJournal, decision domain.ArtifactDecision) error {
	if err := owner.verifyAuthority(); err != nil {
		return err
	}
	if err := owner.verifyJournalMutationParents(journal); err != nil {
		return err
	}
	if _, err := auditArtifactJournal(owner.project, journal, decision, true); err != nil {
		return err
	}
	for _, entry := range journal.Entries {
		if err := owner.cleanupArtifactEntry(journal, entry, decision); err != nil {
			return err
		}
	}
	_, err := auditArtifactJournal(owner.project, journal, decision, true)
	return err
}

func (owner *artifactStateOwner) cleanupArtifactEntry(journal domain.ArtifactJournal, entry domain.ArtifactTransition, decision domain.ArtifactDecision) (resultErr error) {
	if err := owner.verifyAuthority(); err != nil {
		return err
	}
	view, err := openArtifactJournalView(owner.project, journal, entry)
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, view.close()) }()
	plan, err := domain.PlanArtifactRecovery(entry, view.slots(), decision)
	if err != nil {
		return err
	}
	switch {
	case plan.RemoveBackup:
		return removeObservedArtifact(view, view.backup)
	case plan.RemoveStage:
		return removeObservedArtifact(view, view.stage)
	default:
		return nil
	}
}

func removeObservedArtifact(view *artifactJournalView, observation *artifactObservation) error {
	if err := view.revalidate(); err != nil {
		return err
	}
	if observation.file == nil || observation.facts == nil {
		return fmt.Errorf("artifact cleanup lacks original object")
	}
	parent := observation.parent()
	// The stage must be a verified private directory, not a shared output
	// directory. Never delete an active slot or prune a foreign parent.
	info, err := parent.root.Stat(".")
	if err != nil {
		return err
	}
	if err := validateArtifactCleanupDirectory(info); err != nil {
		return err
	}
	if err := observation.revalidate(); err != nil {
		return err
	}
	if err := parent.root.Remove(observation.leaf); err != nil {
		return err
	}
	if _, err := parent.root.Lstat(observation.leaf); !os.IsNotExist(err) {
		return errors.Join(err, fmt.Errorf("artifact cleanup destination is not absent"))
	}
	return atomicfile.SyncRoot(parent.root)
}

// After all file slots have been cleaned, a durable marker permits removal
// of the now empty stage. A missing stage on recovery is admissible only at
// this point, and every active file must still match the settled decision.
func (owner *artifactStateOwner) retireArtifactStage(journal domain.ArtifactJournal, decision domain.ArtifactDecision) error {
	if err := owner.verifyAuthority(); err != nil {
		return err
	}
	for _, entry := range journal.Entries {
		if err := verifySettledArtifact(owner.project, entry, decision); err != nil {
			return err
		}
	}
	project := owner.project.directory
	info, err := project.root.Lstat(journal.StageName)
	if os.IsNotExist(err) {
		return owner.project.revalidate()
	}
	if err != nil {
		return err
	}
	stage, err := project.child(journal.StageName, info)
	if err != nil {
		return err
	}
	if err := errors.Join(verifyRetirableStage(stage, journal.StageID), stage.root.Close()); err != nil {
		return err
	}
	named, err := project.root.Lstat(journal.StageName)
	if err != nil || !sameArtifactDirectory(info, named) {
		return errors.Join(err, fmt.Errorf("artifact retirement stage changed"))
	}
	if err := owner.verifyAuthority(); err != nil {
		return err
	}
	// Remove, never RemoveAll: a new/unknown entry refuses retirement.
	if err := project.root.Remove(journal.StageName); err != nil {
		return err
	}
	return atomicfile.SyncRoot(project.root)
}

func verifyRetirableStage(stage heldArtifactDirectory, identity string) error {
	if stage.id != identity {
		return fmt.Errorf("artifact retirement stage identity differs")
	}
	if err := validateArtifactCleanupDirectory(stage.info); err != nil {
		return err
	}
	if err := stage.revalidateHeld(); err != nil {
		return err
	}
	file, err := stage.root.Open(".")
	if err != nil {
		return err
	}
	names, readErr := file.Readdirnames(1)
	if len(names) != 0 {
		readErr = fmt.Errorf("artifact retirement stage is not empty; preserve all entries")
	} else if errors.Is(readErr, os.ErrNotExist) {
		// A disappeared directory is not a verified empty directory.
		return errors.Join(readErr, file.Close())
	} else if errors.Is(readErr, io.EOF) {
		readErr = nil
	}
	return errors.Join(readErr, file.Close())
}

func verifySettledArtifact(project *heldArtifactProject, entry domain.ArtifactTransition, decision domain.ArtifactDecision) (resultErr error) {
	observation, err := observeArtifact(project, entry.Path)
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, observation.close()) }()
	expected := entry.After
	if decision == domain.ArtifactDiscard {
		expected = entry.Before
	}
	if observation.parent().id != entry.ParentID || !reflect.DeepEqual(expected, observedArtifactObject(observation)) {
		return fmt.Errorf("artifact %q changed after its durable decision", entry.Path)
	}
	return observation.revalidate()
}

func (owner *artifactStateOwner) retireArtifactDocuments() error {
	if len(owner.record.Garbage) == 0 {
		return nil
	}
	for _, ref := range owner.record.Garbage {
		if err := owner.verifyAuthority(); err != nil {
			return err
		}
		root := owner.state.directory.root
		if _, err := root.Lstat(ref.Name); os.IsNotExist(err) {
			continue
		} else if err != nil {
			return err
		}
		if _, err := readSealedArtifactDocument(root, ref, domain.MaxArtifactJournalBytes); err != nil {
			return err
		}
		if err := root.Remove(ref.Name); err != nil {
			return err
		}
		if err := atomicfile.SyncRoot(root); err != nil {
			return err
		}
	}
	next := owner.record
	next.Garbage = nil
	return owner.saveState(next)
}
