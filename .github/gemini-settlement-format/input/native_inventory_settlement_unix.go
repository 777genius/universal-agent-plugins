//go:build !windows && !darwin

package gemini

import (
	"errors"
	"fmt"
	"io"
	"os"
	"syscall"
)

func emptyGeminiInventoryDirectory(file *os.File) error {
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return err
	}
	if _, err := file.Readdirnames(1); err != io.EOF {
		return fmt.Errorf("Gemini registry lease is not empty")
	}
	return nil
}

func unlinkedGeminiInventoryDirectory(file *os.File) error {
	info, err := file.Stat()
	if err != nil {
		return err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Nlink != 0 {
		return fmt.Errorf("Gemini registry lease was renamed instead of removed")
	}
	return nil
}

// Linux getdents returns ENOENT for an opened directory after rmdir.
// This exception belongs only to the final removed-lease observation.
func emptyRemovedGeminiInventoryDirectory(file *os.File) error {
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return err
	}
	names, err := file.Readdirnames(1)
	if len(names) == 0 && err == io.EOF {
		return nil
	}
	if len(names) != 0 || !errors.Is(err, syscall.ENOENT) {
		return fmt.Errorf("Gemini removed registry lease is not empty")
	}
	info, statErr := file.Stat()
	if statErr != nil || !info.IsDir() {
		return fmt.Errorf("Gemini removed registry lease is not an ordinary directory")
	}
	if err := unlinkedGeminiInventoryDirectory(file); err != nil {
		return err
	}
	return nil
}

func observeGeminiInventoryRemoval(file *os.File) (func() error, func(), error) {
	return func() error { return unlinkedGeminiInventoryDirectory(file) }, func() {}, nil
}
