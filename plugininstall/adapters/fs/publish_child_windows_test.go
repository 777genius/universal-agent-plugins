//go:build windows

package fs

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

func TestPublishFileAtomicWindowsHeldParentAllowsChildOperationsButNoReplaceRefusesCollision(t *testing.T) {
	dir := t.TempDir()
	stage, err := createStagedFile(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if stage != nil {
			if err := stage.close(stage.committed); err != nil {
				t.Error(err)
			}
		}
	}()
	if err := writeStagedFile(stage.file, strings.NewReader("new"), 3, 0o755); err != nil {
		t.Fatal(err)
	}
	child := filepath.Join(dir, "plugin.exe")
	moved := filepath.Join(dir, "moved.exe")
	createChild := func() {
		t.Helper()
		name, err := publicationPathUTF16(child)
		if err != nil {
			t.Fatal(err)
		}
		handle, err := windows.CreateFile(name, windows.GENERIC_WRITE,
			windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
			nil, windows.CREATE_NEW, windows.FILE_ATTRIBUTE_NORMAL, 0)
		if err != nil {
			t.Fatalf("CREATE_NEW child while parent handle is held: %v", err)
		}
		file := os.NewFile(uintptr(handle), child)
		_, writeErr := file.WriteString("foreign")
		if err := errors.Join(writeErr, file.Close()); err != nil {
			t.Fatal(err)
		}
	}
	// Parent-object sharing is not a recursive child namespace lock. Exercise
	// actual child operations, rather than another open of the parent object.
	createChild()
	if err := os.Rename(child, moved); err != nil {
		t.Fatalf("rename child while parent handle is held: %v", err)
	}
	if err := os.Remove(moved); err != nil {
		t.Fatalf("delete child while parent handle is held: %v", err)
	}
	createChild()
	if err := stage.publish("plugin.exe", false); !errors.Is(err, windows.STATUS_OBJECT_NAME_COLLISION) {
		t.Fatalf("no-replace publication did not refuse the actual child creator: %v", err)
	}
	if stage.committed {
		t.Fatal("refused collision was marked committed")
	}
	if err := stage.close(false); err != nil {
		stage = nil
		t.Fatal(err)
	}
	stage = nil
	body, err := os.ReadFile(child)
	if err != nil || string(body) != "foreign" {
		t.Fatalf("concurrently created child changed: %q %v", body, err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "plugin.exe" {
		t.Fatalf("collision cleanup left unexpected residue: %v %v", entries, err)
	}
}
