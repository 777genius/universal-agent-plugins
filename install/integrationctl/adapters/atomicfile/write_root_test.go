package atomicfile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteRootCreatesReplacesAndRejectsUnsafeNames(t *testing.T) {
	parent := t.TempDir()
	root, err := os.OpenRoot(parent)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	}()
	for _, body := range []string{"old complete bytes", "new complete bytes"} {
		if err := WriteRoot(root, "receipt.json", []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := root.ReadFile("receipt.json")
		if err != nil || string(got) != body {
			t.Fatalf("rooted receipt differs: %q %v", got, err)
		}
	}
	for _, name := range []string{"", ".", "..", "../escape", "nested/receipt", `nested\receipt`, "receipt:stream"} {
		if err := WriteRoot(root, name, []byte("must not write"), 0o600); err == nil {
			t.Fatalf("unsafe rooted filename accepted: %q", name)
		}
	}
	if err := WriteRoot(nil, "receipt.json", nil, 0o600); err == nil {
		t.Fatal("nil root accepted")
	}
	if err := root.Mkdir("directory", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := WriteRoot(root, "directory", nil, 0o600); err == nil {
		t.Fatal("directory target accepted")
	}
	if err := root.Remove("directory"); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(parent)
	if err != nil || len(entries) != 1 || entries[0].Name() != "receipt.json" {
		t.Fatalf("unexpected rooted publication residue: %v %v", entries, err)
	}
}

func TestWriteRootClosedCapabilityDoesNotFallBackToPath(t *testing.T) {
	parent := t.TempDir()
	path := filepath.Join(parent, "receipt.json")
	if err := os.WriteFile(path, []byte("protected"), 0o600); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(parent)
	if err != nil {
		t.Fatal(err)
	}
	if err := root.Close(); err != nil {
		t.Fatal(err)
	}
	if err := WriteRoot(root, "receipt.json", []byte("must not replace"), 0o600); err == nil {
		t.Fatal("closed root silently fell back to pathname publication")
	}
	body, err := os.ReadFile(path)
	if err != nil || string(body) != "protected" {
		t.Fatalf("protected receipt changed: %q %v", body, err)
	}
}
