//go:build windows

package atomicfile

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

func moveVerifiedFileExclusive(from *os.File, old string, expected *os.File, to *os.File, newName string) (resultErr error) {
	defer runtime.KeepAlive(from)
	defer runtime.KeepAlive(expected)
	defer runtime.KeepAlive(to)
	source, err := openExclusiveMoveSource(from, old)
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, windows.CloseHandle(source)) }()
	if err := verifyExclusiveWindowsFile(source, windows.Handle(expected.Fd())); err != nil {
		return err
	}
	if err := renameExclusiveFileHandle(source, windows.Handle(to.Fd()), newName); err != nil {
		return &os.LinkError{Op: "move-exclusive", Old: old, New: newName, Err: err}
	}
	// The native operation moved the verified handle. Its name and content
	// must still be re-observed by the caller before committing any receipt.
	return nil
}

func openExclusiveMoveSource(parent *os.File, name string) (windows.Handle, error) {
	leaf, err := windows.NewNTUnicodeString(name)
	if err != nil {
		return 0, err
	}
	attributes := windows.OBJECT_ATTRIBUTES{RootDirectory: windows.Handle(parent.Fd()), ObjectName: leaf, Attributes: windows.OBJ_CASE_INSENSITIVE}
	attributes.Length = uint32(unsafe.Sizeof(attributes))
	var handle windows.Handle
	var status windows.IO_STATUS_BLOCK
	err = windows.NtCreateFile(&handle, windows.DELETE|windows.FILE_READ_ATTRIBUTES|windows.SYNCHRONIZE, &attributes, &status, nil, 0,
		windows.FILE_SHARE_READ, windows.FILE_OPEN, windows.FILE_NON_DIRECTORY_FILE|windows.FILE_OPEN_REPARSE_POINT|windows.FILE_SYNCHRONOUS_IO_NONALERT, 0, 0)
	if err != nil {
		return 0, fmt.Errorf("open exclusive move source: %w", err)
	}
	return handle, nil
}

func verifyExclusiveWindowsFile(source, expected windows.Handle) error {
	var actual, original windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(source, &actual); err != nil {
		return err
	}
	if err := windows.GetFileInformationByHandle(expected, &original); err != nil {
		return err
	}
	const refused = windows.FILE_ATTRIBUTE_DIRECTORY | windows.FILE_ATTRIBUTE_REPARSE_POINT | windows.FILE_ATTRIBUTE_DEVICE
	if actual.FileAttributes&refused != 0 || original.FileAttributes&refused != 0 || actual.NumberOfLinks != 1 || original.NumberOfLinks != 1 ||
		actual.VolumeSerialNumber == 0 || actual.FileIndexHigh == 0 && actual.FileIndexLow == 0 ||
		actual.VolumeSerialNumber != original.VolumeSerialNumber || actual.FileIndexHigh != original.FileIndexHigh || actual.FileIndexLow != original.FileIndexLow {
		return fmt.Errorf("exclusive file move source identity differs")
	}
	return nil
}

func renameExclusiveFileHandle(source, targetParent windows.Handle, name string) error {
	encoded, err := windows.UTF16FromString(name)
	if err != nil {
		return err
	}
	type renameInfo struct {
		ReplaceIfExists byte
		RootDirectory   windows.Handle
		FileNameLength  uint32
		FileName        [1]uint16
	}
	var header renameInfo
	length := len(encoded) - 1
	size := max(int(unsafe.Sizeof(header)), int(unsafe.Offsetof(header.FileName))+length*2)
	buffer := make([]byte, size)
	info := (*renameInfo)(unsafe.Pointer(&buffer[0]))
	info.RootDirectory = targetParent
	info.FileNameLength = uint32(length * 2)
	copy(unsafe.Slice(&info.FileName[0], length), encoded[:length])
	var status windows.IO_STATUS_BLOCK
	return windows.NtSetInformationFile(source, &status, &buffer[0], uint32(size), windows.FileRenameInformation)
}
