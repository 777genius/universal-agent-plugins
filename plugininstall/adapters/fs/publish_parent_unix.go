//go:build !windows

package fs

import (
	"errors"
	"fmt"
	"os"
	"syscall"

	"github.com/777genius/plugin-kit-ai/plugininstall/domain"
	"golang.org/x/sys/unix"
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

// validateUnixDirectoryStat applies the ownership/mode policy to a directory
// reached from an already-open handle. It never resolves a caller-controlled
// pathname.
func validateUnixDirectoryStat(stat *unix.Stat_t) error {
	if stat.Mode&unix.S_IFMT != unix.S_IFDIR {
		return domain.NewError(domain.ExitFS, "install directory ancestor is not a directory")
	}
	mode := os.FileMode(stat.Mode & 0o777)
	mode |= os.ModeDir
	if stat.Mode&0o1000 != 0 {
		mode |= os.ModeSticky
	}
	return validateUnixParentMode(mode, int64(stat.Uid), int64(os.Geteuid()))
}

// validateUnixDirectoryAncestors walks from the held install-directory handle
// to the filesystem root using openat(".."). Every checked ancestor therefore
// belongs to the same directory object used for staging and publication.
// Foreign UIDs cannot rename the held directory after this check: each parent
// is owned by the current UID/root, and writable shared parents must be sticky.
func validateUnixDirectoryAncestors(heldFD int) error {
	const maxDirectoryDepth = 1024
	flags := unix.O_RDONLY | unix.O_DIRECTORY | unix.O_CLOEXEC | unix.O_NOFOLLOW
	currentFD, err := unix.Openat(heldFD, ".", flags, 0)
	if err != nil {
		return domain.NewError(domain.ExitFS, "open held install directory for ancestry check: "+err.Error())
	}
	defer func() {
		if currentFD >= 0 {
			_ = unix.Close(currentFD)
		}
	}()

	for depth := 0; depth < maxDirectoryDepth; depth++ {
		var current unix.Stat_t
		if err := unix.Fstat(currentFD, &current); err != nil {
			return domain.NewError(domain.ExitFS, "inspect held install directory ancestor: "+err.Error())
		}
		if err := validateUnixDirectoryStat(&current); err != nil {
			return fmt.Errorf("install directory ancestor: %w", err)
		}

		parentFD, err := unix.Openat(currentFD, "..", flags, 0)
		if err != nil {
			return domain.NewError(domain.ExitFS, "open install directory ancestor: "+err.Error())
		}
		var parent unix.Stat_t
		if err := unix.Fstat(parentFD, &parent); err != nil {
			_ = unix.Close(parentFD)
			return domain.NewError(domain.ExitFS, "inspect install directory ancestor: "+err.Error())
		}
		if parent.Dev == current.Dev && parent.Ino == current.Ino {
			_ = unix.Close(parentFD)
			return nil
		}

		_ = unix.Close(currentFD)
		currentFD = parentFD
	}
	return domain.NewError(domain.ExitFS, "install directory ancestor chain exceeds safe depth")
}

func verifyUnixPublicationParent(held *os.File) error {
	if held == nil {
		return domain.NewError(domain.ExitFS, "held install directory is unavailable")
	}
	info, err := held.Stat()
	if err != nil {
		return domain.NewError(domain.ExitFS, "inspect held install directory: "+err.Error())
	}
	if err := validateUnixStagingParent(info); err != nil {
		return err
	}
	return validateUnixDirectoryAncestors(int(held.Fd()))
}

func publishUnixPayload(stageFD, parentFD int, name string, replace bool) error {
	if replace {
		var target unix.Stat_t
		err := unix.Fstatat(parentFD, name, &target, unix.AT_SYMLINK_NOFOLLOW)
		if err == nil {
			var parent unix.Stat_t
			if err := unix.Fstat(parentFD, &parent); err != nil {
				return domain.NewError(domain.ExitFS, "inspect install directory: "+err.Error())
			}
			if err := validateUnixReplacementTarget(parent, target, os.Geteuid()); err != nil {
				return err
			}
			if err := unix.Renameat(stageFD, "payload", parentFD, name); err != nil {
				return domain.NewError(domain.ExitFS, "replace: "+err.Error())
			}
			return nil
		}
		if !errors.Is(err, unix.ENOENT) {
			return domain.NewError(domain.ExitFS, "inspect install destination: "+err.Error())
		}
		// Force does not authorize replacing a newly arrived, unchecked
		// entry. If the destination is absent, use exclusive publication.
	}
	if err := unix.Linkat(stageFD, "payload", parentFD, name, 0); err != nil {
		return domain.NewError(domain.ExitFS, "exclusive publish: "+err.Error())
	}
	return nil
}

func validateUnixReplacementTarget(parent, target unix.Stat_t, euid int) error {
	if target.Mode&unix.S_IFMT != unix.S_IFREG {
		return domain.NewError(domain.ExitFS, "install destination must be a regular file")
	}
	// A foreign owner can rebind its own entry in a sticky shared directory,
	// even when the directory is owned by the installer. Refuse that case
	// rather than use a type check that the foreign owner can invalidate.
	if parent.Mode&0o022 != 0 && int64(target.Uid) != int64(euid) && target.Uid != 0 {
		return domain.NewError(domain.ExitFS, "install destination has an untrusted owner in a shared directory")
	}
	return nil
}
