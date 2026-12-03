//go:build windows

package nativeconfig

import (
	"errors"
	"fmt"
	"os"
	"time"

	"golang.org/x/sys/windows"
)

func lockNativeConfig(path string) (func() error, error) {
	return lockNativeConfigWithin(path, nativeConfigLockAcquireTimeout)
}

func lockNativeConfigWithin(path string, timeout time.Duration) (func() error, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	handle, err := windows.CreateFile(
		name,
		windows.GENERIC_READ|windows.GENERIC_WRITE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		nil,
		windows.OPEN_ALWAYS,
		windows.FILE_ATTRIBUTE_NORMAL|windows.FILE_FLAG_OPEN_REPARSE_POINT,
		0,
	)
	if err != nil {
		return nil, err
	}
	file := os.NewFile(uintptr(handle), path)
	return lockNativeConfigFileWithin(file, timeout)
}

func lockNativeConfigFile(file *os.File) (func() error, error) {
	return lockNativeConfigFileWithin(file, nativeConfigLockAcquireTimeout)
}

func lockNativeConfigFileWithin(file *os.File, timeout time.Duration) (func() error, error) {
	handle := windows.Handle(file.Fd())
	closeOnError := func(err error) (func() error, error) {
		_ = file.Close()
		return nil, err
	}
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(handle, &info); err != nil {
		return closeOnError(err)
	}
	if info.FileAttributes&(windows.FILE_ATTRIBUTE_REPARSE_POINT|windows.FILE_ATTRIBUTE_DIRECTORY) != 0 {
		return closeOnError(fmt.Errorf("native config lock must be a regular non-reparse file"))
	}
	fileType, err := windows.GetFileType(handle)
	if err != nil || fileType != windows.FILE_TYPE_DISK {
		if err == nil {
			err = fmt.Errorf("native config lock must be a regular disk file")
		}
		return closeOnError(err)
	}
	overlapped := new(windows.Overlapped)
	err = acquireLockWithin(file.Name(), timeout, nativeConfigLockPollInterval, func() (bool, error) {
		err := windows.LockFileEx(handle, windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, overlapped)
		switch err {
		case nil:
			return true, nil
		case windows.ERROR_LOCK_VIOLATION, windows.ERROR_IO_PENDING:
			return false, nil
		default:
			return false, err
		}
	})
	if err != nil {
		return closeOnError(err)
	}
	return func() error {
		unlockErr := windows.UnlockFileEx(handle, 0, 1, 0, overlapped)
		closeErr := file.Close()
		return errors.Join(unlockErr, closeErr)
	}, nil
}
