//go:build darwin

package atomicfile

import "golang.org/x/sys/unix"

func renameFileNoReplace(from int, old string, to int, newName string) error {
	return unix.RenameatxNp(from, old, to, newName, unix.RENAME_EXCL)
}
