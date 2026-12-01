//go:build linux

package pluginkitairepo_test

import (
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

// Retain the old inode so replacement fixtures cannot immediately reuse it.
// This proves distinct-inode refusal, not detection of every inode-ABA event.
func projectNativeFixtureRetainInode(t *testing.T, path string) os.FileInfo {
	t.Helper()
	before, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path, filepath.Join(t.TempDir(), "retained-inode")); err != nil {
		t.Fatal(err)
	}
	return before
}

func projectNativeFixtureRequireReplacement(t *testing.T, before os.FileInfo, path string) {
	t.Helper()
	after, err := os.Lstat(path)
	if err != nil || os.SameFile(before, after) {
		t.Fatal("fixture did not establish a distinct replacement inode", err)
	}
}

// Metadata snapshots cannot reveal a restored mutation within the same clock
// tick. Observe a strictly later ctime on a separate same-filesystem marker
// before mutating the target. No target timestamp is forged and no fixed sleep
// is assumed. The original refusal assertions still check real metadata drift.
func projectNativeFixtureLaterTick(t *testing.T, path string) {
	t.Helper()
	var before syscall.Stat_t
	if err := syscall.Lstat(path, &before); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(t.TempDir(), "filesystem-tick")
	if err := os.WriteFile(marker, nil, 0600); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for {
		if err := os.Chmod(marker, 0600); err != nil {
			t.Fatal(err)
		}
		var current syscall.Stat_t
		if err := syscall.Lstat(marker, &current); err != nil {
			t.Fatal(err)
		}
		if current.Dev != before.Dev {
			t.Fatal("filesystem tick marker is on a different device")
		}
		if current.Ctim.Sec > before.Ctim.Sec || (current.Ctim.Sec == before.Ctim.Sec && current.Ctim.Nsec > before.Ctim.Nsec) {
			return
		}
		if !time.Now().Before(deadline) {
			t.Fatal("filesystem ctime did not advance within fixture deadline")
		}
		runtime.Gosched()
	}
}
