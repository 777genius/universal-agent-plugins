//go:build !windows

package fs

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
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
			err = (OS{}).PublishFileAtomic(context.Background(), dir, "plugin", reader, 3, 0o755, replace)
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

func TestPublishFileAtomicReportsCommittedDirectorySyncFailure(t *testing.T) {
	canonical, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(canonical, dir); err != nil {
		t.Fatal(err)
	}
	stage, err := createStagedFile(dir)
	if err != nil {
		t.Fatal(err)
	}
	if stage.syncParentFunc == nil {
		t.Fatal("Unix staged publication must retain its parent-directory sync")
	}
	syncErr := errors.New("injected directory sync failure")
	syncCalls := 0
	stage.syncParentFunc = func() error {
		syncCalls++
		return syncErr
	}

	err = publishStagedFile(context.Background(), stage, dir, "plugin",
		strings.NewReader("new"), 3, 0o755, false)
	var committed *domain.CommittedPublicationError
	if !errors.As(err, &committed) || committed.Destination != filepath.Join(canonical, "plugin") ||
		committed.RequestedPath != filepath.Join(dir, "plugin") || !errors.Is(err, syncErr) {
		t.Fatalf("expected committed outcome carrying directory sync failure, got %T %v", err, err)
	}
	if syncCalls != 1 || !stage.committed {
		t.Fatalf("directory sync calls=%d committed=%v", syncCalls, stage.committed)
	}
	got, readErr := os.ReadFile(filepath.Join(dir, "plugin"))
	if readErr != nil || string(got) != "new" {
		t.Fatalf("committed bytes: %q %v", got, readErr)
	}
	entries, readErr := os.ReadDir(dir)
	if readErr != nil || len(entries) != 1 || entries[0].Name() != "plugin" {
		t.Fatalf("unexpected staging residue: %v %v", entries, readErr)
	}
}
