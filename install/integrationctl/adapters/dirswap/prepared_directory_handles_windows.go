//go:build windows

package dirswap

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// Retain a parent handle with add-subdirectory authority and no delete sharing.
// The staging identity handle stays readable and permits the separately
// validated DELETE handle used for the final rename.
func openPreparedDirectoryHandles(path string, parent *os.File, stagedInfo os.FileInfo) (*os.File, *os.File, error) {
	parentInfo, err := parent.Stat()
	if err != nil {
		return nil, nil, err
	}
	const parentAccess = 0x0004 | 0x0080 | 0x00100000 // FILE_ADD_SUBDIRECTORY | FILE_READ_ATTRIBUTES | SYNCHRONIZE
	parentFile, err := openPreparedWindowsDirectory(filepath.Dir(path), parentInfo, parentAccess, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE)
	if err != nil {
		return nil, nil, fmt.Errorf("open prepared publication parent: %w", err)
	}
	const stagingAccess = 0x0001 | 0x0080 | 0x00100000 // FILE_LIST_DIRECTORY | FILE_READ_ATTRIBUTES | SYNCHRONIZE
	stagingFile, err := openPreparedWindowsDirectory(path, stagedInfo, stagingAccess, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE)
	if err != nil {
		return nil, nil, errors.Join(fmt.Errorf("open prepared staging identity: %w", err), parentFile.Close())
	}
	return parentFile, stagingFile, nil
}

func openPreparedWindowsDirectory(path string, expected os.FileInfo, access, share uint32) (*os.File, error) {
	name, err := renamePathUTF16(path)
	if err != nil {
		return nil, err
	}
	handle, err := windows.CreateFile(name, access, share, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, err
	}
	file := os.NewFile(uintptr(handle), path)
	if err := validatePreparedWindowsDirectory(file, expected); err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return file, nil
}

func validatePreparedWindowsDirectory(file *os.File, expected os.FileInfo) error {
	opened, err := file.Stat()
	if err != nil {
		return err
	}
	if !opened.IsDir() || !os.SameFile(expected, opened) {
		return fmt.Errorf("prepared directory changed while opening handle")
	}
	var native windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(windows.Handle(file.Fd()), &native); err != nil {
		return err
	}
	if native.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY == 0 ||
		native.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		return fmt.Errorf("prepared object is not an ordinary directory")
	}
	return nil
}
