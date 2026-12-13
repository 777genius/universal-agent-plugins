package fs

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type publishReader struct {
	read func([]byte) (int, error)
}

func (r publishReader) Read(p []byte) (int, error) { return r.read(p) }

func TestPublishFileAtomicPreservesOldOnFailure(t *testing.T) {
	for _, scenario := range []string{"reader-error", "short", "long", "cancel"} {
		t.Run(scenario, func(t *testing.T) {
			dir := t.TempDir()
			preparePublicationTestDirectory(t, dir)
			target := filepath.Join(dir, "plugin")
			if err := os.WriteFile(target, []byte("old"), 0o700); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var reader io.Reader
			switch scenario {
			case "reader-error":
				reader = publishReader{func([]byte) (int, error) { return 0, errors.New("read failed") }}
			case "short":
				reader = strings.NewReader("x")
			case "long":
				reader = strings.NewReader("new extra")
			case "cancel":
				reader = publishReader{func(p []byte) (int, error) {
					cancel()
					return copy(p, "new"), io.EOF
				}}
			}
			if err := (OS{}).PublishFileAtomic(ctx, dir, "plugin", reader, 3, 0o755, true); err == nil {
				t.Fatal("unexpected successful publication")
			}
			got, err := os.ReadFile(target)
			if err != nil || string(got) != "old" {
				t.Fatalf("old file lost: %q %v", got, err)
			}
			entries, err := os.ReadDir(dir)
			if err != nil || len(entries) != 1 {
				t.Fatalf("unexpected staging residue: %v %v", entries, err)
			}
		})
	}
}

func TestPublishFileAtomicExclusiveConcurrentCreator(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "plugin")
	reader := publishReader{func(p []byte) (int, error) {
		if err := os.WriteFile(target, []byte("foreign"), 0o600); err != nil {
			return 0, err
		}
		return copy(p, "new"), io.EOF
	}}
	if err := (OS{}).PublishFileAtomic(context.Background(), dir, "plugin", reader, 3, 0o755, false); err == nil {
		t.Fatal("exclusive installation overwrote concurrent creator")
	}
	got, err := os.ReadFile(target)
	if err != nil || string(got) != "foreign" {
		t.Fatalf("foreign file changed: %q %v", got, err)
	}
}

func TestPublishFileAtomicSuccessAndReplace(t *testing.T) {
	dir := t.TempDir()
	preparePublicationTestDirectory(t, dir)
	fs := OS{}
	for _, tc := range []struct {
		body    string
		replace bool
	}{{"old", false}, {"new", true}} {
		if err := fs.PublishFileAtomic(context.Background(), dir, "plugin", strings.NewReader(tc.body), int64(len(tc.body)), 0o755, tc.replace); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join(dir, "plugin"))
		if err != nil || string(got) != tc.body {
			t.Fatalf("publication = %q %v", got, err)
		}
	}
}
