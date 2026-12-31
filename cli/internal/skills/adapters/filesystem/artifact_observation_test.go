package filesystem

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/777genius/plugin-kit-ai/cli/internal/skills/domain"
)

const observedCommand = "commands/demo.md"

func TestObservedArtifactBatchRealFilesystem(t *testing.T) {
	root := t.TempDir()
	const stale = "generated/skills/claude/old/SKILL.md"
	const foreign = "commands/foreign.md"
	const equal = "commands/equal.md"
	const fresh = "generated/skills/codex/new/SKILL.md"
	for path, body := range map[string]string{observedCommand: "old", stale: "stale", foreign: "foreign", equal: "equal"} {
		mustWriteRepoFile(t, filepath.Join(root, filepath.FromSlash(path)), body)
	}
	recorded := observedTestReceipts(t, root, observedCommand, stale)
	artifacts := []domain.Artifact{{RelPath: fresh, Content: []byte("new")}, {RelPath: equal, Content: []byte("equal")}, {RelPath: observedCommand, Content: []byte("next")}}
	batch, err := prepareObservedArtifactBatch(root, artifacts, []string{foreign, stale}, recorded)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := batch.close(); err != nil {
			t.Error(err)
		}
	})
	want := []domain.ArtifactMutationStep{
		{Path: observedCommand, Mutation: domain.ArtifactReplace},
		{Path: equal, Mutation: domain.ArtifactUnchanged},
		{Path: foreign, Mutation: domain.ArtifactUnchanged},
		{Path: stale, Mutation: domain.ArtifactRemove},
		{Path: fresh, Mutation: domain.ArtifactCreate},
	}
	if !reflect.DeepEqual(batch.steps, want) {
		t.Fatalf("plan = %+v, want %+v", batch.steps, want)
	}
	if err := batch.revalidate(); err != nil {
		t.Fatal(err)
	}
	for path, body := range map[string]string{observedCommand: "old", stale: "stale", foreign: "foreign", equal: "equal"} {
		assertObservedTestBytes(t, root, path, body)
	}
	if _, err := os.Lstat(filepath.Join(root, "generated", "skills", "codex")); !os.IsNotExist(err) {
		t.Fatalf("read-only plan created missing output ancestor: %v", err)
	}
}

func TestObservedArtifactBatchRefusesForeignConflict(t *testing.T) {
	root := t.TempDir()
	mustWriteRepoFile(t, filepath.Join(root, "commands", "demo.md"), "foreign")
	artifacts := []domain.Artifact{{RelPath: "commands/new.md", Content: []byte("new")}, {RelPath: observedCommand, Content: []byte("different")}}
	if batch, err := prepareObservedArtifactBatch(root, artifacts, nil, nil); err == nil || batch != nil {
		if batch != nil {
			_ = batch.close()
		}
		t.Fatalf("unowned collision accepted: %v", err)
	}
	assertObservedTestBytes(t, root, observedCommand, "foreign")
	if _, err := os.Lstat(filepath.Join(root, "commands", "new.md")); !os.IsNotExist(err) {
		t.Fatalf("conflict changed a different artifact: %v", err)
	}
}

func TestArtifactObservationRefusesEqualByteReplacement(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "commands", "demo.md")
	mustWriteRepoFile(t, path, "old")
	project, observation := observeTestArtifact(t, root)
	backup := filepath.Join(root, "commands", "displaced.md")
	if err := os.Rename(path, backup); err != nil {
		t.Fatal(err)
	}
	mustWriteRepoFile(t, path, "old")
	if err := observation.revalidate(); err == nil {
		t.Fatal("same bytes on a replacement object were accepted")
	}
	fresh, err := observeArtifact(project, observedCommand)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := fresh.close(); err != nil {
			t.Error(err)
		}
	}()
	if fresh.facts.SHA256 != observation.facts.SHA256 || fresh.facts.FileID == observation.facts.FileID {
		t.Fatal("test did not establish independent physical and content facts")
	}
	assertObservedTestBytes(t, root, observedCommand, "old")
	assertObservedTestBytes(t, root, "commands/displaced.md", "old")
}

func TestArtifactObservationRefusesChangedBytes(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "commands", "demo.md")
	mustWriteRepoFile(t, path, "old")
	_, observation := observeTestArtifact(t, root)
	if err := os.WriteFile(path, []byte("new"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, observation.original.ModTime(), observation.original.ModTime()); err != nil {
		t.Fatal(err)
	}
	if err := observation.revalidate(); err == nil {
		t.Fatal("same-size edited file accepted after restoring its modification time")
	}
	assertObservedTestBytes(t, root, observedCommand, "new")
}

