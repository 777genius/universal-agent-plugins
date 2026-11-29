package processlock

import (
	"errors"
	"fmt"
	"os"
)

// verifyLockFile examines the actual handle, not just the name. A lock inode
// must not be another file's hardlink or a path replaced during acquisition.
func verifyLockFile(file *os.File, path string, expected os.FileInfo) (os.FileInfo, error) {
	opened, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !opened.Mode().IsRegular() {
		return nil, fmt.Errorf("mutation lock must be a regular file")
	}
	if err := requireSingleLockLink(file); err != nil {
		return nil, err
	}
	current, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !current.Mode().IsRegular() || !os.SameFile(opened, current) ||
		(expected != nil && !os.SameFile(expected, opened)) {
		return nil, fmt.Errorf("mutation lock file identity changed")
	}
	return opened, nil
}

func openLockParent(path string) (*os.File, error) {
	before, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !before.IsDir() || before.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("mutation lock parent must be a real directory")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	opened, err := file.Stat()
	if err != nil || !os.SameFile(before, opened) {
		return nil, errors.Join(fmt.Errorf("mutation lock parent identity changed"), err, file.Close())
	}
	if err := verifyLockParent(file, path); err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return file, nil
}

func verifyLockParent(file *os.File, path string) error {
	opened, err := file.Stat()
	if err != nil {
		return err
	}
	current, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !opened.IsDir() || !current.IsDir() || current.Mode()&os.ModeSymlink != 0 || !os.SameFile(opened, current) {
		return fmt.Errorf("mutation lock parent identity changed")
	}
	return nil
}
