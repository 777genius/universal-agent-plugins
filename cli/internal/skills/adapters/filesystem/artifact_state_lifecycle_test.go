//go:build linux || darwin

package filesystem

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/cli/internal/skills/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/processlock"
)

func openTestArtifactState(t *testing.T, root, state string) *artifactStateOwner {
	t.Helper()
	owner, err := openArtifactStateOwner(t.Context(), root, state)
	if err != nil {
		t.Fatal(err)
	}
	return owner
}

func closeTestArtifactState(t *testing.T, owner *artifactStateOwner) {
	t.Helper()
	if err := owner.close(); err != nil {
		t.Fatal(err)
	}
}

func artifactStateFixture(t *testing.T) (string, string) {
	t.Helper()
	root, state := t.TempDir(), t.TempDir()
	if err := os.Chmod(state, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "commands"), 0755); err != nil {
		t.Fatal(err)
	}
	return root, state
}

func TestArtifactStateOwnerRealLifecycle(t *testing.T) {
	root, state := artifactStateFixture(t)
	mustWriteRepoFile(t, filepath.Join(root, "commands", "foreign.md"), "foreign")
	owner := openTestArtifactState(t, root, state)
	if competing, err := openArtifactStateOwner(t.Context(), root, state); !errors.Is(err, processlock.ErrActive) {
		if competing != nil {
			closeTestArtifactState(t, competing)
		}
		t.Fatalf("second writer did not refuse: %v", err)
	}
	initial := []domain.Artifact{{RelPath: "commands/a.md", Content: []byte("old")}, {RelPath: "commands/foreign.md", Content: []byte("foreign")}}
	if err := owner.applyArtifactBatch(initial, nil, nil); err != nil {
		t.Fatal(err)
	}
	inventory, err := owner.inventory(owner.record.Inventory)
	if err != nil || len(inventory) != 1 || inventory["commands/a.md"].FileID == "" {
		t.Fatalf("foreign equal bytes acquired ownership or creation unrecorded: %+v %v", inventory, err)
	}
	closeTestArtifactState(t, owner)
	owner = openTestArtifactState(t, root, state)
	if err := owner.applyArtifactBatch([]domain.Artifact{{RelPath: "commands/a.md", Content: []byte("new")}, {RelPath: "commands/b.md", Content: []byte("created")}}, []string{"commands/foreign.md"}, nil); err != nil {
		t.Fatal(err)
	}
	closeTestArtifactState(t, owner)
	assertObservedTestBytes(t, root, "commands/a.md", "new")
	assertObservedTestBytes(t, root, "commands/b.md", "created")
	assertObservedTestBytes(t, root, "commands/foreign.md", "foreign")
	owner = openTestArtifactState(t, root, state)
	if err := owner.applyArtifactBatch(nil, []string{"commands/a.md", "commands/b.md"}, nil); err != nil {
		t.Fatal(err)
	}
	assertRetiredArtifactState(t, owner, 0)
	closeTestArtifactState(t, owner)
	assertJournalAbsent(t, root, "commands/a.md")
	assertJournalAbsent(t, root, "commands/b.md")
	assertObservedTestBytes(t, root, "commands/foreign.md", "foreign")
}

func TestArtifactStateOwnerProcessRestart(t *testing.T) {
	for _, phase := range []string{"after-backup", "after-publication", "after-commit", "after-stage-retirement"} {
		t.Run(phase, func(t *testing.T) {
			root, state := artifactStateFixture(t)
			owner := openTestArtifactState(t, root, state)
			if err := owner.applyArtifactBatch([]domain.Artifact{{RelPath: "commands/a.md", Content: []byte("old")}}, nil, nil); err != nil {
				t.Fatal(err)
			}
			closeTestArtifactState(t, owner)
			binary, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.CommandContext(t.Context(), binary, "-test.run=^TestArtifactStateOwnerCrashHelper$")
			cmd.Env = append(os.Environ(), "UAP_SKILLS_STATE_TEST_PHASE="+phase, "UAP_SKILLS_STATE_TEST_ROOT="+root, "UAP_SKILLS_STATE_TEST_DIR="+state)
			output, err := cmd.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 73 {
				t.Fatalf("expected process crash at %s: %v\n%s", phase, err, output)
			}
			owner = openTestArtifactState(t, root, state)
			if err := owner.recoverArtifacts(); err != nil {
				t.Fatal(err)
			}
			if err := owner.recoverArtifacts(); err != nil {
				t.Fatal("repeat recovery", err)
			}
			want := "old"
			if phase == "after-commit" || phase == "after-stage-retirement" {
				want = "new"
			}
			assertObservedTestBytes(t, root, "commands/a.md", want)
			assertRetiredArtifactState(t, owner, 1)
			closeTestArtifactState(t, owner)
		})
	}
}

