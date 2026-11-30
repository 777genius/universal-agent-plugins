//go:build !windows

package fs

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/777genius/plugin-kit-ai/plugininstall/domain"
)

func TestPublishFileAtomicReportsCommittedCleanupFailure(t *testing.T) {
	for _, replace := range []bool{false, true} {
		name := "exclusive"
		if replace {
			name = "replace"
		}
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			canonical, err := filepath.EvalSymlinks(dir)
			if err != nil {
				t.Fatal(err)
			}
			dest := filepath.Join(canonical, "plugin")
			if replace {
				if err := os.WriteFile(dest, []byte("old"), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			var sentinel string
			reader := publishReader{func(p []byte) (int, error) {
				entries, err := filepath.Glob(filepath.Join(dir, ".plugin-kit-ai-install-*"))
				if err != nil || len(entries) != 1 {
					t.Fatalf("stage: %v %v", entries, err)
				}
				sentinel = filepath.Join(entries[0], "unrelated")
				if err := os.WriteFile(sentinel, []byte("foreign"), 0o600); err != nil {
					return 0, err
				}
				return copy(p, "new"), io.EOF
			}}
			err := (OS{}).PublishFileAtomic(context.Background(), dir, "plugin", reader, 3, 0o755, replace)
			var committed *domain.CommittedPublicationError
			if !errors.As(err, &committed) || committed.Destination != dest {
				t.Errorf("expected distinct committed outcome for %s, got %T %v", dest, err, err)
			}
			for path, want := range map[string]string{dest: "new", sentinel: "foreign"} {
				got, err := os.ReadFile(path)
				if err != nil || string(got) != want {
					t.Fatalf("bytes at %s: %q %v, want %q", path, got, err, want)
				}
			}
		})
	}
}
