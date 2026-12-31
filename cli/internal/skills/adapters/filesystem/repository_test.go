package filesystem

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/777genius/plugin-kit-ai/cli/internal/skills/domain"
)

func TestCommandLineQuotesShellUnsafeArgs(t *testing.T) {
	t.Parallel()

	got := CommandLine(domain.SkillSpec{Command: "python", Args: []string{"-m", "demo tool", "O'Reilly"}})
	want := "python -m 'demo tool' 'O'\\''Reilly'"
	if got != want {
		t.Fatalf("command line = %q, want %q", got, want)
	}
}

func TestArtifactInventoryDoesNotAdoptGeneratedShape(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	const skill = "generated/skills/claude/demo/SKILL.md"
	const command = "commands/demo.md"
	mustWriteRepoFile(t, filepath.Join(root, filepath.FromSlash(skill)), "# demo\n")
	mustWriteRepoFile(t, filepath.Join(root, filepath.FromSlash(command)), "generated marker\n")
	batch, err := prepareObservedArtifactBatch(root, nil, []string{skill, command}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := batch.close(); err != nil {
			t.Error(err)
		}
	}()
	for _, step := range batch.steps {
		if step.Mutation != domain.ArtifactUnchanged {
			t.Fatalf("unowned artifact admitted: %+v", step)
		}
	}
	assertObservedTestBytes(t, root, skill, "# demo\n")
	assertObservedTestBytes(t, root, command, "generated marker\n")
}

func mustWriteRepoFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestArtifactBatchRefusesInvalidPathBeforeMutation(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	const valid = "commands/demo.md"
	artifacts := []domain.Artifact{
		{RelPath: valid, Content: []byte("generated")},
		{RelPath: "../foreign.md", Content: []byte("bad")},
	}
	if batch, err := prepareObservedArtifactBatch(root, artifacts, nil, nil); err == nil || batch != nil {
		t.Fatal("accepted invalid write")
	}
	if _, err := os.Stat(filepath.Join(root, valid)); !os.IsNotExist(err) {
		t.Fatalf("valid file changed before batch refusal: %v", err)
	}
	mustWriteRepoFile(t, filepath.Join(root, valid), "original")
	if batch, err := prepareObservedArtifactBatch(root, nil, []string{valid, "generated/skills/claude/demo/notes.md"}, nil); err == nil || batch != nil {
		t.Fatal("accepted invalid removal")
	}
	body, err := os.ReadFile(filepath.Join(root, valid))
	if err != nil || string(body) != "original" {
		t.Fatalf("original changed before batch refusal: %q, %v", body, err)
	}
}
