package filesystem

import (
	"crypto/rand"
	"errors"
	"fmt"
	"reflect"

	"github.com/777genius/plugin-kit-ai/cli/internal/skills/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/atomicfile"
)

// The inventory and journal are distinct immutable documents. The private
// anchor selects the rollback or commit outcome; recovery never infers the
// decision from an apparently complete set of published files.
func (owner *artifactStateOwner) recoverArtifacts() error {
	if err := owner.recoverBuildingArtifactStage(); err != nil {
		return err
	}
	if err := owner.retireArtifactDocuments(); err != nil {
		return err
	}
	if owner.record.Pending == nil {
		return owner.pruneArtifactDirectories()
	}
	journal, err := owner.loadPendingJournal()
	if err != nil {
		return err
	}
	if owner.record.Pending.Phase == artifactStatePrepared {
		if _, err := reconcileArtifactJournal(owner.project.canonical, journal, domain.ArtifactRollback, func() error { return owner.verifyJournalMutationParents(journal) }); err != nil {
			return err
		}
		if err := owner.publishArtifactPhase(artifactStateRolledBack, false); err != nil {
			return err
		}
	}
	decision := domain.ArtifactCommit
	if owner.record.Pending.Phase == artifactStateRolledBack {
		decision = domain.ArtifactDiscard
	}
	if !owner.record.Pending.Cleaned {
		if err := owner.cleanupArtifactStage(journal, decision); err != nil {
			return err
		}
		if err := owner.publishArtifactPhase(owner.record.Pending.Phase, true); err != nil {
			return err
		}
	}
	if err := owner.retireArtifactStage(journal, decision); err != nil {
		return err
	}
	if err := owner.finishArtifactState(); err != nil {
		return err
	}
	return owner.pruneArtifactDirectories()
}

func (owner *artifactStateOwner) loadPendingJournal() (domain.ArtifactJournal, error) {
	if err := owner.verifyAuthority(); err != nil {
		return domain.ArtifactJournal{}, err
	}
	pending := owner.record.Pending
	journal, err := loadArtifactJournal(owner.state.directory.root, pending.Journal, owner.record.RootID)
	if err != nil {
		return domain.ArtifactJournal{}, err
	}
	original, err := owner.inventory(owner.record.Inventory)
	if err != nil {
		return domain.ArtifactJournal{}, err
	}
	next, err := owner.inventory(&pending.Next)
	if err != nil {
		return domain.ArtifactJournal{}, err
	}
	expected, err := nextArtifactInventory(original, journal)
	if err != nil || !reflect.DeepEqual(next, expected) {
		return domain.ArtifactJournal{}, errors.Join(err, fmt.Errorf("artifact journal differs from its sealed inventory decision"))
	}
	if pending.Cleaned {
		return journal, owner.verifyAuthority()
	}
	return journal, owner.verifyJournalMutationParents(journal)
}

func nextArtifactInventory(original map[string]domain.ArtifactFacts, journal domain.ArtifactJournal) (map[string]domain.ArtifactFacts, error) {
	next := make(map[string]domain.ArtifactFacts, len(original)+len(journal.Entries))
	for path, facts := range original {
		next[path] = facts
	}
	for _, entry := range journal.Entries {
		previous, found := next[entry.Path]
		if found != (entry.Before != nil) {
			return nil, fmt.Errorf("artifact %q journal lacks original inventory authority", entry.Path)
		}
		if found && previous != journalEntryFacts(entry, entry.Before) {
			return nil, fmt.Errorf("artifact %q journal original receipt differs", entry.Path)
		}
		if entry.After == nil {
			delete(next, entry.Path)
		} else {
			next[entry.Path] = journalEntryFacts(entry, entry.After)
		}
	}
	return next, domain.ValidateArtifactInventory(journal.RootID, next)
}

func journalEntryFacts(entry domain.ArtifactTransition, object *domain.ArtifactObject) domain.ArtifactFacts {
	return domain.ArtifactFacts{Path: entry.Path, RootID: entry.RootID, ParentID: entry.ParentID, FileID: object.FileID, SHA256: object.SHA256}
}

func (owner *artifactStateOwner) publishArtifactPhase(phase artifactStatePhase, cleaned bool) error {
	next := owner.record
	pending := *next.Pending
	pending.Phase, pending.Cleaned = phase, cleaned
	next.Pending = &pending
	return owner.saveState(next)
}

func (owner *artifactStateOwner) finishArtifactState() error {
	next := owner.record
	pending := next.Pending
	if pending == nil || !pending.Cleaned || pending.Phase == artifactStatePrepared {
		return fmt.Errorf("artifact transaction is not ready for retirement")
	}
	next.Garbage = []artifactDocumentRef{pending.Journal}
	if pending.Phase == artifactStateCommitted {
		if next.Inventory != nil {
			next.Garbage = append(next.Garbage, *next.Inventory)
		}
		next.Inventory = &pending.Next
	} else {
		next.Garbage = append(next.Garbage, pending.Next)
	}
	next.Pending = nil
	if err := owner.saveState(next); err != nil {
		return err
	}
	return owner.retireArtifactDocuments()
}

