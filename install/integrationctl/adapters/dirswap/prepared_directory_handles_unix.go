//go:build darwin || (linux && (amd64 || arm64))

package dirswap

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/unix"
)

// Keep the original parent descriptor and open the staging directory relative
// to it. Other UIDs cannot rebind the staging name: reject writable
// non-sticky parents and untrusted directory owners; the staging entry is ours.
func openPreparedDirectoryHandles(path string, parent *os.File, stagedInfo os.FileInfo) (*os.File, *os.File, error) {
	parentInfo, err := parent.Stat()
	if err != nil {
		return nil, nil, fmt.Errorf("inspect prepared publication parent: %w", err)
	}
	if err := ValidatePreparedDirectoryParent(parentInfo); err != nil {
		return nil, nil, err
	}
	if stagedInfo.Mode().Perm()&0o022 != 0 {
		return nil, nil, fmt.Errorf("prepared staging directory is group/world writable")
	}
	stat, ok := stagedInfo.Sys().(*syscall.Stat_t)
	if !ok || int64(stat.Uid) != int64(os.Geteuid()) {
		return nil, nil, fmt.Errorf("prepared staging directory is not owned by the current user")
	}
	parentFD, err := unix.Dup(int(parent.Fd()))
	if err != nil {
		return nil, nil, fmt.Errorf("duplicate prepared publication parent: %w", err)
	}
	unix.CloseOnExec(parentFD)
	parentHandle := os.NewFile(uintptr(parentFD), filepath.Dir(path))
	stagingFD, err := unix.Openat(parentFD, filepath.Base(path), unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	if err != nil {
		_ = parentHandle.Close()
		return nil, nil, fmt.Errorf("open prepared staging directory relative to held parent: %w", err)
	}
	stagingHandle := os.NewFile(uintptr(stagingFD), path)
	openedInfo, err := stagingHandle.Stat()
	if err != nil || !openedInfo.IsDir() || !os.SameFile(stagedInfo, openedInfo) {
		_ = stagingHandle.Close()
		_ = parentHandle.Close()
		if err != nil {
			return nil, nil, fmt.Errorf("inspect prepared staging directory handle: %w", err)
		}
		return nil, nil, fmt.Errorf("prepared staging directory changed while acquiring handle")
	}
	return parentHandle, stagingHandle, nil
}
