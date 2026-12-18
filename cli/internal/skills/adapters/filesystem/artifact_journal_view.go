package filesystem

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"

	"github.com/777genius/plugin-kit-ai/cli/internal/skills/domain"
)

type artifactJournalView struct {
	active *artifactObservation
	stage  *artifactObservation
	backup *artifactObservation
}

// Each view owns its own held directory/file handles. Opening a new view after
// each exclusive move verifies the actual result without trusting a pathname
// or granting the observed replacement a new identity.
func openArtifactJournalView(project *heldArtifactProject, journal domain.ArtifactJournal, entry domain.ArtifactTransition) (_ *artifactJournalView, resultErr error) {
	view := &artifactJournalView{}
	defer func() {
		if resultErr != nil {
			resultErr = errors.Join(resultErr, view.close())
		}
	}()
	var err error
	view.active, err = observeArtifact(project, entry.Path)
	if err != nil {
		return nil, err
	}
	if len(view.active.parents) != strings.Count(entry.Path, "/") || view.active.parent().id != entry.ParentID {
		return nil, fmt.Errorf("artifact %q original parent is unavailable", entry.Path)
	}
	view.stage, err = observeArtifactJournalSlot(project, journal, entry, domain.ArtifactStageSlot)
	if err != nil {
		return nil, err
	}
	view.backup, err = observeArtifactJournalSlot(project, journal, entry, domain.ArtifactBackupSlot)
	if err != nil {
		return nil, err
	}
	if err := view.revalidate(); err != nil {
		return nil, err
	}
	return view, nil
}

func artifactJournalSlotName(path string, slot domain.ArtifactSlot) string {
	return fmt.Sprintf("%s-%x", slot, sha256.Sum256([]byte(path)))
}

func observeArtifactJournalSlot(project *heldArtifactProject, journal domain.ArtifactJournal, entry domain.ArtifactTransition, slot domain.ArtifactSlot) (_ *artifactObservation, resultErr error) {
	if err := project.revalidate(); err != nil {
		return nil, err
	}
	before, err := project.directory.root.Lstat(journal.StageName)
	if err != nil {
		return nil, err
	}
	stage, err := project.directory.child(journal.StageName, before)
	if err != nil {
		return nil, err
	}
	observation := &artifactObservation{project: project, path: entry.Path, parents: []heldArtifactDirectory{stage}, leaf: artifactJournalSlotName(entry.Path, slot)}
	defer func() {
		if resultErr != nil {
			resultErr = errors.Join(resultErr, observation.close())
		}
	}()
	if stage.id != journal.StageID {
		return nil, fmt.Errorf("artifact journal staging identity changed")
	}
	if err := observation.openLeaf(); err != nil {
		return nil, err
	}
	if err := observation.revalidate(); err != nil {
		return nil, err
	}
	return observation, nil
}

func (view *artifactJournalView) slots() domain.ArtifactSlots {
	return domain.ArtifactSlots{Active: observedArtifactObject(view.active), Stage: observedArtifactObject(view.stage), Backup: observedArtifactObject(view.backup)}
}

func observedArtifactObject(observation *artifactObservation) *domain.ArtifactObject {
	if observation.facts == nil {
		return nil
	}
	return &domain.ArtifactObject{FileID: observation.facts.FileID, SHA256: observation.facts.SHA256}
}

func (view *artifactJournalView) slot(slot domain.ArtifactSlot) *artifactObservation {
	switch slot {
	case domain.ArtifactActiveSlot:
		return view.active
	case domain.ArtifactStageSlot:
		return view.stage
	case domain.ArtifactBackupSlot:
		return view.backup
	default:
		return nil
	}
}

func (view *artifactJournalView) revalidate() error {
	for _, observation := range []*artifactObservation{view.active, view.stage, view.backup} {
		if err := observation.revalidate(); err != nil {
			return err
		}
	}
	return nil
}

func (view *artifactJournalView) close() error {
	var err error
	for _, observation := range []*artifactObservation{view.active, view.stage, view.backup} {
		if observation != nil {
			err = errors.Join(err, observation.close())
		}
	}
	return err
}
