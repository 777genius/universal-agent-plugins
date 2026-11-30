//go:build windows

package dirswap

import (
	"errors"
	"fmt"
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
	heldInfo, err := custody.staging.Stat()
	if err != nil {
		return err
	}
	const stagingAccess = 0x00010000 | 0x0001 | 0x0080 | 0x00100000 // DELETE | FILE_LIST_DIRECTORY | FILE_READ_ATTRIBUTES | SYNCHRONIZE
	stagingFile, err := openPreparedWindowsDirectory(stagingPath, heldInfo, stagingAccess, windows.FILE_SHARE_READ)
	if err != nil {
		return fmt.Errorf("open prepared staging directory for exclusive rename: %w", err)
	}
	renameErr := renamePreparedDirectoryHandle(windows.Handle(stagingFile.Fd()), windows.Handle(custody.parent.Fd()), filepath.Base(activePath))
	closeErr := stagingFile.Close()
	if renameErr != nil {
		return errors.Join(fmt.Errorf("activate held prepared staging directory: %w", renameErr), closeErr)
	}
	if closeErr != nil {
		return closeErr
	}
	if err := matchesDirectoryIdentity(activePath, proof.identity); err != nil {
		return err
	}
	if err := matchesProof(activePath, proof.identity, proof.digest); err != nil {
		return err
	}
	return custody.Close()
}

func renamePreparedDirectoryHandle(staging, parent windows.Handle, name string) error {
	encoded, err := windows.UTF16FromString(name)
	if err != nil {
		return err
	}
	encoded = encoded[:len(encoded)-1]
	// Retain the parent-relative NT record, including the minimum struct
	// size required even for a single-character destination.
	bufferSize := int(unsafe.Sizeof(preparedDirectoryRenameInformation{})) + len(encoded)*2
	buffer := make([]byte, bufferSize)
	info := (*preparedDirectoryRenameInformation)(unsafe.Pointer(&buffer[0]))
	info.rootDirectory = parent
	info.fileNameLength = uint32(len(encoded) * 2)
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(&info.fileName[0])), len(encoded)), encoded)
	var status windows.IO_STATUS_BLOCK
	return windows.NtSetInformationFile(staging, &status, &buffer[0], uint32(len(buffer)), windows.FileRenameInformation)
}
