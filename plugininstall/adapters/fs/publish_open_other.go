//go:build !linux && !windows

package fs

import "golang.org/x/sys/unix"

func unixDirectoryOpenFlags(_ bool) int {
	return unix.O_RDONLY | unix.O_DIRECTORY | unix.O_CLOEXEC | unix.O_NOFOLLOW
}
