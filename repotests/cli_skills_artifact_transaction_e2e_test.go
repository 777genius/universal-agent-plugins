package pluginkitairepo_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPluginKitAISkillsArtifactTransactionPreservesForeign(t *testing.T) {
	bin := buildPluginKitAI(t)
	isolatedLegacySkillsHome(t)
	root := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), bin, args...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	run("skills", "init", "demo", "--output", root, "--template", "docs-only")
	generate := []string{"skills", "generate", root, "--target", "all"}
	run(generate...)
	claude := filepath.Join(root, "generated", "skills", "claude", "demo", "SKILL.md")
	codex := filepath.Join(root, "generated", "skills", "codex", "demo", "SKILL.md")
	foreign := filepath.Join(root, "generated", "skills", "claude", "ghost", "SKILL.md")
	side := filepath.Join(filepath.Dir(claude), "notes.md")
	mustWriteFile(t, foreign, "foreign skill bytes\n")
	mustWriteFile(t, side, "foreign side bytes\n")
	original := readSkillsTransactionFile(t, claude)
	run(generate...)
	if !bytes.Equal(original, readSkillsTransactionFile(t, claude)) {
		t.Fatal("repeat generation changed original artifact")
	}

	source := filepath.Join(root, "skills", "demo", "SKILL.md")
	body := readSkillsTransactionFile(t, source)
	updated := bytes.Replace(body, []byte("## Constraints"), []byte("## Constraints\n\nUpdated source."), 1)
	if bytes.Equal(updated, body) {
		t.Fatal("fixture source did not change")
	}
	if err := os.WriteFile(source, updated, 0644); err != nil {
		t.Fatal(err)
	}
	run(generate...)
	changed := readSkillsTransactionFile(t, claude)
	if bytes.Equal(changed, original) {
		t.Fatal("owned artifact did not update")
	}
	ownedCodex := readSkillsTransactionFile(t, codex)
	if err := os.WriteFile(claude, []byte("user edit\n"), 0644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), bin, generate...)
	output, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(output), "artifact") {
		t.Fatalf("edited owned artifact did not fail closed: %v\n%s", err, output)
	}
	if string(readSkillsTransactionFile(t, claude)) != "user edit\n" ||
		!bytes.Equal(ownedCodex, readSkillsTransactionFile(t, codex)) {
		t.Fatal("refusal changed user bytes or another target")
	}
	// Restore the same owned file in place, not a new object with equal bytes.
	if err := os.WriteFile(claude, changed, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(source); err != nil {
		t.Fatal(err)
	}
	run(generate...)
	for _, path := range []string{claude, codex} {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatalf("owned stale artifact remains: %s: %v", path, err)
		}
	}
	if string(readSkillsTransactionFile(t, foreign)) != "foreign skill bytes\n" ||
		string(readSkillsTransactionFile(t, side)) != "foreign side bytes\n" {
		t.Fatal("stale cleanup deleted foreign content")
	}
	if _, err := os.Lstat(filepath.Dir(codex)); !os.IsNotExist(err) {
		t.Fatalf("owned empty directory not retired: %v", err)
	}
	run(generate...)
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".uap-skills-stage-") {
			t.Fatal("settled CLI transaction left staging")
		}
	}
}

func readSkillsTransactionFile(t *testing.T, path string) []byte {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return body
}
