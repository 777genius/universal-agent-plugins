package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/atomicfile"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/dirswap"
)

// Reuse the directory journal and identity/digest-verified rollback. A private
// per-destination journal directory also excludes cooperating bundle installs.
// Never replay an arbitrary pre-existing journal in a caller-supplied directory.
func replacePreparedBundle(root *os.Root, tmp, dest string, force bool, proof dirswap.PreparedPublication, fault func(string) error) (retain bool, resultErr error) {
	defer func() { resultErr = errors.Join(resultErr, proof.Close()) }()
	tmp, dest, err := bundleSiblingPaths(tmp, dest)
	if err != nil {
		return false, err
	}
	parent := filepath.Dir(dest)
	if err := proof.VerifyDirectoryParent(parent); err != nil {
		return false, err
	}

	// A conservative case fold also excludes common aliases on case-insensitive
	// filesystems. Distinct case-only names can retry sequentially on Unix.
	sum := sha256.Sum256([]byte(strings.ToLower(filepath.Base(dest))))
	id := "bundle-" + hex.EncodeToString(sum[:16])
	journalName := ".plugin-kit-ai-" + id + "-journal"
	journal := filepath.Join(parent, journalName)
	// The caller passes the same root from which its sealed proof was made.
	// Use a rooted leaf for journal creation and cleanup, not a tainted path.
	journalRoot, closeJournal, err := openBundleJournal(root, journalName, journal)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return false, fmt.Errorf("bundle destination has an active or interrupted install; inspect %q before retrying", journal)
		}
		return false, fmt.Errorf("create bundle publication journal: %w", err)
	}
	defer func() {
		// Never RemoveAll here: a partially persisted or foreign journal is
		// evidence, not disposable staging.
		if err := closeJournal(retain); err != nil {
			retain = true
			resultErr = errors.Join(resultErr, fmt.Errorf("bundle journal retained at %q: %w", journal, err))
		}
	}()

	if err := atomicfile.SyncDirectory(parent); err != nil {
		return false, fmt.Errorf("sync bundle journal parent: %w", err)
	}
	return runBundleSwap(tmp, dest, id, journal, journalRoot, force, proof, fault)
}

func bundleSiblingPaths(tmp, dest string) (string, string, error) {
	dest, err := filepath.Abs(dest)
	if err != nil {
		return "", "", err
	}
	tmp, err = filepath.Abs(tmp)
	if err != nil {
		return "", "", err
	}
	parent := filepath.Dir(dest)
	if parent == dest || filepath.Dir(tmp) != parent || tmp == dest {
		return "", "", fmt.Errorf("bundle publication requires distinct sibling directories")
	}
	// Normalize a trusted user-selected parent once (e.g. /var on macOS).
	parent, err = filepath.EvalSymlinks(parent)
	if err != nil {
		return "", "", err
	}
	return filepath.Join(parent, filepath.Base(tmp)), filepath.Join(parent, filepath.Base(dest)), nil
}

func runBundleSwap(tmp, dest, id, journal string, journalRoot *os.Root, force bool, proof dirswap.PreparedPublication, fault func(string) error) (bool, error) {
	original, err := inspectBundleDestination(dest, force)
	if err != nil {
		return false, err
	}
	manager := dirswap.Manager{JournalDir: journal, JournalRoot: journalRoot, Fault: fault}
	input := dirswap.Input{
		OperationID: id, ClientBindingID: "bundle-install", Sequence: 1,
		OwnedBase: filepath.Dir(dest), ActivePath: dest, StagingPath: tmp,
		RequireAbsent: original == nil, ExpectedPublication: proof,
	}
	if original != nil {
		input.VerifyActive = func(_ context.Context, path string) error {
			current, err := inspectBundleDestination(path, force)
			if err != nil {
				return err
			}
			if current == nil || !os.SameFile(original, current) {
				return fmt.Errorf("bundle destination changed before publication")
			}
			return nil
		}
	}
	ctx := context.Background()
	receipt, err := manager.Apply(ctx, input)
	if err != nil {
		if receipt.OperationID != "" {
			if rollbackErr := manager.Rollback(ctx, receipt); rollbackErr != nil {
				return true, errors.Join(err, fmt.Errorf("bundle rollback requires inspection at %q: %w", journal, rollbackErr))
			}
		}
		return false, err
	}
	if err := manager.Commit(ctx, receipt); err != nil {
		// Commit may already have removed the backup or published the commit
		// phase. Never roll back a possibly committed publication.
		return true, fmt.Errorf("bundle publication requires inspection at %q: %w", journal, err)
	}
	return false, nil
}

func inspectBundleDestination(dest string, force bool) (os.FileInfo, error) {
	parent, name := filepath.Dir(dest), filepath.Base(dest)
	if parent == dest {
		name = "."
	}
	root, err := os.OpenRoot(parent)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	return inspectRootedBundleDestination(root, name, dest, force)
}

func inspectRootedBundleDestination(root *os.Root, name, dest string, force bool) (os.FileInfo, error) {
	before, err := root.Lstat(name)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !before.IsDir() || before.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("bundle install destination %s must be a real directory", dest)
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	opened, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !opened.IsDir() || !os.SameFile(before, opened) {
		return nil, fmt.Errorf("bundle install destination changed while inspecting")
	}
	if !force {
		entries, err := file.ReadDir(1)
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, err
		}
		if len(entries) != 0 {
			return nil, fmt.Errorf("bundle install destination %s already exists and is not empty; use --force to overwrite", dest)
		}
	}
	current, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !current.IsDir() || !os.SameFile(opened, current) {
		return nil, fmt.Errorf("bundle install destination changed while inspecting")
	}
	return opened, nil
}
