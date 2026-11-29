//go:build windows

package fs

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// MoveFile refuses an existing destination; source and target are siblings.
// It also works on Windows filesystems without hardlink support.
func publishExclusive(source, target string) error {
	from, err := publicationPathUTF16(source)
	if err == nil {
		var to *uint16
		to, err = publicationPathUTF16(target)
		if err == nil {
			err = syscall.MoveFile(from, to)
		}
	}
	if err != nil {
		return &os.LinkError{Op: "publish", Old: source, New: target, Err: err}
	}
	return nil
}

func publicationPathUTF16(path string) (*uint16, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(absolute, `\\?\`) && !strings.HasPrefix(absolute, `\\.\`) && len(absolute) >= 248 {
		if strings.HasPrefix(absolute, `\\`) {
			absolute = `\\?\UNC\` + absolute[2:]
		} else {
			absolute = `\\?\` + absolute
		}
	}
	return syscall.UTF16PtrFromString(absolute)
}
