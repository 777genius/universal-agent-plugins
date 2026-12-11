package nativeconfig

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"syscall"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/atomicfile"
)

type osFiles struct{}
type conditionalOSFiles struct{ osFiles }

func (osFiles) ReadNoFollow(path string) ([]byte, os.FileMode, bool, error) {
	file, err := openNoFollow(path)
	if os.IsNotExist(err) {
		return nil, 0o600, false, nil
	}
	if errors.Is(err, syscall.ELOOP) {
		return nil, 0, false, fmt.Errorf("native config %s is a symbolic link, which is not edited in place: point the agent at the real file or manage this entry manually: %w", path, err)
	}
	if err != nil {
		return nil, 0, false, fmt.Errorf("open native config %s without following links: %w", path, err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, 0, false, fmt.Errorf("inspect native config: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, 0, false, fmt.Errorf("native config %s must be a regular file", path)
	}
	body, err := io.ReadAll(file)
	if err != nil {
		return nil, 0, false, fmt.Errorf("read native config: %w", err)
	}
	return body, info.Mode().Perm(), true, nil
}

func (osFiles) WriteAtomic(path string, body []byte, mode os.FileMode) error {
	return atomicfile.Write(path, body, mode)
}

func (files conditionalOSFiles) CompareAndSwap(path string, expected []byte, expectedExists bool, body []byte, mode os.FileMode) error {
	current, currentMode, exists, err := files.ReadNoFollow(path)
	if err != nil {
		return fmt.Errorf("re-read native config at replacement boundary: %w", err)
	}
	if exists != expectedExists || !bytes.Equal(current, expected) || expectedExists && currentMode.Perm() != mode.Perm() {
		return ErrConcurrentChange
	}
	return files.WriteAtomic(path, body, mode)
}

func (files conditionalOSFiles) RemoveIfUnchanged(path string, expected []byte) error {
	current, _, exists, err := files.ReadNoFollow(path)
	if err != nil {
		return fmt.Errorf("re-read native config at removal boundary: %w", err)
	}
	if !exists || !bytes.Equal(current, expected) {
		return ErrConcurrentChange
	}
	return files.RemoveNoFollow(path)
}

func (osFiles) RemoveNoFollow(path string) error {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("inspect native config before remove: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return fmt.Errorf("native config remove target must be a regular file")
	}
	return os.Remove(path)
}
