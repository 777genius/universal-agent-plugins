//go:build !windows

package nativeconfig

import (
	"errors"
	"fmt"
	"os"
	"syscall"
	"time"
)

func lockNativeConfig(path string) (func() error, error) {
	return lockNativeConfigWithin(path, nativeConfigLockAcquireTimeout)
}

func lockNativeConfigWithin(path string, timeout time.Duration) (func() error, error) {
	fd, err := syscall.Open(path, syscall.O_CREAT|syscall.O_RDWR|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0o600)
	if err != nil {
		return nil, err
	}
	file := os.NewFile(uintptr(fd), path)
	return lockNativeConfigFileWithin(file, timeout)
}

func lockNativeConfigFile(file *os.File) (func() error, error) {
	return lockNativeConfigFileWithin(file, nativeConfigLockAcquireTimeout)
}

func lockNativeConfigFileWithin(file *os.File, timeout time.Duration) (func() error, error) {
	fd := int(file.Fd())
	closeOnError := func(err error) (func() error, error) {
		_ = file.Close()
		return nil, err
	}
	info, err := file.Stat()
	if err != nil {
		return closeOnError(err)
	}
	if !info.Mode().IsRegular() {
		return closeOnError(fmt.Errorf("native config lock must be a regular file"))
	}
	err = acquireLockWithin(file.Name(), timeout, nativeConfigLockPollInterval, func() (bool, error) {
		switch err := syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB); err {
		case nil:
			return true, nil
		case syscall.EWOULDBLOCK, syscall.EINTR:
			return false, nil
		default:
			return false, err
		}
	})
	if err != nil {
		return closeOnError(err)
	}
	return func() error {
		unlockErr := syscall.Flock(fd, syscall.LOCK_UN)
		closeErr := file.Close()
		return errors.Join(unlockErr, closeErr)
	}, nil
}
