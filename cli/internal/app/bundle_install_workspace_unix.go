//go:build !windows

package app

import (
	"fmt"
	"os"
)

// createBundleStageDirectory keeps the source entry private to this user.
// In a sticky shared parent, the sticky bit protects our owned entry; a
// writable non-sticky parent cannot provide the source-name custody needed
// for an atomic directory publication.
func createBundleStageDirectory(root *os.Root, name, path string) error {
	parent, err := root.Stat(".")
	if err != nil {
		return fmt.Errorf("inspect bundle staging parent: %w", err)
	}
	if !parent.IsDir() {
		return fmt.Errorf("bundle staging parent is not a directory")
	}
	if parent.Mode().Perm()&0o022 != 0 && parent.Mode()&os.ModeSticky == 0 {
		return fmt.Errorf("bundle staging refuses a group/world-writable parent without sticky-bit protection")
	}
	return root.Mkdir(name, 0o700)
}
