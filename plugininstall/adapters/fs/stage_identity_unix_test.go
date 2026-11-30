//go:build !windows

package fs

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPublishFileAtomicUsesHeldStagingDirectoryAfterNameReplacement(t *testing.T) {
	for _, replace := range []bool{false, true} {
		name := "exclusive"
		if replace {
			name = "replace"
		}
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			dest := filepath.Join(dir, "plugin")
			if replace {
				if err := os.WriteFile(dest, []byte("old"), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			var displaced, foreign string
			reader := publishReader{func(p []byte) (int, error) {
				candidates, err := filepath.Glob(filepath.Join(dir, ".plugin-kit-ai-install-*"))
				if err != nil {
					return 0, err
				}
				if len(candidates) != 1 {
					t.Fatalf("stage fixture count %d", len(candidates))
				}
				foreign = candidates[0]
				displaced = foreign + ".displaced"
				if err := os.Rename(foreign, displaced); err != nil {
					return 0, err
				}
				if err := os.Mkdir(foreign, 0o700); err != nil {
					return 0, err
				}
				if err := os.WriteFile(filepath.Join(foreign, "payload"), []byte("foreign"), 0o600); err != nil {
					return 0, err
				}
				return copy(p, "new"), io.EOF
			}}
			if err := (OS{}).PublishFileAtomic(context.Background(), dir, "plugin", reader, 3, 0o755, replace); err != nil {
				t.Fatalf("held-directory publication should use the original staged object: %v", err)
			}
			got, err := os.ReadFile(dest)
			if err != nil || string(got) != "new" {
				t.Fatalf("published bytes = %q %v", got, err)
			}
			got, err = os.ReadFile(filepath.Join(foreign, "payload"))
			if err != nil || string(got) != "foreign" {
				t.Fatalf("foreign staging tree changed: %q %v", got, err)
			}
			if _, err := os.Stat(filepath.Join(displaced, "payload")); !os.IsNotExist(err) {
				t.Fatalf("original staging payload was not cleaned through its held directory: %v", err)
			}
			if _, err := os.Stat(displaced); err != nil {
				t.Fatalf("renamed empty original directory should be preserved: %v", err)
			}
		})
	}
}

func TestPublishFileAtomicRejectsSharedWritableParentWithoutStickyBit(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o777); err != nil {
		t.Fatal(err)
	}
	err := (OS{}).PublishFileAtomic(context.Background(), dir, "plugin", strings.NewReader("new"), 3, 0o755, false)
	if err == nil || !strings.Contains(err.Error(), "group/world writable") {
		t.Fatalf("unsafe staging parent accepted: %v", err)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
}
