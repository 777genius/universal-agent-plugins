package filesystem

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/777genius/plugin-kit-ai/cli/internal/skills/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/atomicfile"
)

// prepareArtifactJournal joins the exact held batch and sealed desired bytes to
// freshly created staged objects. Its caller owns staging privacy, the writer
// lock, and durable publication of the returned journal reference. No active
// artifact is changed here. Missing parents require the directory transaction.
func prepareArtifactJournal(batch *observedArtifactBatch, stage heldArtifactDirectory) (domain.ArtifactJournal, error) {
	if err := batch.revalidate(); err != nil {
		return domain.ArtifactJournal{}, err
	}
	journal := domain.ArtifactJournal{Version: 1, RootID: batch.project.directory.id, StageName: stage.name, StageID: stage.id}
	if err := verifyArtifactStaging(batch.project, stage); err != nil {
		return domain.ArtifactJournal{}, err
	}
	entries, err := plannedArtifactEntries(batch)
	if err != nil {
		return domain.ArtifactJournal{}, err
	}
	journal.Entries = entries
	// Validate all pre-existing parents and stage payload bounds before the first
	// stage write. After each exclusive write, keep the original file identity.
	for i := range journal.Entries {
		entry := &journal.Entries[i]
		if artifact, found := batch.desired[entry.Path]; found {
			object, err := stageArtifactEntry(batch.project, stage, *entry, artifact)
			if err != nil {
				return domain.ArtifactJournal{}, err
			}
			entry.After = object
		}
	}
	if err := journal.Validate(); err != nil {
		return domain.ArtifactJournal{}, err
	}
	if err := errors.Join(batch.revalidate(), verifyArtifactStaging(batch.project, stage)); err != nil {
		return domain.ArtifactJournal{}, err
	}
	return journal, atomicfile.SyncRoot(stage.root)
}

func plannedArtifactEntries(batch *observedArtifactBatch) ([]domain.ArtifactTransition, error) {
	byPath := make(map[string]*artifactObservation, len(batch.observations))
	for _, observation := range batch.observations {
		byPath[observation.path] = observation
	}
	entries := make([]domain.ArtifactTransition, 0, len(batch.steps))
	for _, step := range batch.steps {
		if step.Mutation == domain.ArtifactUnchanged {
			continue
		}
		observation := byPath[step.Path]
		if observation == nil || len(observation.parents) != strings.Count(step.Path, "/") {
			return nil, fmt.Errorf("artifact %q parent must be prepared before staging", step.Path)
		}
		artifact, desired := batch.desired[step.Path]
		if desired != (step.Mutation == domain.ArtifactCreate || step.Mutation == domain.ArtifactReplace) || int64(len(artifact.Content)) > maxObservedArtifactBytes {
			return nil, fmt.Errorf("artifact %q staged payload differs from plan", step.Path)
		}
		entries = append(entries, domain.ArtifactTransition{Path: step.Path, RootID: batch.project.directory.id,
			ParentID: observation.parent().id, Before: observedArtifactObject(observation)})
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("no artifact mutation requires a journal")
	}
	return entries, nil
}

func verifyArtifactStaging(project *heldArtifactProject, stage heldArtifactDirectory) error {
	if err := project.revalidate(); err != nil {
		return err
	}
	if stage.root == nil || !domain.ValidArtifactStageName(stage.name) || stage.id == project.directory.id {
		return fmt.Errorf("invalid artifact staging directory")
	}
	named, err := project.directory.root.Lstat(stage.name)
	if err != nil || !sameArtifactDirectory(stage.info, named) {
		return errors.Join(err, fmt.Errorf("artifact staging directory changed"))
	}
	return stage.revalidateHeld()
}

func stageArtifactEntry(project *heldArtifactProject, stage heldArtifactDirectory, entry domain.ArtifactTransition, artifact domain.Artifact) (*domain.ArtifactObject, error) {
	if err := verifyArtifactStaging(project, stage); err != nil {
		return nil, err
	}
	name := artifactJournalSlotName(entry.Path, domain.ArtifactStageSlot)
	file, err := stage.root.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return nil, err
	}
	identity, writeErr := writeArtifactDocumentBytes(file, artifact.Content)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return nil, err
	}
	object := &domain.ArtifactObject{FileID: identity, SHA256: fmt.Sprintf("%x", sha256.Sum256(artifact.Content))}
	journal := domain.ArtifactJournal{StageName: stage.name, StageID: stage.id}
	observed, err := observeArtifactJournalSlot(project, journal, entry, domain.ArtifactStageSlot)
	if err != nil {
		return nil, err
	}
	actual := observedArtifactObject(observed)
	if err := observed.close(); err != nil {
		return nil, err
	}
	if actual == nil || *actual != *object {
		return nil, fmt.Errorf("artifact %q staged object changed", entry.Path)
	}
	return object, nil
}
