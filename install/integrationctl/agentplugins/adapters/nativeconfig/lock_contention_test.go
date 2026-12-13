package nativeconfig

import (
	"errors"
	"path/filepath"
	"testing"
	"time"
)

// The kernel lock really serializes two holders of the same lock file (flock
// binds to the open file description and LockFileEx to the handle, so this
// reproduces cross-process contention inside one process on every OS), and a
// holder that never lets go ends in ErrLockTimeout naming the file.
func TestNativeConfigLockContentionTimesOutThenAcquiresAfterRelease(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "mcp.json.agentplugins.lock")
	release, err := lockNativeConfigWithin(path, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lockNativeConfigWithin(path, 150*time.Millisecond); !errors.Is(err, ErrLockTimeout) {
		t.Fatalf("second holder err = %v, want ErrLockTimeout", err)
	}
	if err := release(); err != nil {
		t.Fatal(err)
	}
	again, err := lockNativeConfigWithin(path, time.Second)
	if err != nil {
		t.Fatalf("lock was not released: %v", err)
	}
	if err := again(); err != nil {
		t.Fatal(err)
	}
}
