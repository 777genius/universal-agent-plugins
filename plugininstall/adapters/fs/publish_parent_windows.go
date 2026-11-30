//go:build windows

package fs

import (
	"errors"
	"path/filepath"
	"unsafe"

	"github.com/777genius/plugin-kit-ai/plugininstall/domain"
	"golang.org/x/sys/windows"
)

// The staging leaf is created in the held directory, not through its
// potentially rebound display path. The file handle denies write and delete
// sharing until handle-based publication or cleanup has completed.
func createPrivateStagedHandle(parent windows.Handle, name string) (windows.Handle, error) {
	leaf, err := windows.NewNTUnicodeString(name)
	if err != nil {
		return 0, err
	}
	attributes := windows.OBJECT_ATTRIBUTES{
		Length:        uint32(unsafe.Sizeof(windows.OBJECT_ATTRIBUTES{})),
		RootDirectory: parent,
		ObjectName:    leaf,
		Attributes:    windows.OBJ_CASE_INSENSITIVE,
	}
	var handle windows.Handle
	var status windows.IO_STATUS_BLOCK
	err = windows.NtCreateFile(&handle, windows.FILE_GENERIC_READ|windows.FILE_GENERIC_WRITE|windows.DELETE|windows.SYNCHRONIZE,
		&attributes, &status, nil, windows.FILE_ATTRIBUTE_TEMPORARY, windows.FILE_SHARE_READ,
		windows.FILE_CREATE, windows.FILE_NON_DIRECTORY_FILE|windows.FILE_OPEN_REPARSE_POINT|windows.FILE_SYNCHRONOUS_IO_NONALERT, 0, 0)
	return handle, err
}

func verifyWindowsPublicationParent(dir string, held windows.ByHandleFileInformation) error {
	canonical, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return domain.NewError(domain.ExitFS, "resolve requested install directory: "+err.Error())
	}
	name, err := publicationPathUTF16(canonical)
	if err != nil {
		return err
	}
	handle, err := windows.CreateFile(name, windows.FILE_READ_ATTRIBUTES,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil,
		windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return domain.NewError(domain.ExitFS, "open requested install directory: "+err.Error())
	}
	var current windows.ByHandleFileInformation
	infoErr := windows.GetFileInformationByHandle(handle, &current)
	closeErr := windows.CloseHandle(handle)
	if infoErr != nil || closeErr != nil {
		return errors.Join(domain.NewError(domain.ExitFS, "inspect requested install directory"), infoErr, closeErr)
	}
	if current.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY == 0 ||
		current.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 ||
		current.VolumeSerialNumber != held.VolumeSerialNumber ||
		current.FileIndexHigh != held.FileIndexHigh || current.FileIndexLow != held.FileIndexLow {
		return domain.NewError(domain.ExitFS, "requested install directory identity changed")
	}
	return nil
}