func TestArtifactStateOwnerCrashHelper(t *testing.T) {
	phase := os.Getenv("UAP_SKILLS_STATE_TEST_PHASE")
	if phase == "" {
		return
	}
	root, state := os.Getenv("UAP_SKILLS_STATE_TEST_ROOT"), os.Getenv("UAP_SKILLS_STATE_TEST_DIR")
	owner := openTestArtifactState(t, root, state)
	desired := []domain.Artifact{{RelPath: "commands/a.md", Content: []byte("new")}}
	if phase == "after-backup" || phase == "after-publication" {
		moves := 0
		err := owner.applyArtifactBatch(desired, nil, func() error {
			moves++
			if moves == 1 && phase == "after-backup" || moves == 2 && phase == "after-publication" {
				os.Exit(73)
			}
			return nil
		})
		t.Fatalf("did not crash: %v", err)
	}
	if phase != "after-commit" && phase != "after-stage-retirement" {
		t.Fatal("invalid fixture phase")
	}
	original, err := owner.inventory(owner.record.Inventory)
	if err != nil {
		t.Fatal(err)
	}
	batch, err := prepareObservedArtifactBatch(root, desired, nil, original)
	if err != nil {
		t.Fatal(err)
	}
	journal, err := owner.stageArtifactBatch(batch, original)
	if err != nil {
		t.Fatal(err)
	}
	if err := batch.close(); err != nil {
		t.Fatal(err)
	}
	if _, err := reconcileArtifactJournal(root, journal, domain.ArtifactForward, nil); err != nil {
		t.Fatal(err)
	}
	if err := owner.publishArtifactPhase(artifactStateCommitted, false); err != nil {
		t.Fatal(err)
	}
	if phase == "after-stage-retirement" {
		if err := owner.cleanupArtifactStage(journal, domain.ArtifactCommit); err != nil {
			t.Fatal(err)
		}
		if err := owner.publishArtifactPhase(artifactStateCommitted, true); err != nil {
			t.Fatal(err)
		}
		if err := owner.retireArtifactStage(journal, domain.ArtifactCommit); err != nil {
			t.Fatal(err)
		}
	}
	os.Exit(73)
}

func TestArtifactStateOwnerRefusesDetachedJournal(t *testing.T) {
	root, state := artifactStateFixture(t)
	owner := openTestArtifactState(t, root, state)
	if err := owner.applyArtifactBatch([]domain.Artifact{{RelPath: "commands/a.md", Content: []byte("old")}}, nil, nil); err != nil {
		t.Fatal(err)
	}
	err := owner.applyArtifactBatch([]domain.Artifact{{RelPath: "commands/a.md", Content: []byte("new")}}, nil, func() error { return fmt.Errorf("interrupted") })
	if err == nil || owner.record.Pending == nil {
		t.Fatal("expected pending transaction")
	}
	ref := owner.record.Pending.Journal
	closeTestArtifactState(t, owner)
	path := filepath.Join(state, ref.Name)
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path, path+".displaced"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal(err)
	}
	// An extra unrecorded entry or a replaced reference must refuse recovery.
	if reopened, err := openArtifactStateOwner(t.Context(), root, state); err == nil {
		defer closeTestArtifactState(t, reopened)
		if err := reopened.recoverArtifacts(); err == nil {
			t.Fatal("detached journal admitted")
		}
	}
	assertObservedTestBytes(t, state, ref.Name, string(body))
	assertObservedTestBytes(t, state, ref.Name+".displaced", string(body))
}

func assertRetiredArtifactState(t *testing.T, owner *artifactStateOwner, count int) {
	t.Helper()
	inventory, err := owner.inventory(owner.record.Inventory)
	if err != nil || len(inventory) != count || owner.record.Pending != nil || owner.record.Building != nil || len(owner.record.Garbage) != 0 {
		t.Fatalf("state did not retire: %+v %v", owner.record, err)
	}
	entries, err := os.ReadDir(owner.project.canonical)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), domain.ArtifactStagePrefix) {
			t.Fatal("transaction left staging after settlement")
		}
	}
	if err := owner.verifyStateContents(); err != nil {
		t.Fatal(err)
	}
}
