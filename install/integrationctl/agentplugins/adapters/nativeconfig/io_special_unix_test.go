//go:build !windows

package nativeconfig

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// A FIFO planted where a client config belongs must be refused, not block the
// installer (open without O_NONBLOCK waits for a writer forever).
func TestReadNoFollowRefusesFIFOWithoutHanging(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "mcp.json")
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Skipf("mkfifo unavailable: %v", err)
	}
	done := make(chan error, 1)
	go func() {
		_, _, _, err := osFiles{}.ReadNoFollow(path)
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "regular file") {
			t.Fatalf("err = %v, want a regular-file refusal naming the path", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("ReadNoFollow blocked on a FIFO")
	}
}

func TestReadNoFollowExplainsSymbolicLinkConfigs(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	target := filepath.Join(dir, "real.json")
	if err := os.WriteFile(target, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "mcp.json")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	_, _, _, err := osFiles{}.ReadNoFollow(link)
	if err == nil || !strings.Contains(err.Error(), "symbolic link") || !strings.Contains(err.Error(), link) {
		t.Fatalf("err = %v, want an explanation naming the link", err)
	}
}
