//go:build !windows

package fs

import (
	"os"
	"syscall"

	"github.com/777genius/plugin-kit-ai/plugininstall/domain"
)

func validateUnixStagingParent(info os.FileInfo) error {
	if !info.IsDir() {
		return domain.NewError(domain.ExitFS, "install path is not a directory")
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return domain.NewError(domain.ExitFS, "install directory ownership unavailable")
	}
	return validateUnixParentMode(info.Mode(), int64(stat.Uid), int64(os.Geteuid()))
}

// The sticky bit does not constrain a directory's owner. Trust only the
// current UID and system root, and reject writable non-sticky parents.
func validateUnixParentMode(mode os.FileMode, owner, user int64) error {
	if owner != user && owner != 0 {
		return domain.NewError(domain.ExitFS, "install directory has an untrusted owner; refusing staging custody")
	}
	if mode.Perm()&0o022 != 0 && mode&os.ModeSticky == 0 {
		return domain.NewError(domain.ExitFS, "install directory is group/world writable without sticky-bit protection; refusing staging custody")
	}
	return nil
}
