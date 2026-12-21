//go:build linux || darwin

package filesystem

import (
	"fmt"
	"os"
	"syscall"
)

func artifactLeafIdentity(file *os.File) (string, error) {
	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat == nil || !info.Mode().IsRegular() || stat.Nlink != 1 || stat.Ino == 0 {
		return "", fmt.Errorf("artifact must be a single-link ordinary file with a physical identity")
	}
	return fmt.Sprintf("%d:%d", stat.Dev, stat.Ino), nil
}
