//go:build windows

package fs

import (
	"context"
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
