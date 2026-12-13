package filesystem

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/cli/internal/skills/domain"
)

const (
	journalReplace = "commands/a.md"
	journalCreate  = "commands/b.md"
	journalRemove  = "commands/c.md"
)

type artifactJournalFixture struct {
	root, state, rootID string
	ref                 artifactDocumentRef
	journal             domain.ArtifactJournal
}

func TestArtifactJournalRealMoveLifecycle(t *testing.T) {
	fixture := newArtifactJournalFixture(t)
	journal := fixture.load(t)
	if _, err := reconcileArtifactJournal(fixture.root, journal, domain.ArtifactForward, nil); err != nil {
		t.Fatal(err)
	}
	assertObservedTestBytes(t, fixture.root, journalReplace, "new-a")
	assertObservedTestBytes(t, fixture.root, journalCreate, "new-b")
	assertJournalAbsent(t, fixture.root, journalRemove)
	backups, err := reconcileArtifactJournal(fixture.root, fixture.load(t), domain.ArtifactCommit, nil)
	if err != nil || backups != 2 {
		t.Fatalf("commit observation: %d %v", backups, err)
	}
	// The effect executor has no authority to retire the journal or backups.
	assertObservedTestBytes(t, fixture.root, filepath.Join(journal.StageName, artifactJournalSlotName(journalReplace, domain.ArtifactBackupSlot)), "old-a")
	assertObservedTestBytes(t, fixture.root, filepath.Join(journal.StageName, artifactJournalSlotName(journalRemove, domain.ArtifactBackupSlot)), "old-c")
	fixture.load(t)
}

func TestArtifactJournalRefusesWholeBatchBeforeMoves(t *testing.T) {
	fixture := newArtifactJournalFixture(t)
	mustWriteRepoFile(t, filepath.Join(fixture.root, filepath.FromSlash(journalRemove)), "user edit")
	moves := 0
	if _, err := reconcileArtifactJournal(fixture.root, fixture.load(t), domain.ArtifactForward, func() error { moves++; return nil }); err == nil || moves != 0 {
		t.Fatalf("uncertain batch admitted: %d moves, %v", moves, err)
	}
	assertObservedTestBytes(t, fixture.root, journalReplace, "old-a")
	assertObservedTestBytes(t, fixture.root, journalRemove, "user edit")
	assertJournalAbsent(t, fixture.root, journalCreate)
	fixture.load(t)
}

func TestArtifactJournalProcessCrashRollback(t *testing.T) {
	for crash := 1; crash <= 4; crash++ {
		t.Run(fmt.Sprint(crash), func(t *testing.T) {
			fixture := newArtifactJournalFixture(t)
			binary, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.CommandContext(t.Context(), binary, "-test.run=^TestArtifactJournalProcessCrashHelper$")
			cmd.Env = append(os.Environ(), "UAP_SKILLS_JOURNAL_TEST_CRASH="+strconv.Itoa(crash),
				"UAP_SKILLS_JOURNAL_TEST_ROOT="+fixture.root, "UAP_SKILLS_JOURNAL_TEST_STATE="+fixture.state,
				"UAP_SKILLS_JOURNAL_TEST_ROOT_ID="+fixture.rootID, "UAP_SKILLS_JOURNAL_TEST_SEAL="+fixture.ref.SHA256, "UAP_SKILLS_JOURNAL_TEST_FILE_ID="+fixture.ref.FileID)
			output, err := cmd.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 73 {
				t.Fatalf("expected real crash after move %d: %v\n%s", crash, err, output)
			}
			if _, err := reconcileArtifactJournal(fixture.root, fixture.load(t), domain.ArtifactRollback, nil); err != nil {
				t.Fatal(err)
			}
			if _, err := reconcileArtifactJournal(fixture.root, fixture.load(t), domain.ArtifactRollback, nil); err != nil {
				t.Fatal("repeat rollback", err)
			}
			assertObservedTestBytes(t, fixture.root, journalReplace, "old-a")
			assertObservedTestBytes(t, fixture.root, journalRemove, "old-c")
			assertJournalAbsent(t, fixture.root, journalCreate)
			assertOriginalJournalSlots(t, fixture)
		})
	}
}

func TestArtifactJournalProcessCrashHelper(t *testing.T) {
	value := os.Getenv("UAP_SKILLS_JOURNAL_TEST_CRASH")
	if value == "" {
		return // Invoked by the parent test with an isolated fixture.
	}
	crash, err := strconv.Atoi(value)
	if err != nil || crash < 1 || crash > 4 {
		t.Fatal("invalid crash fixture")
	}
	fixture := artifactJournalFixture{root: os.Getenv("UAP_SKILLS_JOURNAL_TEST_ROOT"), state: os.Getenv("UAP_SKILLS_JOURNAL_TEST_STATE"),
		rootID: os.Getenv("UAP_SKILLS_JOURNAL_TEST_ROOT_ID"), ref: artifactDocumentRef{Name: "journal.json", FileID: os.Getenv("UAP_SKILLS_JOURNAL_TEST_FILE_ID"), SHA256: os.Getenv("UAP_SKILLS_JOURNAL_TEST_SEAL")}}
	moves := 0
	_, err = reconcileArtifactJournal(fixture.root, fixture.load(t), domain.ArtifactForward, func() error {
		moves++
		if moves == crash {
			os.Exit(73)
		}
		return nil
	})
	t.Fatalf("fixture did not crash after %d moves: %v", crash, err)
}

