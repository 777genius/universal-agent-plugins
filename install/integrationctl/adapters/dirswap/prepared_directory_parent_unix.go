//go:build !windows

package dirswap

import (
	"fmt"
	"os"
	"syscall"
)

// ValidatePreparedDirectoryParent checks the same custody boundary at stage
// creation and when acquiring the prepared-directory publication handles.
// Root is a trusted system owner; other foreign owners can rename entries
// even in sticky directories. This is not isolation from the same UID.
func ValidatePreparedDirectoryParent(info os.FileInfo) error {
	if !info.IsDir() {
		return fmt.Errorf("prepared publication parent is not a directory")
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return fmt.Errorf("prepared publication parent ownership unavailable")
	}
	return validatePreparedParentMode(info.Mode(), int64(stat.Uid), int64(os.Geteuid()))
}

func validatePreparedParentMode(mode os.FileMode, owner, user int64) error {
	if owner != user && owner != 0 {
		return fmt.Errorf("prepared publication parent has an untrusted owner")
	}
	if mode.Perm()&0o022 != 0 && mode&os.ModeSticky == 0 {
		return fmt.Errorf("prepared publication parent is group/world writable without sticky-bit protection")
	}
	return nil
}
