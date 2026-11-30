//go:build !windows

package fs

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func TestPublishFileAtomicStickyReplacementPolicy(t *testing.T) {
	for _, tc := range []struct {
		name   string
		parent unix.Stat_t
		target unix.Stat_t
		want   bool
	}{
		{"private foreign regular", unix.Stat_t{Mode: 0o700}, unix.Stat_t{Mode: unix.S_IFREG, Uid: 1002}, true},
		{"sticky own regular", unix.Stat_t{Mode: 0o1777}, unix.Stat_t{Mode: unix.S_IFREG, Uid: 1001}, true},
		{"sticky root regular", unix.Stat_t{Mode: 0o1777}, unix.Stat_t{Mode: unix.S_IFREG, Uid: 0}, true},
		{"sticky foreign regular", unix.Stat_t{Mode: 0o1777}, unix.Stat_t{Mode: unix.S_IFREG, Uid: 1002}, false},
		{"sticky own symlink", unix.Stat_t{Mode: 0o1777}, unix.Stat_t{Mode: unix.S_IFLNK, Uid: 1001}, false},
		{"private special file", unix.Stat_t{Mode: 0o700}, unix.Stat_t{Mode: unix.S_IFIFO, Uid: 1001}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateUnixReplacementTarget(tc.parent, tc.target, 1001); (err == nil) != tc.want {
				t.Fatalf("replacement policy: %v, want allowed=%v", err, tc.want)
			}
		})
	}
}

func TestPublishFileAtomicRefusesForeignTargetInStickyDirectory(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("real foreign-owner fixture requires root")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, os.ModeSticky|0o777); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, "plugin")
	if err := os.WriteFile(target, []byte("foreign"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chown(target, 65534, 65534); err != nil {
		t.Fatal(err)
	}
	err := (OS{}).PublishFileAtomic(context.Background(), dir, "plugin", strings.NewReader("new"), 3, 0o755, true)
	if err == nil || !strings.Contains(err.Error(), "untrusted owner") {
		t.Errorf("foreign target was not refused: %v", err)
	}
	got, err := os.ReadFile(target)
	if err != nil || string(got) != "foreign" {
		t.Fatalf("foreign bytes changed: %q %v", got, err)
	}
}