func newArtifactJournalFixture(t *testing.T) artifactJournalFixture {
	t.Helper()
	root := t.TempDir()
	stageName := domain.ArtifactStagePrefix + strings.Repeat("a", 32)
	mustWriteRepoFile(t, filepath.Join(root, filepath.FromSlash(journalReplace)), "old-a")
	mustWriteRepoFile(t, filepath.Join(root, filepath.FromSlash(journalRemove)), "old-c")
	mustWriteRepoFile(t, filepath.Join(root, stageName, artifactJournalSlotName(journalReplace, domain.ArtifactStageSlot)), "new-a")
	mustWriteRepoFile(t, filepath.Join(root, stageName, artifactJournalSlotName(journalCreate, domain.ArtifactStageSlot)), "new-b")
	project, err := openArtifactProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := project.close(); err != nil {
			t.Error(err)
		}
	}()
	info, err := project.directory.root.Lstat(stageName)
	if err != nil {
		t.Fatal(err)
	}
	stage, err := project.directory.child(stageName, info)
	if err != nil {
		t.Fatal(err)
	}
	journal := domain.ArtifactJournal{Version: 1, RootID: project.directory.id, StageName: stageName, StageID: stage.id}
	if err := stage.root.Close(); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{journalReplace, journalCreate, journalRemove} {
		journal.Entries = append(journal.Entries, captureJournalFixtureEntry(t, project, journal, path))
	}
	state := t.TempDir()
	stateRoot, err := os.OpenRoot(state)
	if err != nil {
		t.Fatal(err)
	}
	ref, persistErr := persistArtifactJournal(stateRoot, "journal.json", journal)
	if err := errors.Join(persistErr, stateRoot.Close()); err != nil {
		t.Fatal(err)
	}
	return artifactJournalFixture{root: root, state: state, ref: ref, rootID: journal.RootID, journal: journal}
}

func captureJournalFixtureEntry(t *testing.T, project *heldArtifactProject, journal domain.ArtifactJournal, path string) domain.ArtifactTransition {
	t.Helper()
	active, err := observeArtifact(project, path)
	if err != nil {
		t.Fatal(err)
	}
	entry := domain.ArtifactTransition{Path: path, RootID: journal.RootID, ParentID: active.parent().id, Before: observedArtifactObject(active)}
	if err := active.close(); err != nil {
		t.Fatal(err)
	}
	stage, err := observeArtifactJournalSlot(project, journal, entry, domain.ArtifactStageSlot)
	if err != nil {
		t.Fatal(err)
	}
	entry.After = observedArtifactObject(stage)
	if err := stage.close(); err != nil {
		t.Fatal(err)
	}
	return entry
}

func (fixture artifactJournalFixture) load(t *testing.T) domain.ArtifactJournal {
	t.Helper()
	state, err := os.OpenRoot(fixture.state)
	if err != nil {
		t.Fatal(err)
	}
	journal, loadErr := loadArtifactJournal(state, fixture.ref, fixture.rootID)
	if err := errors.Join(loadErr, state.Close()); err != nil {
		t.Fatal(err)
	}
	return journal
}

func assertOriginalJournalSlots(t *testing.T, fixture artifactJournalFixture) {
	t.Helper()
	project, err := openArtifactProject(fixture.root)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := project.close(); err != nil {
			t.Error(err)
		}
	}()
	for _, entry := range fixture.journal.Entries {
		view, err := openArtifactJournalView(project, fixture.journal, entry)
		if err != nil {
			t.Fatal(err)
		}
		plan, planErr := domain.PlanArtifactRecovery(entry, view.slots(), domain.ArtifactRollback)
		if err := errors.Join(planErr, view.close()); err != nil || len(plan.Moves) != 0 {
			t.Fatalf("original objects were not restored: %+v %v", plan, err)
		}
	}
}

func assertJournalAbsent(t *testing.T, root, path string) {
	t.Helper()
	if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(path))); !os.IsNotExist(err) {
		t.Fatalf("expected absent artifact %q: %v", path, err)
	}
}

func TestArtifactSealedJournalRefusesSameByteReplacement(t *testing.T) {
	fixture := newArtifactJournalFixture(t)
	path := filepath.Join(fixture.state, fixture.ref.Name)
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path, path+".original"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal(err)
	}
	state, err := os.OpenRoot(fixture.state)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := state.Close(); err != nil {
			t.Error(err)
		}
	}()
	if _, err := loadArtifactJournal(state, fixture.ref, fixture.rootID); err == nil {
		t.Fatal("equal-byte replacement acquired original journal identity")
	}
	assertObservedTestBytes(t, fixture.root, journalReplace, "old-a")
	assertObservedTestBytes(t, fixture.root, journalRemove, "old-c")
	assertJournalAbsent(t, fixture.root, journalCreate)
}
