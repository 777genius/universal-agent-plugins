package atomicfile

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// WriteRoot publishes one file through an explicitly retained directory root.
// The caller owns the root and any stronger lifetime or namespace custody.
// Ordinary Write/Replace retain their existing parent-open sharing policy.
func WriteRoot(root *os.Root, name string, data []byte, mode os.FileMode) error {
	if root == nil || strings.TrimSpace(name) == "" || name == "." || name == ".." || filepath.Base(name) != name || strings.ContainsAny(name, "/\\:") {
		return fmt.Errorf("atomic rooted file requires a root and single component name")
	}
	if info, err := root.Lstat(name); err == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return fmt.Errorf("atomic file target must be a regular file")
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("inspect atomic file target: %w", err)
	}
	temp, tempName, err := createRootTemp(root, name)
	if err != nil {
		return fmt.Errorf("create atomic file temp: %w", err)
	}
	cleanup := func() { _ = root.Remove(tempName) }
	if err := writeSyncClose(temp, data, mode); err != nil {
		cleanup()
		return err
	}
	if err := root.Rename(tempName, name); err != nil {
		cleanup()
		return fmt.Errorf("replace atomic file target: %w", err)
	}
	if err := SyncRoot(root); err != nil {
		return fmt.Errorf("sync atomic file parent: %w", err)
	}
	return nil
}

func createRootTemp(root *os.Root, name string) (*os.File, string, error) {
	for attempt := 0; attempt < 4; attempt++ {
		var nonce [16]byte
		if _, err := rand.Read(nonce[:]); err != nil {
			return nil, "", err
		}
		tempName := name + ".tmp-" + hex.EncodeToString(nonce[:])
		file, err := root.OpenFile(tempName, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
		if os.IsExist(err) {
			continue
		}
		return file, tempName, err
	}
	return nil, "", fmt.Errorf("could not allocate an exclusive atomic file temp")
}

// SyncRoot records directory-entry changes through the held directory where
// supported, without resolving its potentially changed display pathname.
func SyncRoot(root *os.Root) error {
	if root == nil {
		return fmt.Errorf("atomic directory root is required")
	}
	return syncRoot(root)
}
