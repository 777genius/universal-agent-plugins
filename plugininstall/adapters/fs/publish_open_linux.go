//go:build linux

package fs

import "golang.org/x/sys/unix"

// Intermediate directories need search permission, not read permission.
// Only the final publication parent must support directory Sync.
func unixDirectoryOpenFlags(final bool) int {
	flags := unix.O_DIRECTORY | unix.O_CLOEXEC | unix.O_NOFOLLOW
	if final {
		return flags | unix.O_RDONLY
	}
	return flags | unix.O_PATH
}