// This coordinator is an adapter candidate, not yet the legacy CLI entrypoint.
// It requires already-admitted parents and an independently private namespace.
// afterMove is a local test seam; the normal path has no crash injection.
func (owner *artifactStateOwner) applyArtifactBatch(artifacts []domain.Artifact, stale []string, afterMove func() error) (resultErr error) {
	if err := owner.recoverArtifacts(); err != nil {
		return err
	}
	original, err := owner.inventory(owner.record.Inventory)
	if err != nil {
		return err
	}
	batch, err := prepareObservedArtifactBatch(owner.project.canonical, artifacts, stale, original)
	if err != nil {
		return err
	}
	defer func(originalBatch *observedArtifactBatch) { resultErr = errors.Join(resultErr, originalBatch.close()) }(batch)
	if batch.project.directory.id != owner.record.RootID {
		return fmt.Errorf("artifact project changed before transaction")
	}
	if err := validateArtifactBatchMutationParents(batch); err != nil {
		return err
	}
	changed := false
	for _, step := range batch.steps {
		if step.Mutation != domain.ArtifactUnchanged {
			changed = true
		}
	}
	if !changed {
		return errors.Join(batch.revalidate(), owner.verifyAuthority())
	}
	prepared, err := owner.prepareArtifactDirectories(batch, artifacts, stale, original)
	if err != nil {
		return err
	}
	if prepared != batch {
		defer func() { resultErr = errors.Join(resultErr, prepared.close()) }()
		batch = prepared
	}
	journal, err := owner.stageArtifactBatch(batch, original)
	if err != nil {
		return err
	}
	checkpoint := func() error {
		if err := owner.verifyJournalMutationParents(journal); err != nil {
			return err
		}
		if afterMove != nil {
			return afterMove()
		}
		return nil
	}
	if err := owner.verifyJournalMutationParents(journal); err != nil {
		return err
	}
	if _, err := reconcileArtifactJournal(owner.project.canonical, journal, domain.ArtifactForward, checkpoint); err != nil {
		return err // Prepared state is retained for safe rollback on reentry.
	}
	if err := owner.publishArtifactPhase(artifactStateCommitted, false); err != nil {
		return err
	}
	return owner.recoverArtifacts()
}

func (owner *artifactStateOwner) stageArtifactBatch(batch *observedArtifactBatch, original map[string]domain.ArtifactFacts) (_ domain.ArtifactJournal, resultErr error) {
	if _, err := plannedArtifactEntries(batch); err != nil {
		return domain.ArtifactJournal{}, err
	}
	if err := owner.verifyAuthority(); err != nil {
		return domain.ArtifactJournal{}, err
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return domain.ArtifactJournal{}, err
	}
	suffix := fmt.Sprintf("%x", nonce)
	name := domain.ArtifactStagePrefix + suffix
	root := owner.project.directory.root
	record := owner.record
	record.Building = &artifactBuildingState{StageName: name}
	if err := owner.saveState(record); err != nil {
		return domain.ArtifactJournal{}, err
	}
	if err := root.Mkdir(name, 0700); err != nil {
		return domain.ArtifactJournal{}, err
	}
	info, err := root.Lstat(name)
	if err != nil {
		return domain.ArtifactJournal{}, err
	}
	stage, err := owner.project.directory.child(name, info)
	if err != nil {
		return domain.ArtifactJournal{}, err
	}
	defer func() { resultErr = errors.Join(resultErr, stage.root.Close()) }()
	if err := validateArtifactCleanupDirectory(stage.info); err != nil {
		return domain.ArtifactJournal{}, err
	}
	if err := atomicfile.SyncRoot(root); err != nil {
		return domain.ArtifactJournal{}, err
	}
	record = owner.record
	record.Building = &artifactBuildingState{StageName: name, StageID: stage.id}
	if err := owner.saveState(record); err != nil {
		return domain.ArtifactJournal{}, err
	}
	journal, err := prepareArtifactJournal(batch, stage)
	if err != nil {
		return domain.ArtifactJournal{}, err
	}
	if err := owner.publishArtifactIntent(journal, original, suffix); err != nil {
		return domain.ArtifactJournal{}, err
	}
	return journal, nil
}

func (owner *artifactStateOwner) publishArtifactIntent(journal domain.ArtifactJournal, original map[string]domain.ArtifactFacts, suffix string) error {
	if err := owner.verifyAuthority(); err != nil {
		return err
	}
	next, err := nextArtifactInventory(original, journal)
	if err != nil {
		return err
	}
	body, _, err := domain.EncodeArtifactInventory(journal.RootID, next)
	if err != nil {
		return err
	}
	root := owner.state.directory.root
	ref, err := writeSealedArtifactDocument(root, "inventory-"+suffix+".json", body, domain.MaxArtifactReceiptBytes)
	if err != nil {
		return err
	}
	journalRef, err := persistArtifactJournal(root, "journal-"+suffix+".json", journal)
	if err != nil {
		return err
	}
	record := owner.record
	record.Building = nil
	record.Pending = &artifactPendingState{Phase: artifactStatePrepared, Journal: journalRef, Next: ref}
	return owner.saveState(record)
}
