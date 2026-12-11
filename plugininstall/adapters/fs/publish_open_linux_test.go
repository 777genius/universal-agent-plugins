//go:build linux

package fs

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPublishFileAtomicSearchableUnreadableAncestor(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("requires an unprivileged user to enforce directory read permissions")
	}
	ancestor := filepath.Join(t.TempDir(), "ancestor")
	dir := filepath.Join(ancestor, "install")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(ancestor, 0o100); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(ancestor, 0o700); err != nil {
			t.Error(err)
		}
	})
	if _, err := os.ReadDir(ancestor); !os.IsPermission(err) {
		t.Fatalf("fixture must be searchable but unreadable: %v", err)
	}
	if err := (OS{}).PublishFileAtomic(context.Background(), dir, "plugin", strings.NewReader("new"), 3, 0o755, false); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "plugin"))
	if err != nil || string(got) != "new" {
		t.Fatalf("published bytes: %q %v", got, err)
	}
}
