package dirswap

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func preparedDirectoryFixture(t *testing.T, replace bool) (Manager, Input, string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(root, "managed")
	input := Input{
		OperationID: "prepared", ClientBindingID: "binding", Sequence: 1,
		OwnedBase: base, ActivePath: filepath.Join(base, "active"),
		StagingPath: filepath.Join(base, "stage"), RequireAbsent: !replace,
	}
	body := strings.Repeat("bundle payload", 1024)
	writeBody(t, input.StagingPath, body)
	if replace {
		writeBody(t, input.ActivePath, "old")
		input.VerifyActive = verifyFixture(t, input.ActivePath)
	}
	parent, err := os.Open(base)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = parent.Close() }()
	child, err := os.Open(input.StagingPath)
	if err != nil {
		t.Fatal(err)
	}
	stagedInfo, statErr := child.Stat()
	closeErr := child.Close()
	if err := errors.Join(statErr, closeErr); err != nil {
		t.Fatal(err)
	}
	input.ExpectedPublication, err = CapturePreparedDirectory(input.StagingPath, parent, stagedInfo)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = input.ExpectedPublication.Close() })
	return Manager{JournalDir: filepath.Join(root, "journal")}, input, body
}

func TestPreparedDirectoryPublicationSupportsFreshAndReplacement(t *testing.T) {
	for _, replace := range []bool{false, true} {
		name := "fresh"
		if replace {
			name = "replace"
		}
		t.Run(name, func(t *testing.T) {
			manager, input, body := preparedDirectoryFixture(t, replace)
			receipt, err := manager.Apply(context.Background(), input)
			if err != nil {
				t.Fatal(err)
			}
			if err := manager.Commit(context.Background(), receipt); err != nil {
				t.Fatal(err)
			}
			assertBody(t, input.ActivePath, body)
		})
	}
}

func TestPreparedDirectoryPublicationRejectsChangedContents(t *testing.T) {
	manager, input, _ := preparedDirectoryFixture(t, true)
	writeBody(t, input.StagingPath, "changed after sealing")
	if _, err := manager.Apply(context.Background(), input); err == nil {
		t.Fatal("publication silently recaptured changed contents")
	}
	assertBody(t, input.ActivePath, "old")
	assertBody(t, input.StagingPath, "changed after sealing")
	if _, err := os.Lstat(manager.journalPath(input.OperationID)); !os.IsNotExist(err) {
		t.Fatalf("unexpected journal: %v", err)
	}
}

func TestPreparedDirectoryPublicationRejectsReplacementAtActivationBoundary(t *testing.T) {
	manager, input, body := preparedDirectoryFixture(t, true)
	displaced := input.StagingPath + ".displaced"
	manager.Fault = func(phase string) error {
		if phase != FaultPublicationVerified {
			return nil
		}
		if err := os.Rename(input.StagingPath, displaced); err != nil {
			return err
		}
		if err := os.Mkdir(input.StagingPath, 0o700); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(input.StagingPath, "body"), []byte("foreign"), 0o600)
	}
	receipt, err := manager.Apply(context.Background(), input)
	if err == nil {
		t.Fatal("replacement staging directory was activated")
	}
	if receipt.OperationID == "" {
		t.Fatalf("expected a recoverable receipt, got %v", err)
	}
	if err := manager.Rollback(context.Background(), receipt); err != nil {
		t.Fatalf("restore old publication after refused activation: %v", err)
	}
	assertBody(t, input.ActivePath, "old")
	assertBody(t, displaced, body)
	assertBody(t, input.StagingPath, "foreign")
	if _, err := os.Lstat(manager.journalPath(input.OperationID)); !os.IsNotExist(err) {
		t.Fatalf("rollback journal remains: %v", err)
	}
}

func TestPreparedDirectoryPublicationSingleCharacterDestination(t *testing.T) {
	manager, input, body := preparedDirectoryFixture(t, false)
	input.ActivePath = filepath.Join(input.OwnedBase, "x")
	receipt, err := manager.Apply(context.Background(), input)
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.Commit(context.Background(), receipt); err != nil {
		t.Fatal(err)
	}
	assertBody(t, input.ActivePath, body)
}
