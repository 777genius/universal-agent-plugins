//go:build windows

package dirswap

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// Retain a parent handle with add-file authority and no delete sharing. The
// staging identity handle remains read-only so content verification can open
// the tree; the final rename opens a separate DELETE handle after revalidation.
func openPreparedDirectoryHandles(path string, parent *os.File, stagedInfo os.FileInfo) (*os.File, *os.File, error) {
	parentName, err := renamePathUTF16(filepath.Dir(path))
	if err != nil {
		return nil, nil, err
	}
	const parentAccess = 0x0004 | 0x0080 | 0x00100000 // FILE_ADD_SUBDIRECTORY | FILE_READ_ATTRIBUTES | SYNCHRONIZE
	parentHandle, err := windows.CreateFile(parentName, parentAccess, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, nil, fmt.Errorf("open prepared publication parent handle: %w", err)
	}
	parentFile := os.NewFile(uintptr(parentHandle), filepath.Dir(path))
	originalParentInfo, err := parent.Stat()
	if err != nil {
		_ = parentFile.Close()
		return nil, nil, err
	}
	openedParentInfo, err := parentFile.Stat()
	if err != nil || !openedParentInfo.IsDir() || !os.SameFile(originalParentInfo, openedParentInfo) {
		_ = parentFile.Close()
		if err != nil {
			return nil, nil, fmt.Errorf("inspect prepared publication parent handle: %w", err)
		}
		return nil, nil, fmt.Errorf("prepared publication parent changed while opening handle")
	}
	var parentNative windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(parentHandle, &parentNative); err != nil {
		_ = parentFile.Close()
		return nil, nil, fmt.Errorf("inspect prepared publication parent attributes: %w", err)
	}
	if parentNative.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY == 0 ||
		parentNative.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		_ = parentFile.Close()
		return nil, nil, fmt.Errorf("prepared publication parent is not an ordinary directory")
	}

	stagingName, err := renamePathUTF16(path)
	if err != nil {
		_ = parentFile.Close()
		return nil, nil, err
	}
	const stagingAccess = 0x0001 | 0x0080 | 0x00100000 // FILE_LIST_DIRECTORY | FILE_READ_ATTRIBUTES | SYNCHRONIZE
	stagingHandle, err := windows.CreateFile(stagingName, stagingAccess,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		_ = parentFile.Close()
		return nil, nil, fmt.Errorf("open prepared staging identity handle: %w", err)
	}
	stagingFile := os.NewFile(uintptr(stagingHandle), path)
	openedStagingInfo, err := stagingFile.Stat()
	if err != nil || !openedStagingInfo.IsDir() || !os.SameFile(stagedInfo, openedStagingInfo) {
		_ = stagingFile.Close()
		_ = parentFile.Close()
		if err != nil {
			return nil, nil, fmt.Errorf("inspect prepared staging directory handle: %w", err)
		}
		return nil, nil, fmt.Errorf("prepared staging directory changed while opening identity handle")
	}
	var stagingNative windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(stagingHandle, &stagingNative); err != nil {
		_ = stagingFile.Close()
		_ = parentFile.Close()
		return nil, nil, fmt.Errorf("inspect prepared staging directory attributes: %w", err)
	}
	if stagingNative.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY == 0 ||
		stagingNative.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		_ = stagingFile.Close()
		_ = parentFile.Close()
		return nil, nil, fmt.Errorf("prepared staging object is not an ordinary directory")
	}
	return parentFile, stagingFile, nil
}
