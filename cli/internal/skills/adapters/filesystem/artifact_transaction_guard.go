package filesystem

import (
	"errors"
	"fmt"
	"os"

	"github.com/777genius/plugin-kit-ai/cli/internal/skills/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/atomicfile"
)

func validateArtifactBatchMutationParents(batch *observedArtifactBatch) error {
	byPath := make(map[string]*artifactObservation, len(batch.observations))
	for _, observation := range batch.observations {
		byPath[observation.path] = observation
	}
	for _, step := range batch.steps {
		if step.Mutation == domain.ArtifactUnchanged {
			continue
		}
		observation := byPath[step.Path]
		if observation == nil {
			return fmt.Errorf("artifact mutation lacks original observation")
		}
		if err := validateArtifactObservationMutation(observation); err != nil {
			return err
		}
	}
	return batch.revalidate()
}

func validateArtifactObservationMutation(observation *artifactObservation) error {
	if err := observation.revalidate(); err != nil {
		return err
	}
	for _, parent := range observation.parents {
		info, err := parent.root.Stat(".")
		if err != nil {
			return err
		}
		if err := validateArtifactMutationDirectory(info); err != nil {
			return err
		}
	}
	if observation.file != nil {
		info, err := observation.file.Stat()
		if err != nil {
			return err
		}
		return validateArtifactMutationFile(info)
	}
	return nil
}

func (owner *artifactStateOwner) verifyJournalMutationParents(journal domain.ArtifactJournal) error {
	if err := owner.verifyAuthority(); err != nil {
		return err
	}
	for _, entry := range journal.Entries {
		view, err := openArtifactJournalView(owner.project, journal, entry)
		if err != nil {
			return err
		}
		err = validateArtifactJournalMutationView(view)
		if err := errors.Join(err, view.close()); err != nil {
			return err
		}
	}
	return owner.verifyAuthority()
}

func validateArtifactJournalMutationView(view *artifactJournalView) error {
	for _, observation := range []*artifactObservation{view.active, view.stage, view.backup} {
		if err := validateArtifactObservationMutation(observation); err != nil {
			return err
		}
	}
	return view.revalidate()
}

// A crash before the immutable intent exists cannot authorize deleting
// arbitrary stage entries. A recorded empty stage can be retired; otherwise
// keep both the pre-intent marker and every unknown file for inspection.
func (owner *artifactStateOwner) recoverBuildingArtifactStage() error {
	building := owner.record.Building
	if building == nil {
		return nil
	}
	if err := owner.verifyStateContents(); err != nil {
		return err
	}
	root := owner.project.directory.root
	info, err := root.Lstat(building.StageName)
	if err == nil {
		if err := owner.retireBuildingStage(*building, info); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	} else if building.StageID != "" && !building.Retiring {
		return fmt.Errorf("recorded pre-intent artifact stage disappeared; preserve state for recovery")
	}
	next := owner.record
	next.Building = nil
	return owner.saveState(next)
}

func (owner *artifactStateOwner) retireBuildingStage(building artifactBuildingState, info os.FileInfo) error {
	if building.StageID == "" {
		return fmt.Errorf("unsealed artifact stage; preserve it for recovery")
	}
	stage, err := owner.project.directory.child(building.StageName, info)
	if err != nil {
		return err
	}
	err = verifyRetirableStage(stage, building.StageID)
	if err := errors.Join(err, stage.root.Close()); err != nil {
		return err
	}
	named, err := owner.project.directory.root.Lstat(building.StageName)
	if err != nil || !sameArtifactDirectory(info, named) {
		return errors.Join(err, fmt.Errorf("artifact pre-intent stage changed"))
	}
	if !building.Retiring {
		next := owner.record
		building.Retiring = true
		next.Building = &building
		if err := owner.saveState(next); err != nil {
			return err
		}
	}
	if err := owner.verifyAuthority(); err != nil {
		return err
	}
	named, err = owner.project.directory.root.Lstat(building.StageName)
	if err != nil || !sameArtifactDirectory(info, named) {
		return errors.Join(err, fmt.Errorf("artifact pre-intent stage changed before retirement"))
	}
	if err := owner.project.directory.root.Remove(building.StageName); err != nil {
		return err
	}
	return atomicfile.SyncRoot(owner.project.directory.root)
}
