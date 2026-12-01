package dirswap

import (
	"os"
	"path/filepath"
	"testing"
)

func TestJournalRootApplyLoadCommitAndRollback(t *testing.T) {
	for _, commit := range []bool{false, true} {
		t.Run(map[bool]string{false: "rollback", true: "commit"}[commit], func(t *testing.T) {
			manager, input := fixture(t)
			if err := os.Mkdir(manager.JournalDir, 0o700); err != nil {
				t.Fatal(err)
			}
			root, err := os.OpenRoot(manager.JournalDir)
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := root.Close(); err != nil {
					t.Error(err)
				}
			}()
			manager.JournalRoot = root
			manager.CheckOpen = true
			receipt, err := manager.Apply(t.Context(), input)
			if err != nil {
				t.Fatal(err)
			}
			loaded, err := manager.Load(input.OperationID)
			if err != nil || loaded.OperationID != receipt.OperationID || loaded.Phase != receipt.Phase {
				t.Fatalf("rooted receipt read differs: %#v %v", loaded, err)
			}
			open, err := manager.ListOpen()
			if err != nil || len(open) != 1 || open[0].OperationID != receipt.OperationID {
				t.Fatalf("rooted open-receipt census differs: %#v %v", open, err)
			}
			if commit {
				err = manager.Commit(t.Context(), receipt)
			} else {
				err = manager.Rollback(t.Context(), receipt)
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err := root.Lstat(input.OperationID + ".json"); !os.IsNotExist(err) {
				t.Fatalf("settled rooted receipt survived: %v", err)
			}
			assertBody(t, input.ActivePath, map[bool]string{false: "old", true: "new"}[commit])
		})
	}
}

func TestJournalRootRejectsMismatchedDirectoryWithoutEffects(t *testing.T) {
	manager, input := fixture(t)
	other := t.TempDir()
	root, err := os.OpenRoot(other)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	}()
	manager.JournalRoot = root
	if _, err := manager.Apply(t.Context(), input); err == nil {
		t.Fatal("mismatched receipt directory capability accepted")
	}
	assertBody(t, input.ActivePath, "old")
	assertBody(t, input.StagingPath, "new")
	entries, err := os.ReadDir(other)
	if err != nil || len(entries) != 0 {
		t.Fatalf("mismatched capability received writes: %v %v", entries, err)
	}
	if _, err := os.Lstat(filepath.Join(manager.JournalDir, input.OperationID+".json")); !os.IsNotExist(err) {
		t.Fatalf("mismatched capability fell back to pathname receipt: %v", err)
	}
}
