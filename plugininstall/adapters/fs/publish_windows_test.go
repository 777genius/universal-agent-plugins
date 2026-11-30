//go:build windows

package fs

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestPublishFileAtomicWindowsSharingFailureKeepsOld(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "plugin.exe")
	if err := os.WriteFile(target, []byte("old"), 0o700); err != nil {
		t.Fatal(err)
	}
	name, err := syscall.UTF16PtrFromString(target)
	if err != nil {
		t.Fatal(err)
	}
	reader, err := syscall.CreateFile(name, syscall.GENERIC_READ, syscall.FILE_SHARE_READ,
		nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	err = (OS{}).PublishFileAtomic(context.Background(), dir, "plugin.exe", strings.NewReader("new"), 3, 0o755, true)
	if closeErr := syscall.CloseHandle(reader); closeErr != nil {
		t.Fatal(closeErr)
	}
	if err == nil {
		t.Fatal("replacement unexpectedly succeeded despite denied delete sharing")
	}
	got, err := os.ReadFile(target)
	if err != nil || string(got) != "old" {
		t.Fatalf("old executable changed: %q %v", got, err)
	}
}

func TestPublishFileAtomicWindowsStageHandleRetainsCustody(t *testing.T) {
	dir := t.TempDir()
	reader := publishReader{func(p []byte) (int, error) {
		candidates, err := filepath.Glob(filepath.Join(dir, ".plugin-kit-ai-install-*"))
		if err != nil {
			return 0, err
		}
		if len(candidates) != 1 {
			t.Fatalf("staged file count %d", len(candidates))
		}
		if err := os.Rename(candidates[0], candidates[0]+".moved"); err == nil {
			t.Fatal("another process renamed an open staged file")
		}
		if err := os.WriteFile(candidates[0], []byte("foreign"), 0o600); err == nil {
			t.Fatal("another process modified an open staged file")
		}
		return copy(p, "new"), io.EOF
	}}
	if err := (OS{}).PublishFileAtomic(context.Background(), dir, "plugin", reader, 3, 0o755, false); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(dir, "plugin"))
	if err != nil || string(body) != "new" {
		t.Fatalf("published bytes: %q %v", body, err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("unexpected staging residue: %v %v", entries, err)
	}
}

func TestPublishFileAtomicWindowsSingleCharacterDestination(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct {
		body    string
		replace bool
	}{{"old", false}, {"new", true}} {
		if err := (OS{}).PublishFileAtomic(context.Background(), dir, "x", strings.NewReader(tc.body), 3, 0o755, tc.replace); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join(dir, "x"))
		if err != nil || string(got) != tc.body {
			t.Fatalf("published bytes: %q %v", got, err)
		}
	}
}
