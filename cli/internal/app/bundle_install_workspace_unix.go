//go:build !windows

package app

import (
	"fmt"
	"os"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/dirswap"
)

// createBundleStageDirectory keeps the source entry private to this user.
// In a sticky shared parent, the sticky bit protects our owned entry; a
// writable non-sticky parent cannot provide the source-name custody needed
// for an atomic directory publication.
func createBundleStageDirectory(root *os.Root, name, _ string) (*os.File, error) {
	parent, err := root.Stat(".")
	if err != nil {
		return nil, fmt.Errorf("inspect bundle staging parent: %w", err)
	}
	if err := dirswap.ValidatePreparedDirectoryParent(parent); err != nil {
		return nil, err
	}
	if err := root.Mkdir(name, 0o700); err != nil {
		return nil, err
	}
	return root.Open(name)
}

// The sealed Unix publication proof has already validated parent ownership
// and sticky-directory rules. Preserve the existing nonrecursive cleanup.
func createBundleJournal(root *os.Root, name, _ string) (os.FileInfo, func(bool) error, error) {
	if err := root.Mkdir(name, 0o700); err != nil {
		return nil, nil, err
	}
	identity, err := root.Lstat(name)
	if err != nil {
		return nil, nil, err
	}
	return identity, func(retain bool) error {
		if retain {
			return nil
		}
		return root.Remove(name)
	}, nil
}
