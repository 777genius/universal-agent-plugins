//go:build windows

package dirswap

import (
	"fmt"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

type preparedDirectoryRenameInformation struct {
	replaceIfExists uint32
	rootDirectory   windows.Handle
	fileNameLength  uint32
	fileName        [1]uint16
}

func renamePreparedDirectory(proof PreparedPublication, stagingPath, activePath string) error {
	custody, err := verifyPreparedDirectoryForRename(proof, stagingPath, activePath)
	if err != nil {
		return err
	}
	stagingName, err := renamePathUTF16(stagingPath)
	if err != nil {
		return err
	}
	const stagingAccess = 0x00010000 | 0x0001 | 0x0080 | 0x00100000 // DELETE | FILE_LIST_DIRECTORY | FILE_READ_ATTRIBUTES | SYNCHRONIZE
	stagingHandle, err := windows.CreateFile(stagingName, stagingAccess, windows.FILE_SHARE_READ,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return fmt.Errorf("open prepared staging directory for exclusive rename: %w", err)
	}
	stagingFile := os.NewFile(uintptr(stagingHandle), stagingPath)
	heldInfo, err := custody.staging.Stat()
	if err != nil {
		_ = stagingFile.Close()
		return err
	}
	renameInfo, err := stagingFile.Stat()
	if err != nil || !renameInfo.IsDir() || !os.SameFile(heldInfo, renameInfo) {
		_ = stagingFile.Close()
		if err != nil {
			return fmt.Errorf("inspect exclusive prepared staging handle: %w", err)
		}
		return fmt.Errorf("staging directory changed before exclusive handle acquisition")
	}
	var native windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(stagingHandle, &native); err != nil {
		_ = stagingFile.Close()
		return err
	}
	if native.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY == 0 ||
		native.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		_ = stagingFile.Close()
		return fmt.Errorf("exclusive prepared staging handle is not an ordinary directory")
	}

	encoded, err := windows.UTF16FromString(filepath.Base(activePath))
	if err != nil {
		_ = stagingFile.Close()
		return err
	}
	encoded = encoded[:len(encoded)-1]
	// Keep the held parent as the native rename root rather than converting
	// the target back to an absolute path in the Win32 wrapper.
	bufferSize := int(unsafe.Sizeof(preparedDirectoryRenameInformation{})) + len(encoded)*2
	buffer := make([]byte, bufferSize)
	info := (*preparedDirectoryRenameInformation)(unsafe.Pointer(&buffer[0]))
	info.rootDirectory = windows.Handle(custody.parent.Fd())
	info.fileNameLength = uint32(len(encoded) * 2)
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(&info.fileName[0])), len(encoded)), encoded)
	var status windows.IO_STATUS_BLOCK
	if err := windows.NtSetInformationFile(stagingHandle, &status, &buffer[0], uint32(len(buffer)), windows.FileRenameInformation); err != nil {
		_ = stagingFile.Close()
		return fmt.Errorf("activate held prepared staging directory: %w", err)
	}
	if err := stagingFile.Close(); err != nil {
		return err
	}
	if err := matchesDirectoryIdentity(activePath, proof.identity); err != nil {
		return err
	}
	if err := matchesProof(activePath, proof.identity, proof.digest); err != nil {
		return err
	}
	return custody.Close()
}
