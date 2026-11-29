//go:build !windows

package fs

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestPublishFileAtomicRejectsSubstitutedStage(t *testing.T) {
	for _, replace := range []bool{false, true} {
		name := "exclusive"
		if replace {
			name = "replace"
		}
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			dest := filepath.Join(dir, "plugin")
			if replace {
				if err := os.WriteFile(dest, []byte("old"), 0700); err != nil {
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
				displaced = filepath.Join(dir, "displaced")
				if err := os.Rename(foreign, displaced); err != nil {
					return 0, err
				}
				if err := os.WriteFile(foreign, []byte("foreign"), 0600); err != nil {
					return 0, err
				}
				return copy(p, "new"), io.EOF
			}}
			err := (OS{}).PublishFileAtomic(context.Background(), dir, "plugin", reader, 3, 0755, replace)
			if err == nil {
				t.Error("publication accepted an inode other than the staged verified file")
			}
			got, readErr := os.ReadFile(dest)
			if replace {
				if readErr != nil || string(got) != "old" {
					t.Errorf("old target lost: %q %v", got, readErr)
				}
			} else if !os.IsNotExist(readErr) {
				t.Errorf("unexpected fresh target: %q %v", got, readErr)
			}
			got, readErr = os.ReadFile(foreign)
			if readErr != nil || string(got) != "foreign" {
				t.Errorf("foreign staging path changed: %q %v", got, readErr)
			}
			got, readErr = os.ReadFile(displaced)
			if readErr != nil || string(got) != "new" {
				t.Errorf("displaced staging file changed: %q %v", got, readErr)
			}
		})
	}
}
