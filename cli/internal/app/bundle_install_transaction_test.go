package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/dirswap"
)

func writeBundleTransactionFixture(t *testing.T) (string, string) {
	t.Helper()
	parent := t.TempDir()
	dest, staging := filepath.Join(parent, "installed"), filepath.Join(parent, "staged")
	for path, body := range map[string]string{dest: "old", staging: "new"} {
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(path, "plugin"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return staging, dest
}

func requireBundleTransactionBody(t *testing.T, path, want string) {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(path, "plugin"))
	if err != nil || string(body) != want {
		t.Fatalf("bundle at %s = %q %v; want %q", path, body, err, want)
	}
}

func TestBundleReplacementRestoresOldAfterInjectedPublicationFailure(t *testing.T) {
	for _, phase := range []string{
		dirswap.PhaseBackupPending, dirswap.FaultBackupRenamed, dirswap.PhaseOldBackedUp,
		dirswap.PhaseActivationPending, dirswap.FaultActivationApplied, dirswap.PhaseActivated,
	} {
		t.Run(phase, func(t *testing.T) {
			staging, dest := writeBundleTransactionFixture(t)
			injected := errors.New("injected publication failure")
			retain, err := replaceInstalledBundleWithFault(staging, dest, true, func(current string) error {
				if current == phase {
					return injected
				}
				return nil
			})
			if !errors.Is(err, injected) || retain {
				t.Fatalf("rollback was not settled: retain=%v err=%v", retain, err)
			}
			requireBundleTransactionBody(t, dest, "old")
			journals, err := filepath.Glob(filepath.Join(filepath.Dir(dest), ".plugin-kit-ai-bundle-*-journal"))
			if err != nil || len(journals) != 0 {
				t.Fatalf("unexpected settled journal: %v %v", journals, err)
			}
		})
	}
}

func TestBundleReplacementPreservesConcurrentForeignDestination(t *testing.T) {
	staging, dest := writeBundleTransactionFixture(t)
	retain, err := replaceInstalledBundleWithFault(staging, dest, true, func(phase string) error {
		if phase == dirswap.FaultBackupRenamed {
			if err := os.Mkdir(dest, 0o700); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(dest, "plugin"), []byte("foreign"), 0o600)
		}
		return nil
	})
	if err == nil || !retain {
		t.Fatalf("expected unresolved foreign destination: retain=%v err=%v", retain, err)
	}
	requireBundleTransactionBody(t, dest, "foreign")
	backups, err := filepath.Glob(filepath.Join(filepath.Dir(dest), ".agentplugins-backup-*"))
	if err != nil || len(backups) != 1 {
		t.Fatalf("original backup missing: %v %v", backups, err)
	}
	requireBundleTransactionBody(t, backups[0], "old")
	if _, err := replaceInstalledBundle(staging, dest, true); err == nil || !strings.Contains(err.Error(), "interrupted install") {
		t.Fatalf("retry did not fence unresolved journal: %v", err)
	}
	requireBundleTransactionBody(t, dest, "foreign")
	requireBundleTransactionBody(t, backups[0], "old")
}

func TestBundleReplacementCommitFailureDoesNotRollbackNewPublication(t *testing.T) {
	staging, dest := writeBundleTransactionFixture(t)
	retain, err := replaceInstalledBundleWithFault(staging, dest, true, func(phase string) error {
		if phase == dirswap.PhaseCommitPending {
			return errors.New("injected commit failure")
		}
		return nil
	})
	if err == nil || !retain {
		t.Fatalf("commit ambiguity was not retained: %v %v", retain, err)
	}
	requireBundleTransactionBody(t, dest, "new")
	backups, err := filepath.Glob(filepath.Join(filepath.Dir(dest), ".agentplugins-backup-*"))
	if err != nil || len(backups) != 1 {
		t.Fatalf("old bundle missing: %v %v", backups, err)
	}
	requireBundleTransactionBody(t, backups[0], "old")
}

func TestBundleReplacementNoForceEmptyDestination(t *testing.T) {
	staging, dest := writeBundleTransactionFixture(t)
	if err := os.Remove(filepath.Join(dest, "plugin")); err != nil {
		t.Fatal(err)
	}
	retain, err := replaceInstalledBundle(staging, dest, false)
	if err != nil || retain {
		t.Fatalf("empty destination should remain supported: %v %v", retain, err)
	}
	requireBundleTransactionBody(t, dest, "new")
}

// Direct transaction fixtures own their staging tree. Production publication
// instead receives the proof sealed by bundleInstallWorkspace after extraction.
func replaceInstalledBundle(tmp, dest string, force bool) (bool, error) {
	return replaceInstalledBundleWithFault(tmp, dest, force, nil)
}

func replaceInstalledBundleWithFault(tmp, dest string, force bool, fault func(string) error) (bool, error) {
	tmp, dest, err := bundleSiblingPaths(tmp, dest)
	if err != nil {
		return false, err
	}
	root, err := os.OpenRoot(filepath.Dir(tmp))
	if err != nil {
		return false, err
	}
	defer func() { _ = root.Close() }()
	parent, err := root.Open(".")
	if err != nil {
		return false, err
	}
	defer func() { _ = parent.Close() }()
	child, err := root.Open(filepath.Base(tmp))
	if err != nil {
		return false, err
	}
	stagedInfo, statErr := child.Stat()
	closeErr := child.Close()
	if err := errors.Join(statErr, closeErr); err != nil {
		return false, err
	}
	proof, err := dirswap.CapturePreparedDirectory(tmp, parent, stagedInfo)
	if err != nil {
		return false, err
	}
	return replacePreparedBundle(root, tmp, dest, force, proof, fault)
}
