//go:build windows

package app

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func TestBundleReplacementWindowsStageCreationUsesHeldRoot(t *testing.T) {
	parent := t.TempDir()
	other := t.TempDir()
	root, err := os.OpenRoot(parent)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	})
	const name = ".plugin-kit-ai-bundle-stage"
	displayPath := filepath.Join(other, name)
	created, err := createBundleStageDirectory(root, name, displayPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = created.Close() })
	identity, err := created.Stat()
	if err != nil {
		t.Fatal(err)
	}
	info, err := bundleRootIdentity(root, name)
	if err != nil || !info.IsDir() || !os.SameFile(identity, info) {
		t.Fatalf("stage missing from held root: %v", err)
	}
	if _, err := os.Lstat(displayPath); !os.IsNotExist(err) {
		t.Fatalf("unrelated display path was created: %v", err)
	}
	if duplicate, err := createBundleStageDirectory(root, name, displayPath); err == nil {
		_ = duplicate.Close()
		t.Fatal("existing stage was accepted")
	}
}

func TestBundleReplacementWindowsStageCustodyThroughExtractionHandoff(t *testing.T) {
	stage, err := prepareBundleInstallWorkspace(filepath.Join(t.TempDir(), "installed"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = stage.close(false) })
	moved := stage.path + ".moved"
	if err := os.Rename(stage.path, moved); err == nil {
		t.Fatal("stage could be replaced after creation and before extraction")
	}
	root, err := stage.openExtractionRoot()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(stage.path, moved); err == nil {
		_ = root.Close()
		t.Fatal("stage could be replaced while extraction root was held")
	}
	if err := root.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(stage.path, moved); err == nil {
		t.Fatal("creation custody was released before sealing")
	}
	proof, err := stage.sealPublication()
	if err != nil {
		t.Fatal(err)
	}
	if err := proof.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(stage.path, moved); err != nil {
		t.Fatalf("creation custody leaked after sealing: %v", err)
	}
	if err := os.Mkdir(stage.path, 0o700); err != nil {
		t.Fatal(err)
	}
	if foreign, err := stage.openExtractionRoot(); err == nil {
		_ = foreign.Close()
		t.Fatal("foreign replacement was admitted after extraction")
	}
}

func TestBundleReplacementWindowsJournalHeldThroughCleanup(t *testing.T) {
	parent := t.TempDir()
	root, err := os.OpenRoot(parent)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	const name = "journal"
	path := filepath.Join(parent, name)
	_, closeJournal, err := createBundleJournal(root, name, path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if closeJournal != nil {
			_ = closeJournal(true)
		}
	}()
	if _, duplicate, err := createBundleJournal(root, name, path); !errors.Is(err, os.ErrExist) {
		if duplicate != nil {
			_ = duplicate(true)
		}
		t.Fatalf("duplicate journal did not report collision: %v", err)
	}
	if err := os.Rename(path, path+".moved"); err == nil {
		t.Fatal("journal could be renamed during held custody")
	}
	// The transaction must still be able to create and remove its receipts.
	receipt := filepath.Join(path, "receipt.json")
	if err := os.WriteFile(receipt, []byte("receipt"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(receipt); err != nil {
		t.Fatal(err)
	}
	err = closeJournal(false)
	closeJournal = nil
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("empty owned journal not removed: %v", err)
	}
}

func TestBundleReplacementWindowsJournalCleanupPreservesReplacement(t *testing.T) {
	parent := t.TempDir()
	path := filepath.Join(parent, "journal")
	moved := filepath.Join(parent, "original")
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	// Deliberately permit delete sharing in this fixture to exercise the
	// cleanup primitive even if a name substitution has already occurred.
	handle, err := windows.CreateFile(name, windows.FILE_GENERIC_READ|windows.DELETE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		t.Fatal(err)
	}
	file := os.NewFile(uintptr(handle), path)
	defer func() {
		if file != nil {
			_ = file.Close()
		}
	}()
	if err := os.Rename(path, moved); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	foreign, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	err = closeBundleJournalHandle(file, false)
	file = nil
	if err != nil {
		t.Fatal(err)
	}
	current, err := os.Stat(path)
	if err != nil || !os.SameFile(foreign, current) {
		t.Fatalf("foreign journal replacement not preserved: %v", err)
	}
	if _, err := os.Lstat(moved); !os.IsNotExist(err) {
		t.Fatalf("original journal not removed by handle: %v", err)
	}
}

func TestBundleReplacementWindowsJournalRetainsNonemptyDirectory(t *testing.T) {
	parent := t.TempDir()
	root, err := os.OpenRoot(parent)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	path := filepath.Join(parent, "journal")
	_, closeJournal, err := createBundleJournal(root, "journal", path)
	if err != nil {
		t.Fatal(err)
	}
	receipt := filepath.Join(path, "receipt.json")
	if err := os.WriteFile(receipt, []byte("evidence"), 0o600); err != nil {
		_ = closeJournal(true)
		t.Fatal(err)
	}
	if err := closeJournal(false); err == nil {
		t.Fatal("nonempty journal cleanup unexpectedly succeeded")
	}
	data, err := os.ReadFile(receipt)
	if err != nil || string(data) != "evidence" {
		t.Fatalf("nonempty journal evidence changed: %q %v", data, err)
	}
}
