//go:build windows

package fs

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"golang.org/x/sys/windows"
)

func openWindowsDeleteParent(dir string) (windows.Handle, error) {
	name, err := publicationPathUTF16(dir)
	if err != nil {
		return 0, err
	}
	const deleteAccess = windows.DELETE | windows.FILE_READ_ATTRIBUTES | windows.SYNCHRONIZE
	return windows.CreateFile(name, deleteAccess,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
}

func TestPublishFileAtomicWindowsParentHandleRejectsIncompatibleDirectoryOpens(t *testing.T) {
	dir := t.TempDir()
	// A DELETE-capable open conflicts with retained parent rename custody.
	// Directory writes must stay shared for the publisher's native rename.
	writer, err := openWindowsDeleteParent(dir)
	if err != nil {
		t.Fatal(err)
	}
	if stage, err := createStagedFile(dir); err == nil {
		_ = stage.close(false)
		_ = windows.CloseHandle(writer)
		t.Fatal("publisher acquired a parent while a DELETE-capable handle held it")
	} else if !strings.Contains(err.Error(), "open install directory:") {
		_ = windows.CloseHandle(writer)
		t.Fatalf("publisher did not fail at the held parent open: %v", err)
	}
	if err := windows.CloseHandle(writer); err != nil {
		t.Fatal(err)
	}

	stage, err := createStagedFile(dir)
	if err != nil {
		t.Fatal(err)
	}
	writer, err = openWindowsDeleteParent(dir)
	if !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
		if err == nil {
			_ = windows.CloseHandle(writer)
		}
		_ = stage.close(false)
		t.Fatalf("an incompatible directory-object open bypassed parent sharing: %v", err)
	}
	if err := os.Rename(dir, dir+".moved"); err == nil {
		_ = stage.close(false)
		t.Fatal("held publication parent could be renamed")
	}
	if err := writeStagedFile(stage.file, strings.NewReader("new"), 3, 0o755); err != nil {
		_ = stage.close(false)
		t.Fatal(err)
	}
	if err := stage.publish("plugin.exe", false); err != nil {
		_ = stage.close(stage.committed)
		t.Fatal(err)
	}
	if err := stage.close(true); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(dir, "plugin.exe"))
	if err != nil || string(body) != "new" {
		t.Fatalf("published bytes while parent handle was held: %q %v", body, err)
	}
	if err := os.Rename(dir, dir+".moved"); err != nil {
		t.Fatalf("parent rename custody leaked after publication release: %v", err)
	}
	if err := os.Rename(dir+".moved", dir); err != nil {
		t.Fatal(err)
	}
	writer, err = openWindowsDeleteParent(dir)
	if err != nil {
		t.Fatalf("parent remained locked after publication release: %v", err)
	}
	if err := windows.CloseHandle(writer); err != nil {
		t.Fatal(err)
	}
}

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
	if err == nil || !strings.Contains(err.Error(), "publish staged file:") ||
		(!errors.Is(err, windows.STATUS_SHARING_VIOLATION) && !errors.Is(err, windows.STATUS_ACCESS_DENIED) && !errors.Is(err, windows.STATUS_CANNOT_DELETE)) {
		t.Fatalf("expected native rename failure due to denied delete sharing, got %v", err)
	}
	got, err := os.ReadFile(target)
	if err != nil || string(got) != "old" {
		t.Fatalf("old executable changed: %q %v", got, err)
	}
	if err := (OS{}).PublishFileAtomic(context.Background(), dir, "plugin.exe", strings.NewReader("new"), 3, 0o755, true); err != nil {
		t.Fatalf("replacement after handle release: %v", err)
	}
	got, err = os.ReadFile(target)
	if err != nil || string(got) != "new" {
		t.Fatalf("replacement after handle release: %q %v", got, err)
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

func TestPublishFileAtomicWindowsCancelledReadOnlyStageIsRemoved(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	reader := publishReader{func(p []byte) (int, error) {
		cancel()
		return copy(p, "new"), io.EOF
	}}
	err := (OS{}).PublishFileAtomic(ctx, dir, "plugin.exe", reader, 3, 0o555, false)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("cancelled read-only stage was retained: %v %v", entries, err)
	}
}

func TestPublishFileAtomicWindowsPublishedFileNotTemporary(t *testing.T) {
	dir := t.TempDir()
	if err := (OS{}).PublishFileAtomic(context.Background(), dir, "plugin.exe", strings.NewReader("new"), 3, 0o755, false); err != nil {
		t.Fatal(err)
	}
	name, err := syscall.UTF16PtrFromString(filepath.Join(dir, "plugin.exe"))
	if err != nil {
		t.Fatal(err)
	}
	attributes, err := windows.GetFileAttributes(name)
	if err != nil {
		t.Fatal(err)
	}
	if attributes&windows.FILE_ATTRIBUTE_TEMPORARY != 0 {
		t.Fatal("published executable retains temporary file attribute")
	}
}

func TestPublishFileAtomicWindowsCommittedDestinationUsesHeldParent(t *testing.T) {
	dir := t.TempDir()
	canonicalDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	stage, err := createStagedFile(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeStagedFile(stage.file, strings.NewReader("new"), 3, 0o755); err != nil {
		_ = stage.close(false)
		t.Fatal(err)
	}
	if err := stage.publish("plugin.exe", false); err != nil {
		_ = stage.close(stage.committed)
		t.Fatal(err)
	}
	if !stage.committed {
		_ = stage.close(false)
		t.Fatal("successful native rename was not recorded as committed")
	}
	want := filepath.Join(canonicalDir, "plugin.exe")
	if got := stage.committedDestination("plugin.exe"); got != want {
		_ = stage.close(true)
		t.Fatalf("committed destination = %q, want %q", got, want)
	}
	if err := stage.close(true); err != nil {
		t.Fatal(err)
	}
}

func TestPublishFileAtomicWindowsForceAbsentUsesExclusivePublication(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "plugin.exe")
	replace, err := windowsReplacementMode(target, true)
	if err != nil || replace {
		t.Fatalf("absent force destination must select exclusive publication: %v %v", replace, err)
	}
	// Model a newcomer between the absent check and the native rename.
	// Create it before acquiring the parent handle so the test does not
	// depend on whether this filesystem permits sibling writes during custody.
	if err := os.WriteFile(target, []byte("newcomer"), 0o600); err != nil {
		t.Fatal(err)
	}
	stage, err := createStagedFile(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := stage.close(stage.committed); err != nil {
			t.Error(err)
		}
	}()
	if err := writeStagedFile(stage.file, strings.NewReader("payload"), 7, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := stage.publish("plugin.exe", replace); !errors.Is(err, windows.STATUS_OBJECT_NAME_COLLISION) {
		t.Fatalf("exclusive publication must refuse the newcomer: %v", err)
	}
	if stage.committed {
		t.Fatal("refused publication marked committed")
	}
	body, err := os.ReadFile(target)
	if err != nil || string(body) != "newcomer" {
		t.Fatalf("newcomer changed: %q %v", body, err)
	}
}
