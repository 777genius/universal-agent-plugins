//go:build !windows

package processlock

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestMutationLockRejectsFIFOWithoutBlocking(t *testing.T) {
	lock := Lock{Path: filepath.Join(t.TempDir(), "mutation.lock")}
	if err := unix.Mkfifo(lock.Path, 0o600); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		release, err := lock.Acquire(context.Background())
		if release != nil {
			_ = release()
		}
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("FIFO accepted as lock")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("FIFO blocked mutation lock")
	}
}

func TestMutationLockParentRejectsSubstitutedFIFO(t *testing.T) {
	path := filepath.Join(t.TempDir(), "parent")
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(path); err != nil || !info.IsDir() {
		t.Fatalf("inspect parent: %v", err)
	}
	// Model replacement after the caller's successful Lstat, immediately
	// before the shared parent opener used by all acquisition paths.
	if err := os.Rename(path, path+".original"); err != nil {
		t.Fatal(err)
	}
	if err := unix.Mkfifo(path, 0o600); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		file, err := openLockParentDirectory(path)
		if file != nil {
			_ = file.Close()
		}
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("substituted FIFO accepted as parent")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("substituted FIFO blocked parent open")
	}
}
