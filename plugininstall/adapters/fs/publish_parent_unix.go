//go:build !windows

package fs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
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

// validateUnixDirectoryAncestors prevents another UID from renaming the
// install directory through a writable ancestor while publication is bound
// to its open directory handle. Shared writable ancestors are trusted only
// when sticky; same-UID processes share the installer's filesystem authority.
func validateUnixDirectoryAncestors(path string) error {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return domain.NewError(domain.ExitFS, "resolve install directory ancestors: "+err.Error())
	}
	ancestor := filepath.Dir(absolute)
	for {
		info, err := os.Stat(ancestor)
		if err != nil {
			return domain.NewError(domain.ExitFS, "inspect install directory ancestor: "+err.Error())
		}
		if err := validateUnixStagingParent(info); err != nil {
			return fmt.Errorf("install directory ancestor %q: %w", ancestor, err)
		}
		next := filepath.Dir(ancestor)
		if next == ancestor {
			return nil
		}
		ancestor = next
	}
}

func verifyUnixPublicationParent(dir string, held *os.File) error {
	info, err := held.Stat()
	if err != nil {
		return domain.NewError(domain.ExitFS, "inspect held install directory: "+err.Error())
	}
	if err := validateUnixStagingParent(info); err != nil {
		return err
	}
	canonical, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return domain.NewError(domain.ExitFS, "resolve requested install directory: "+err.Error())
	}
	if err := validateUnixDirectoryAncestors(canonical); err != nil {
		return err
	}
	current, err := os.Stat(dir)
	if err != nil || !os.SameFile(info, current) {
		return domain.NewError(domain.ExitFS, "requested install directory identity changed")
	}
	return nil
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
