//go:build !windows

package fs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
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

// unixDirectoryChain retains every directory handle from / to the publication
// parent. Verification is relative to those handles; it never re-resolves the
// caller's mutable path or follows a substituted ancestor.
type unixDirectoryChain struct {
	handles []*os.File
	names   []string
}

func (chain *unixDirectoryChain) directory() *os.File {
	if chain == nil || len(chain.handles) == 0 {
		return nil
	}
	return chain.handles[len(chain.handles)-1]
}

func (chain *unixDirectoryChain) Close() error {
	if chain == nil {
		return nil
	}
	var result error
	for i := len(chain.handles) - 1; i >= 0; i-- {
		if chain.handles[i] != nil {
			result = errors.Join(result, chain.handles[i].Close())
		}
	}
	chain.handles = nil
	chain.names = nil
	return result
}

func openUnixDirectoryChain(path string) (*unixDirectoryChain, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, domain.NewError(domain.ExitFS, "resolve install directory: "+err.Error())
	}
	absolute = filepath.Clean(absolute)
	if !filepath.IsAbs(absolute) {
		return nil, domain.NewError(domain.ExitFS, "install directory must be absolute")
	}
	rootFD, err := unix.Open(string(filepath.Separator),
		unixDirectoryOpenFlags(absolute == string(filepath.Separator)), 0)
	if err != nil {
		return nil, domain.NewError(domain.ExitFS, "open install directory root: "+err.Error())
	}
	root := os.NewFile(uintptr(rootFD), string(filepath.Separator))
	if root == nil {
		_ = unix.Close(rootFD)
		return nil, domain.NewError(domain.ExitFS, "open install directory root: invalid handle")
	}
	chain := &unixDirectoryChain{handles: []*os.File{root}}
	relative := strings.TrimPrefix(absolute, string(filepath.Separator))
	if relative != "" {
		components := strings.Split(relative, string(filepath.Separator))
		currentPath := string(filepath.Separator)
		for i, name := range components {
			child, err := openUnixDirectoryComponent(chain.directory(), currentPath, name, i == len(components)-1)
			if err != nil {
				return nil, errors.Join(err, chain.Close())
			}
			chain.handles = append(chain.handles, child)
			chain.names = append(chain.names, name)
			currentPath = filepath.Join(currentPath, name)
		}
	}
	if err := chain.verify(); err != nil {
		return nil, errors.Join(err, chain.Close())
	}
	return chain, nil
}

func openUnixDirectoryComponent(parent *os.File, parentPath, name string, final bool) (*os.File, error) {
	if name == "" || name == "." || name == ".." {
		return nil, domain.NewError(domain.ExitFS, "install directory contains an invalid path component")
	}
	parentInfo, err := parent.Stat()
	if err != nil {
		return nil, domain.NewError(domain.ExitFS, "inspect install directory ancestor: "+err.Error())
	}
	if err := validateUnixStagingParent(parentInfo); err != nil {
		return nil, fmt.Errorf("install directory ancestor %q: %w", parentPath, err)
	}
	childFD, err := unix.Openat(int(parent.Fd()), name, unixDirectoryOpenFlags(final), 0)
	if err != nil {
		return nil, domain.NewError(domain.ExitFS, "open install directory component: "+err.Error())
	}
	child := os.NewFile(uintptr(childFD), filepath.Join(parentPath, name))
	childInfo, err := child.Stat()
	if err != nil {
		return nil, errors.Join(domain.NewError(domain.ExitFS, "inspect install directory component: "+err.Error()), child.Close())
	}
	label := "install directory ancestor"
	if final {
		label = "install directory"
	}
	if err := validateUnixStagingParent(childInfo); err != nil {
		return nil, errors.Join(fmt.Errorf("%s %q: %w", label, child.Name(), err), child.Close())
	}
	if !sameUnixInode(int(child.Fd()), int(parent.Fd()), name) {
		return nil, errors.Join(domain.NewError(domain.ExitFS, "install directory ancestor identity changed"), child.Close())
	}
	return child, nil
}

func (chain *unixDirectoryChain) verify() error {
	if chain == nil || len(chain.handles) == 0 || len(chain.names)+1 != len(chain.handles) {
		return domain.NewError(domain.ExitFS, "install directory handle chain is unavailable")
	}
	for i, handle := range chain.handles {
		info, err := handle.Stat()
		if err != nil {
			return domain.NewError(domain.ExitFS, "inspect held install directory: "+err.Error())
		}
		label := "install directory ancestor"
		if i == len(chain.handles)-1 {
			label = "install directory"
		}
		if err := validateUnixStagingParent(info); err != nil {
			return fmt.Errorf("%s %q: %w", label, handle.Name(), err)
		}
		if i > 0 && !sameUnixInode(int(handle.Fd()), int(chain.handles[i-1].Fd()), chain.names[i-1]) {
			return domain.NewError(domain.ExitFS, "install directory ancestor identity changed")
		}
	}
	return nil
}

func verifyUnixPublicationParent(chain *unixDirectoryChain) error {
	return chain.verify()
}

// Validate trust only through the held chain. The requested path is checked
// separately for reporting/installation semantics; it never grants authority
// to a different directory, even if a symlink is rebound between checks.
func verifyUnixRequestedDirectory(dir string, chain *unixDirectoryChain) error {
	if err := verifyUnixPublicationParent(chain); err != nil {
		return err
	}
	held, err := chain.directory().Stat()
	if err != nil {
		return domain.NewError(domain.ExitFS, "inspect held install directory: "+err.Error())
	}
	current, err := os.Stat(dir)
	if err != nil || !os.SameFile(held, current) {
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
