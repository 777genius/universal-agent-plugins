//go:build !windows

package nativeconfig

import (
	"os"
	"syscall"
)

// O_NONBLOCK keeps open from hanging on a FIFO planted at the config path; the
// regular-file check that follows then refuses it.
func openNoFollow(path string) (*os.File, error) {
	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(fd), path), nil
}