func TestArtifactObservationRefusesLateAppearance(t *testing.T) {
	for _, parentExists := range []bool{false, true} {
		t.Run(fmt.Sprint(parentExists), func(t *testing.T) {
			root := t.TempDir()
			if parentExists {
				if err := os.Mkdir(filepath.Join(root, "commands"), 0755); err != nil {
					t.Fatal(err)
				}
			}
			_, observation := observeTestArtifact(t, root)
			if observation.facts != nil || observation.missing == "" {
				t.Fatal("absent destination was not explicitly observed")
			}
			mustWriteRepoFile(t, filepath.Join(root, "commands", "demo.md"), "newcomer")
			if err := observation.revalidate(); err == nil {
				t.Fatal("late destination appearance accepted")
			}
			assertObservedTestBytes(t, root, observedCommand, "newcomer")
		})
	}
}

func TestArtifactObservationRejectsHardlink(t *testing.T) {
	root := t.TempDir()
	original := filepath.Join(root, "commands", "original.md")
	mustWriteRepoFile(t, original, "foreign")
	if err := os.Link(original, filepath.Join(root, "commands", "demo.md")); err != nil {
		t.Fatal(err)
	}
	assertObservationRefused(t, root)
	assertObservedTestBytes(t, root, "commands/original.md", "foreign")
}

func TestArtifactObservationRejectsNonregularOrOversized(t *testing.T) {
	for _, oversized := range []bool{false, true} {
		t.Run(fmt.Sprint(oversized), func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "commands", "demo.md")
			if oversized {
				mustWriteRepoFile(t, path, "")
				if err := os.Truncate(path, maxObservedArtifactBytes+1); err != nil {
					t.Fatal(err)
				}
			} else if err := os.MkdirAll(path, 0755); err != nil {
				t.Fatal(err)
			}
			assertObservationRefused(t, root)
		})
	}
}

func TestArtifactObservationRejectsSymlink(t *testing.T) {
	for _, leaf := range []bool{false, true} {
		t.Run(fmt.Sprint(leaf), func(t *testing.T) {
			root, outside := t.TempDir(), t.TempDir()
			original := filepath.Join(outside, "demo.md")
			mustWriteRepoFile(t, original, "foreign")
			if leaf {
				if err := os.Mkdir(filepath.Join(root, "commands"), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(original, filepath.Join(root, "commands", "demo.md")); err != nil {
					t.Fatal(err)
				}
			} else if err := os.Symlink(outside, filepath.Join(root, "commands")); err != nil {
				t.Fatal(err)
			}
			assertObservationRefused(t, root)
			assertObservedTestBytes(t, outside, "demo.md", "foreign")
		})
	}
}

func observedTestReceipts(t *testing.T, root string, paths ...string) map[string]domain.ArtifactFacts {
	t.Helper()
	project, err := openArtifactProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := project.close(); err != nil {
			t.Error(err)
		}
	}()
	result := make(map[string]domain.ArtifactFacts, len(paths))
	for _, path := range paths {
		observation, err := observeArtifact(project, path)
		if err != nil {
			t.Fatal(err)
		}
		if observation.facts == nil {
			_ = observation.close()
			t.Fatal("missing receipt fixture")
		}
		result[path] = *observation.facts
		if err := observation.close(); err != nil {
			t.Fatal(err)
		}
	}
	return result
}

func observeTestArtifact(t *testing.T, root string) (*heldArtifactProject, *artifactObservation) {
	t.Helper()
	project, err := openArtifactProject(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := project.close(); err != nil {
			t.Error(err)
		}
	})
	observation, err := observeArtifact(project, observedCommand)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := observation.close(); err != nil {
			t.Error(err)
		}
	})
	return project, observation
}

func assertObservationRefused(t *testing.T, root string) {
	t.Helper()
	project, err := openArtifactProject(root)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := project.close(); err != nil {
			t.Error(err)
		}
	}()
	observation, err := observeArtifact(project, observedCommand)
	if observation != nil {
		_ = observation.close()
	}
	if err == nil || observation != nil {
		t.Fatalf("unsafe observation admitted: %v", err)
	}
}

func assertObservedTestBytes(t *testing.T, root, path, want string) {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
	if err != nil || !bytes.Equal(body, []byte(want)) {
		t.Fatalf("%q changed: %q, %v", path, body, err)
	}
}
