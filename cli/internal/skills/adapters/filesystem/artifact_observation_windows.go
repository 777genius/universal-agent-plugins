//go:build windows

package filesystem

import (
	"fmt"
	"os"
	"runtime"

	"golang.org/x/sys/windows"
)

func artifactLeafIdentity(file *os.File) (string, error) {
	defer runtime.KeepAlive(file)
	handle := windows.Handle(file.Fd())
	kind, err := windows.GetFileType(handle)
	if err != nil {
		return "", err
	}
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(handle, &info); err != nil {
		return "", err
	}
	const refused = windows.FILE_ATTRIBUTE_DIRECTORY | windows.FILE_ATTRIBUTE_REPARSE_POINT |
		windows.FILE_ATTRIBUTE_DEVICE | windows.FILE_ATTRIBUTE_OFFLINE | windows.FILE_ATTRIBUTE_RECALL_ON_OPEN |
		windows.FILE_ATTRIBUTE_RECALL_ON_DATA_ACCESS
	if kind != windows.FILE_TYPE_DISK || info.FileAttributes&refused != 0 || info.NumberOfLinks != 1 ||
		info.VolumeSerialNumber == 0 || info.FileIndexHigh == 0 && info.FileIndexLow == 0 {
		return "", fmt.Errorf("artifact must be a single-link ordinary disk file with a physical identity")
	}
	return fmt.Sprintf("%d:%d:%d", info.VolumeSerialNumber, info.FileIndexHigh, info.FileIndexLow), nil
}
