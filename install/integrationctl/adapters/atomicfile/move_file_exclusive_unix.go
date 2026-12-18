//go:build linux || darwin

package atomicfile

import (
	"fmt"
	"os"
	"runtime"

	"golang.org/x/sys/unix"
)

func moveVerifiedFileExclusive(from *os.File, old string, expected *os.File, to *os.File, newName string) error {
	defer runtime.KeepAlive(from)
	defer runtime.KeepAlive(expected)
	defer runtime.KeepAlive(to)
	if err := verifyNamedMoveFile(from, old, expected); err != nil {
		return err
	}
	if err := renameFileNoReplace(int(from.Fd()), old, int(to.Fd()), newName); err != nil {
		return &os.LinkError{Op: "move-exclusive", Old: old, New: newName, Err: err}
	}
	if err := verifyNamedMoveFile(to, newName, expected); err != nil {
		return fmt.Errorf("exclusive move outcome is uncertain: %w", err)
	}
	return nil
}

func verifyNamedMoveFile(parent *os.File, name string, expected *os.File) error {
	var held, named unix.Stat_t
	if err := unix.Fstat(int(expected.Fd()), &held); err != nil {
		return err
	}
	if err := unix.Fstatat(int(parent.Fd()), name, &named, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		return err
	}
	if held.Mode&unix.S_IFMT != unix.S_IFREG || named.Mode&unix.S_IFMT != unix.S_IFREG ||
		held.Nlink != 1 || named.Nlink != 1 || held.Dev != named.Dev || held.Ino != named.Ino || held.Mode != named.Mode {
		return fmt.Errorf("exclusive file move source identity differs")
	}
	return nil
}
