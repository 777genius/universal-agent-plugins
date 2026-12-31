package filesystem

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/777genius/plugin-kit-ai/cli/internal/skills/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/atomicfile"
)

// reconcileArtifactJournal operates only on an independently authenticated,
// durably prepared journal under its caller's project writer lock. Commit
// checks publication and returns the number of original backups still held;
// it deliberately does not retire the journal or delete any backup. The durable
// state owner must authorize that separate cleanup. afterMove is a test seam.
func reconcileArtifactJournal(root string, journal domain.ArtifactJournal, decision domain.ArtifactDecision, afterMove func() error) (_ int, resultErr error) {
	if err := journal.Validate(); err != nil {
		return 0, err
	}
	project, err := openArtifactProject(root)
	if err != nil {
		return 0, err
	}
	defer func() { resultErr = errors.Join(resultErr, project.close()) }()
	if project.directory.id != journal.RootID {
		return 0, fmt.Errorf("artifact journal root authority changed")
	}
	if _, err := auditArtifactJournal(project, journal, decision, false); err != nil {
		return 0, err
	}
	if decision == domain.ArtifactForward || decision == domain.ArtifactRollback {
		for i := range journal.Entries {
			if decision == domain.ArtifactRollback {
				i = len(journal.Entries) - 1 - i
			}
			if err := reconcileArtifactJournalEntry(project, journal, journal.Entries[i], decision, afterMove); err != nil {
				return 0, err
			}
		}
	}
	return auditArtifactJournal(project, journal, decision, true)
}

func auditArtifactJournal(project *heldArtifactProject, journal domain.ArtifactJournal, decision domain.ArtifactDecision, settled bool) (int, error) {
	backups := 0
	for _, entry := range journal.Entries {
		view, err := openArtifactJournalView(project, journal, entry)
		if err != nil {
			return 0, err
		}
		plan, planErr := domain.PlanArtifactRecovery(entry, view.slots(), decision)
		if err := errors.Join(planErr, view.close()); err != nil {
			return 0, err
		}
		if settled && len(plan.Moves) != 0 {
			return 0, fmt.Errorf("artifact %q did not reach the journal decision", entry.Path)
		}
		if plan.RemoveBackup {
			backups++
		}
	}
	return backups, project.revalidate()
}

func reconcileArtifactJournalEntry(project *heldArtifactProject, journal domain.ArtifactJournal, entry domain.ArtifactTransition, decision domain.ArtifactDecision, afterMove func() error) error {
	var expected *domain.ArtifactSlots
	for range 3 {
		view, err := openArtifactJournalView(project, journal, entry)
		if err != nil {
			return err
		}
		next, err := reconcileArtifactJournalView(view, entry, decision, expected)
		if err := errors.Join(err, view.close()); err != nil {
			return err
		}
		if next == nil {
			return nil
		}
		expected = next
		if afterMove != nil {
			if err := afterMove(); err != nil {
				return err
			}
		}
	}
	return fmt.Errorf("artifact %q exceeded its two-move journal limit", entry.Path)
}

func reconcileArtifactJournalView(view *artifactJournalView, entry domain.ArtifactTransition, decision domain.ArtifactDecision, expected *domain.ArtifactSlots) (*domain.ArtifactSlots, error) {
	slots := view.slots()
	if expected != nil && !reflect.DeepEqual(slots, *expected) {
		return nil, fmt.Errorf("artifact %q exclusive move did not preserve its original object", entry.Path)
	}
	plan, err := domain.PlanArtifactRecovery(entry, slots, decision)
	if err != nil || len(plan.Moves) == 0 {
		return nil, err
	}
	move := plan.Moves[0]
	next, err := expectedArtifactMove(slots, move)
	if err != nil {
		return nil, err
	}
	if err := view.move(move); err != nil {
		return nil, err
	}
	return &next, nil
}

func (view *artifactJournalView) move(move domain.ArtifactMove) (resultErr error) {
	if err := view.revalidate(); err != nil {
		return err
	}
	from, to := view.slot(move.From), view.slot(move.To)
	if from == nil || to == nil || from.file == nil || to.missing != to.leaf {
		return fmt.Errorf("artifact move lacks an original source or absent destination")
	}
	fromRoot, toRoot := from.parent().root, to.parent().root
	source, err := fromRoot.Open(".")
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, source.Close()) }()
	target, err := toRoot.Open(".")
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, target.Close()) }()
	if err := view.revalidate(); err != nil {
		return err
	}
	if err := atomicfile.MoveVerifiedFileExclusive(source, from.leaf, from.file, target, to.leaf); err != nil {
		return err
	}
	return errors.Join(atomicfile.SyncRoot(fromRoot), atomicfile.SyncRoot(toRoot))
}

func expectedArtifactMove(slots domain.ArtifactSlots, move domain.ArtifactMove) (domain.ArtifactSlots, error) {
	pointers := map[domain.ArtifactSlot]**domain.ArtifactObject{domain.ArtifactActiveSlot: &slots.Active, domain.ArtifactStageSlot: &slots.Stage, domain.ArtifactBackupSlot: &slots.Backup}
	from, to := pointers[move.From], pointers[move.To]
	if from == nil || to == nil || *from == nil || *to != nil {
		return domain.ArtifactSlots{}, fmt.Errorf("artifact journal move is not exclusive")
	}
	*to, *from = *from, nil
	return slots, nil
}
