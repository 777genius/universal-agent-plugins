//go:build windows

package processlock

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/sys/windows"
)

func acquireFile(file *os.File) error {
	overlapped := new(windows.Overlapped)
	return windows.LockFileEx(
		windows.Handle(file.Fd()),
		windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY,
		0,
		1,
		0,
		overlapped,
	)
}

func releaseFile(file *os.File) error {
	overlapped := new(windows.Overlapped)
	return windows.UnlockFileEx(windows.Handle(file.Fd()), 0, 1, 0, overlapped)
}

func openLockFile(path string, create bool) (*os.File, error) {
	name, err := lockPathUTF16(path)
	if err != nil {
		return nil, err
	}
	disposition := uint32(windows.OPEN_EXISTING)
	if create {
		disposition = windows.OPEN_ALWAYS
	}
	handle, err := windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE,
		// Retain the legacy no-delete-sharing contract for the lifetime of
		// the lock. A second process must not rename the locked inode away.
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		nil, disposition, windows.FILE_ATTRIBUTE_NORMAL|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(handle), path), nil
}

func requireSingleLockLink(file *os.File) error {
	handle := windows.Handle(file.Fd())
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(handle, &info); err != nil {
		return err
	}
	kind, err := windows.GetFileType(handle)
	if err != nil {
		return err
	}
	if kind != windows.FILE_TYPE_DISK || info.NumberOfLinks != 1 ||
		info.FileAttributes&(windows.FILE_ATTRIBUTE_REPARSE_POINT|windows.FILE_ATTRIBUTE_DIRECTORY) != 0 {
		return fmt.Errorf("mutation lock must be a single-link regular file without reparse points")
	}
	return nil
}

// Keep the same long-path behavior as os.OpenFile for project namespaces.
func lockPathUTF16(path string) (*uint16, error) {
	if strings.HasPrefix(path, `\\?\`) || strings.HasPrefix(path, `\\.\`) || strings.HasPrefix(path, `\??\`) {
		return windows.UTF16PtrFromString(path)
	}
	absolute, err := windows.FullPath(path)
	if err != nil {
		return nil, err
	}
	if len(absolute) >= 248 {
		if strings.HasPrefix(absolute, `\\`) {
			absolute = `\\?\UNC\` + absolute[2:]
		} else {
			absolute = `\\?\` + absolute
		}
	}
	return windows.UTF16PtrFromString(absolute)
}

func openLockParentDirectory(path string) (*os.File, error) {
	return os.Open(path)
}
