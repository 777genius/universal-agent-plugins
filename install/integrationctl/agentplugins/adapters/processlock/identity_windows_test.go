//go:build windows

package processlock

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMutationLockWindowsLongPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), strings.Repeat("long-parent-", 12), strings.Repeat("second-parent-", 12), "unicode-é-插件", "mutation.lock")
	lock := Lock{Path: path}
	for _, acquire := range []func(context.Context) (func() error, error){
		func(ctx context.Context) (func() error, error) { return lock.Acquire(ctx) },
		func(ctx context.Context) (func() error, error) { return lock.AcquireReadOnly(ctx) },
	} {
		release, err := acquire(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if err := release(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMutationLockWindowsCannotRenameLiveLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mutation.lock")
	lock := Lock{Path: path}
	release, err := lock.Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = release() }()
	if err := os.Rename(path, path+".moved"); err == nil {
		t.Fatal("live lock could be renamed away from the cooperating lock path")
	}
	if err := release(); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path, path+".moved"); err != nil {
		t.Fatalf("released lock could not be renamed: %v", err)
	}
}
