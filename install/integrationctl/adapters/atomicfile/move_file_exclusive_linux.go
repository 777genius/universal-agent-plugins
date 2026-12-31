//go:build linux

package atomicfile

import "golang.org/x/sys/unix"

func renameFileNoReplace(from int, old string, to int, newName string) error {
	return unix.Renameat2(from, old, to, newName, unix.RENAME_NOREPLACE)
}
