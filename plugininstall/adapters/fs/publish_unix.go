//go:build !windows

package fs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/777genius/plugin-kit-ai/plugininstall/domain"
	"golang.org/x/sys/unix"
)

func createStagedFile(dir string) (*stagedFile, error) {
	canonical, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil, domain.NewError(domain.ExitFS, "resolve install directory: "+err.Error())
	}
	parentFD, err := unix.Open(canonical, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	if err != nil {
		return nil, domain.NewError(domain.ExitFS, "open install directory: "+err.Error())
	}
	parent := os.NewFile(uintptr(parentFD), canonical)
	parentInfo, err := parent.Stat()
	if err != nil {
		return nil, errors.Join(domain.NewError(domain.ExitFS, "inspect install directory: "+err.Error()), parent.Close())
	}
	if !parentInfo.IsDir() {
		return nil, errors.Join(domain.NewError(domain.ExitFS, "install path is not a directory"), parent.Close())
	}
	// The private staging directory excludes other UIDs. A writable non-sticky
	// parent would let another UID rebind its name, so fail closed there.
	if parentInfo.Mode().Perm()&0o022 != 0 && parentInfo.Mode()&os.ModeSticky == 0 {
		return nil, errors.Join(domain.NewError(domain.ExitFS, "install directory is group/world writable without sticky-bit protection; refusing staging custody"), parent.Close())
	}

	for attempt := 0; attempt < 4; attempt++ {
		stageName, err := randomStageName()
		if err != nil {
			return nil, errors.Join(domain.NewError(domain.ExitFS, "generate staging name: "+err.Error()), parent.Close())
		}
		if err := unix.Mkdirat(parentFD, stageName, 0o700); err != nil {
			if errors.Is(err, unix.EEXIST) {
				continue
			}
			return nil, errors.Join(domain.NewError(domain.ExitFS, "create private staging directory: "+err.Error()), parent.Close())
		}
		stageFD, err := unix.Openat(parentFD, stageName, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
		if err != nil {
			_ = unix.Unlinkat(parentFD, stageName, unix.AT_REMOVEDIR)
			return nil, errors.Join(domain.NewError(domain.ExitFS, "open private staging directory: "+err.Error()), parent.Close())
		}
		stageDir := os.NewFile(uintptr(stageFD), filepath.Join(canonical, stageName))
		fileFD, err := unix.Openat(stageFD, "payload", unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0o600)
		if err != nil {
			_ = stageDir.Close()
			_ = unix.Unlinkat(parentFD, stageName, unix.AT_REMOVEDIR)
			return nil, errors.Join(domain.NewError(domain.ExitFS, "create staged payload: "+err.Error()), parent.Close())
		}
		file := os.NewFile(uintptr(fileFD), filepath.Join(canonical, stageName, "payload"))
		if _, err := file.Stat(); err != nil {
			_ = unix.Unlinkat(stageFD, "payload", 0)
			_ = file.Close()
			_ = stageDir.Close()
			_ = unix.Unlinkat(parentFD, stageName, unix.AT_REMOVEDIR)
			return nil, errors.Join(domain.NewError(domain.ExitFS, "inspect staged payload: "+err.Error()), parent.Close())
		}
		stage := &stagedFile{
			file: file,
			path: filepath.Join(canonical, stageName, "payload"),
		}
		stage.publishFunc = func(name string, replace bool) error {
			// Both operations below are relative to the held staging directory
			// handle, not its replaceable parent pathname. Its 0700 mode keeps
			// other UIDs out; a same-UID process shares this user's authority.
			if !sameUnixInode(fileFD, stageFD, "payload") {
				return domain.NewError(domain.ExitFS, "staged file identity changed; preserve "+stage.path)
			}
			if replace {
				var target unix.Stat_t
				err := unix.Fstatat(parentFD, name, &target, unix.AT_SYMLINK_NOFOLLOW)
				if err == nil && target.Mode&unix.S_IFMT != unix.S_IFREG {
					return domain.NewError(domain.ExitFS, "install destination must be a regular file")
				}
				if err != nil && !errors.Is(err, unix.ENOENT) {
					return domain.NewError(domain.ExitFS, "inspect install destination: "+err.Error())
				}
				if err := unix.Renameat(stageFD, "payload", parentFD, name); err != nil {
					return domain.NewError(domain.ExitFS, "replace: "+err.Error())
				}
			} else if err := unix.Linkat(stageFD, "payload", parentFD, name, 0); err != nil {
				return domain.NewError(domain.ExitFS, "exclusive publish: "+err.Error())
			}
			if !sameUnixInode(fileFD, parentFD, name) {
				return domain.NewError(domain.ExitFS, "published destination identity changed")
			}
			return nil
		}
		stage.cleanupFunc = func(published bool) error {
			var result error
			// Unlink through the original directory handle. A substituted
			// sibling name is never resolved for file cleanup.
			if sameUnixInode(fileFD, stageFD, "payload") {
				if err := unix.Unlinkat(stageFD, "payload", 0); err != nil && !errors.Is(err, unix.ENOENT) {
					result = errors.Join(result, fmt.Errorf("preserve staged payload at %q: %w", stage.path, err))
				}
			} else {
				var current unix.Stat_t
				if err := unix.Fstatat(stageFD, "payload", &current, unix.AT_SYMLINK_NOFOLLOW); err == nil {
					result = errors.Join(result, fmt.Errorf("preserve substituted staging entry at %q", stage.path))
				} else if !errors.Is(err, unix.ENOENT) {
					result = errors.Join(result, err)
				}
			}
			// Removing the directory itself is name-based, so do it only while
			// the parent still names the same held directory. Otherwise leave
			// the empty original directory and any foreign replacement intact.
			if sameUnixInode(stageFD, parentFD, stageName) {
				if err := unix.Unlinkat(parentFD, stageName, unix.AT_REMOVEDIR); err != nil && !errors.Is(err, unix.ENOENT) {
					result = errors.Join(result, fmt.Errorf("preserve staging directory at %q: %w", filepath.Dir(stage.path), err))
				}
			} else if !published {
				result = errors.Join(result, fmt.Errorf("preserve staging directory at %q: its parent name changed", filepath.Dir(stage.path)))
			}
			return errors.Join(result, file.Close(), stageDir.Close(), parent.Close())
		}
		stage.syncParentFunc = func() { _ = parent.Sync() }
		return stage, nil
	}
	return nil, errors.Join(domain.NewError(domain.ExitFS, "could not allocate a unique staging directory"), parent.Close())
}

func sameUnixInode(fileFD, directoryFD int, name string) bool {
	var held, named unix.Stat_t
	if unix.Fstat(fileFD, &held) != nil || unix.Fstatat(directoryFD, name, &named, unix.AT_SYMLINK_NOFOLLOW) != nil {
		return false
	}
	return held.Dev == named.Dev && held.Ino == named.Ino && held.Mode&unix.S_IFMT == named.Mode&unix.S_IFMT
}
