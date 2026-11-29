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
	input.ExpectedPublication, err = CapturePreparedDirectory(input.StagingPath, parent, child)
	if err := errors.Join(err, child.Close()); err != nil {
		t.Fatal(err)
	}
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
