//go:build windows

package app

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func TestBundleReplacementWindowsAtomicReceiptsKeepJournalCustody(t *testing.T) {
	staging, dest := writeBundleTransactionFixture(t)
	phases := 0
	retain, err := replaceInstalledBundleWithFault(staging, dest, true, func(phase string) error {
		phases++
		journals, err := filepath.Glob(filepath.Join(filepath.Dir(dest), ".plugin-kit-ai-bundle-*-journal"))
		if err != nil || len(journals) != 1 {
			t.Fatalf("phase %s lacks held journal: %v %v", phase, journals, err)
		}
		if err := os.Rename(journals[0], journals[0]+".moved"); !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
			t.Fatalf("phase %s lost journal delete-sharing protection: %v", phase, err)
		}
		return nil
	})
	if err != nil || retain {
		t.Fatalf("full replacement failed with held receipt I/O: retain=%v err=%v", retain, err)
	}
	if phases < 4 {
		t.Fatalf("full durable replacement phases not exercised: %d", phases)
	}
	requireBundleTransactionBody(t, dest, "new")
	for _, pattern := range []string{".plugin-kit-ai-bundle-*-journal", ".agentplugins-backup-*"} {
		leftovers, err := filepath.Glob(filepath.Join(filepath.Dir(dest), pattern))
		if err != nil || len(leftovers) != 0 {
			t.Fatalf("settled replacement residue: %v %v", leftovers, err)
		}
	}
}
