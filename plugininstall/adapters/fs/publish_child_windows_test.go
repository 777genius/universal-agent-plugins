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

func TestPublishFileAtomicWindowsChildSharingBoundariesPreserveNoReplaceDestination(t *testing.T) {
	dir := t.TempDir()
	protected := filepath.Join(dir, "plugin.exe")
	created := filepath.Join(dir, "create.exe")
	renameSource := filepath.Join(dir, "rename-source.exe")
	renameTarget := filepath.Join(dir, "rename-target.exe")
	deleted := filepath.Join(dir, "delete.exe")
	for path, body := range map[string]string{protected: "protected", renameSource: "rename", deleted: "delete"} {
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	requireBytes := func(path, want string) {
		t.Helper()
		body, err := os.ReadFile(path)
		if err != nil || string(body) != want {
			t.Fatalf("child state at %q: %q %v, want %q", path, body, err, want)
		}
	}
	requireAbsent := func(path string) {
		t.Helper()
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatalf("child must be absent at %q: %v", path, err)
		}
	}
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
	// Probe real sibling operations independently. Parent-object sharing may
	// allow them or refuse them with a sharing violation; neither result grants
	// authority to overwrite the independently protected destination.
	name, err := publicationPathUTF16(created)
	if err != nil {
		t.Fatal(err)
	}
	handle, err := windows.CreateFile(name, windows.GENERIC_WRITE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.CREATE_NEW, windows.FILE_ATTRIBUTE_NORMAL, 0)
	switch {
	case err == nil:
		file := os.NewFile(uintptr(handle), created)
		_, writeErr := file.WriteString("created")
		if err := errors.Join(writeErr, file.Close()); err != nil {
			t.Fatal(err)
		}
		requireBytes(created, "created")
		t.Log("CREATE_NEW child: succeeded")
	case errors.Is(err, windows.ERROR_SHARING_VIOLATION):
		requireAbsent(created)
		t.Log("CREATE_NEW child: ERROR_SHARING_VIOLATION")
	default:
		t.Fatalf("unexpected CREATE_NEW child error: %v", err)
	}
	if err := os.Rename(renameSource, renameTarget); err == nil {
		requireAbsent(renameSource)
		requireBytes(renameTarget, "rename")
		t.Log("rename child: succeeded")
	} else if errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
		requireBytes(renameSource, "rename")
		requireAbsent(renameTarget)
		t.Log("rename child: ERROR_SHARING_VIOLATION")
	} else {
		t.Fatalf("unexpected rename child error: %v", err)
	}
	if err := os.Remove(deleted); err == nil {
		requireAbsent(deleted)
		t.Log("delete child: succeeded")
	} else if errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
		requireBytes(deleted, "delete")
		t.Log("delete child: ERROR_SHARING_VIOLATION")
	} else {
		t.Fatalf("unexpected delete child error: %v", err)
	}
	if err := stage.publish("plugin.exe", false); !errors.Is(err, windows.STATUS_OBJECT_NAME_COLLISION) {
		t.Fatalf("no-replace publication did not refuse the protected destination: %v", err)
	}
	if stage.committed {
		t.Fatal("refused collision was marked committed")
	}
	requireBytes(protected, "protected")
	// Release publisher custody before removing any siblings retained by a
	// sharing refusal. A permitted refusal must not turn cleanup into a race.
	closeErr := stage.close(false)
	stage = nil
	if closeErr != nil {
		t.Fatal(closeErr)
	}
	for _, path := range []string{created, renameSource, renameTarget, deleted} {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
	}
	requireBytes(protected, "protected")
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "plugin.exe" {
		t.Fatalf("collision cleanup left unexpected residue: %v %v", entries, err)
	}
}
