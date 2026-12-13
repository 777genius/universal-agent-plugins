//go:build linux || darwin || windows

package atomicfile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMoveVerifiedFileExclusiveLifecycle(t *testing.T) {
	base := t.TempDir()
	from, to := filepath.Join(base, "source"), filepath.Join(base, "target")
	for _, dir := range []string{from, to} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	old, dest := filepath.Join(from, "old"), filepath.Join(to, "new")
	writeMoveFixture(t, old, "original")
	writeMoveFixture(t, dest, "foreign")
	src, target := openMoveFixture(t, from), openMoveFixture(t, to)
	original := openMoveFixture(t, old)
	if err := MoveVerifiedFileExclusive(src, "old", original, target, "new"); err == nil {
		t.Fatal("exclusive move overwrote a destination")
	}
	assertMoveFixture(t, old, "original")
	assertMoveFixture(t, dest, "foreign")
	if err := os.Remove(dest); err != nil {
		t.Fatal(err)
	}
	if err := MoveVerifiedFileExclusive(src, "old", original, target, "new"); err != nil {
		t.Fatal(err)
	}
	assertMoveFixture(t, dest, "original")
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatal("original name still exists", err)
	}
	if err := MoveVerifiedFileExclusive(target, "new", original, src, "old"); err != nil {
		t.Fatal(err)
	}
	assertMoveFixture(t, old, "original")
}

func TestMoveVerifiedFileExclusiveRefusesDifferentObject(t *testing.T) {
	root := t.TempDir()
	old, replacement := filepath.Join(root, "old"), filepath.Join(root, "replacement")
	writeMoveFixture(t, old, "same bytes")
	writeMoveFixture(t, replacement, "same bytes")
	parent, original := openMoveFixture(t, root), openMoveFixture(t, old)
	if err := MoveVerifiedFileExclusive(parent, "replacement", original, parent, "backup"); err == nil {
		t.Fatal("same-byte foreign object accepted")
	}
	assertMoveFixture(t, old, "same bytes")
	assertMoveFixture(t, replacement, "same bytes")
	if _, err := os.Stat(filepath.Join(root, "backup")); !os.IsNotExist(err) {
		t.Fatal("unexpected backup", err)
	}
}

func writeMoveFixture(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
}

func assertMoveFixture(t *testing.T, path, expected string) {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil || string(body) != expected {
		t.Fatalf("file changed: %q %v", body, err)
	}
}
