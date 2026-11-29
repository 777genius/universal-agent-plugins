//go:build !windows

package processlock

import (
	"context"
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
