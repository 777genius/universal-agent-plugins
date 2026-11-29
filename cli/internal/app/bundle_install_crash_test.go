package app

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/dirswap"
)

func TestBundleReplacementProcessExitRetainsRecovery(t *testing.T) {
	if root := os.Getenv("UAP_TEST_BUNDLE_CRASH_ROOT"); root != "" {
		_, err := replaceInstalledBundleWithFault(filepath.Join(root, "staged"), filepath.Join(root, "installed"), true, func(phase string) error {
			if phase == dirswap.FaultBackupRenamed {
				os.Exit(73)
			}
			return nil
		})
		t.Fatalf("did not reach crash point: %v", err)
	}
	staging, dest := writeBundleTransactionFixture(t)
	parent := filepath.Dir(dest)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestBundleReplacementProcessExitRetainsRecovery$")
	command.Env = append(os.Environ(), "UAP_TEST_BUNDLE_CRASH_ROOT="+parent)
	output, err := command.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 73 {
		t.Fatalf("expected abrupt process exit at backup rename: %v %s", err, output)
	}
	backups, err := filepath.Glob(filepath.Join(parent, ".agentplugins-backup-*"))
	if err != nil || len(backups) != 1 {
		t.Fatalf("missing recovery backup: %v %v", backups, err)
	}
	requireBundleTransactionBody(t, backups[0], "old")
	requireBundleTransactionBody(t, staging, "new")
	if _, err := replaceInstalledBundle(staging, dest, true); err == nil || !strings.Contains(err.Error(), "interrupted install") {
		t.Fatalf("interrupted transaction must fence retries: %v", err)
	}
	requireBundleTransactionBody(t, backups[0], "old")
}
