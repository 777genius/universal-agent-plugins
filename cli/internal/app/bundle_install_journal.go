package app

import (
	"errors"
	"fmt"
	"os"
)

// The original cleanup handle retains exact-object custody. Root.OpenRoot is
// relative to the retained parent and uses compatible Windows sharing without
// relaxing that handle's denial of delete sharing.
func openBundleJournal(parent *os.Root, name, path string) (*os.Root, func(bool) error, error) {
	identity, closeJournal, err := createBundleJournal(parent, name, path)
	if err != nil {
		return nil, nil, err
	}
	root, openErr := parent.OpenRoot(name)
	if openErr == nil {
		opened, err := root.Stat(".")
		if err != nil || !identity.IsDir() || identity.Mode()&os.ModeSymlink != 0 || !os.SameFile(identity, opened) {
			openErr = errors.Join(fmt.Errorf("created journal identity changed"), err)
		}
	}
	if openErr != nil {
		if root != nil {
			openErr = errors.Join(openErr, root.Close())
		}
		return nil, nil, errors.Join(fmt.Errorf("bundle journal retained at %q: %w", path, openErr), closeJournal(true))
	}
	return root, func(retain bool) error {
		// Receipt I/O must close before deleting the original empty directory.
		// Uncertain root closure preserves the journal instead.
		closeErr := root.Close()
		return errors.Join(closeErr, closeJournal(retain || closeErr != nil))
	}, nil
}
