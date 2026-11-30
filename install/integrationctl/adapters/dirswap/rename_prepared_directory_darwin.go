//go:build darwin

package dirswap

import (
	"fmt"
	"path/filepath"

	"golang.org/x/sys/unix"
)

func renamePreparedDirectory(proof PreparedPublication, stagingPath, activePath string) error {
	custody, err := verifyPreparedDirectoryForRename(proof, stagingPath, activePath)
	if err != nil {
		return err
	}
	if err := unix.RenameatxNp(int(custody.parent.Fd()), custody.stagingName,
		int(custody.parent.Fd()), filepath.Base(activePath), unix.RENAME_EXCL); err != nil {
		return fmt.Errorf("activate held prepared staging directory: %w", err)
	}
	if err := matchesDirectoryIdentity(activePath, proof.identity); err != nil {
		return err
	}
	if err := matchesProof(activePath, proof.identity, proof.digest); err != nil {
		return err
	}
	return custody.closeStagingHandle()
}
