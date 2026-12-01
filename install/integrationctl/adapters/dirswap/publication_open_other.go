//go:build !windows

package dirswap

import (
	"fmt"
	"os"
)

func openPublicationFile(path string, before os.FileInfo) (*os.File, os.FileInfo, error) {
	file, err := os.Open(path)
	return file, before, err
}

func verifyPublicationRoot(_ string, before, after os.FileInfo, _ string) error {
	if !os.SameFile(before, after) {
		return fmt.Errorf("publication root replaced while hashing")
	}
	return nil
}
