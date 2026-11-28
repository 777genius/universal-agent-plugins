//go:build !windows

package gemini

import (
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
