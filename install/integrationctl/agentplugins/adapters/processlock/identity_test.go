package processlock

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestMutationLockRejectsHardlinkWithoutChangingForeignFile(t *testing.T) {
	root := t.TempDir()
	foreign := filepath.Join(root, "foreign")
	lock := Lock{Path: filepath.Join(root, "mutation.lock")}
	if err := os.WriteFile(foreign, []byte("foreign bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(foreign, lock.Path); err != nil {
		t.Skipf("host filesystem cannot create hardlinks: %v", err)
	}
	before, err := os.Stat(foreign)
	if err != nil {
		t.Fatal(err)
	}
	for _, readOnly := range []bool{false, true} {
		acquire := lock.Acquire
		if readOnly {
			acquire = lock.AcquireReadOnly
		}
		unlock, err := acquire(context.Background())
		if unlock != nil {
			_ = unlock()
		}
		if err == nil {
			t.Fatalf("hardlinked lock accepted (read-only=%v)", readOnly)
		}
		body, err := os.ReadFile(foreign)
		if err != nil || string(body) != "foreign bytes" {
			t.Fatalf("foreign bytes changed: %q %v", body, err)
		}
		after, err := os.Stat(foreign)
		if err != nil || after.Mode() != before.Mode() {
			t.Fatalf("foreign permissions changed: %v", err)
		}
	}
}

func TestMutationLockRejectsDirectoryTarget(t *testing.T) {
	root := t.TempDir()
	lock := Lock{Path: filepath.Join(root, "mutation.lock")}
	if err := os.Mkdir(lock.Path, 0o755); err != nil {
		t.Fatal(err)
	}
	if release, err := lock.Acquire(context.Background()); err == nil {
		_ = release()
		t.Fatal("directory accepted as mutation lock")
	}
}
