package fs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerifyOwnedStageRejectsSubstitutedNameAfterClose(t *testing.T) {
	dir := t.TempDir()
	file, err := os.CreateTemp(dir, ".plugin-kit-ai-install-*")
	if err != nil {
		t.Fatal(err)
	}
	path := file.Name()
	identity, err := file.Stat()
	if err != nil {
		_ = file.Close()
		t.Fatal(err)
	}
	if err := writeStagedFile(file, strings.NewReader("new"), 3, 0o755); err != nil {
		_ = file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	displaced := path + ".saved"
	if err := os.Rename(path, displaced); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("foreign"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := verifyOwnedStage(path, identity); err == nil {
		t.Fatal("substituted staged name was accepted")
	}
	for name, want := range map[string]string{path: "foreign", displaced: "new"} {
		got, err := os.ReadFile(name)
		if err != nil || string(got) != want {
			t.Fatalf("bytes at %s: %q %v, want %q", name, got, err, want)
		}
	}
	if filepath.Base(displaced) == "" {
		t.Fatal("unreachable")
	}
}
