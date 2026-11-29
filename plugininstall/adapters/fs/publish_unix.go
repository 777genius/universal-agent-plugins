//go:build !windows

package fs

import "os"

// Linking the fully prepared same-directory inode publishes it atomically
// without replacement. Unsupported filesystems fail closed.
func publishExclusive(source, target string) error { return os.Link(source, target) }
