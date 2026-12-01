//go:build windows

package dirswap

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/sys/windows"
)

// A real metadata-only witness resolves lazy Windows FileInfo identity before
// opening a data reader. Go's lazy identity lookup opens with zero sharing,
// which conflicts with our own reader even when the named file is unchanged.
// Keep the witness until the data handle is open, then hand off its stable
// observation for the existing named-to-opened identity check.
func openPublicationFile(path string, before os.FileInfo) (reader *os.File, observed os.FileInfo, resultErr error) {
	witness, err := openPublicationWitness(path)
	if err != nil {
		return nil, nil, err
	}
	defer func() {
		if err := witness.Close(); err != nil {
			resultErr = errors.Join(resultErr, err)
			if reader != nil {
				resultErr = errors.Join(resultErr, reader.Close())
				reader = nil
			}
		}
	}()
	observed, err = witness.Stat()
	if err != nil {
		return nil, nil, err
	}
	if !observed.Mode().IsRegular() || before.Mode() != observed.Mode() ||
		before.Size() != observed.Size() || !before.ModTime().Equal(observed.ModTime()) ||
		!samePublicationMetadata(before, observed) || !os.SameFile(before, observed) {
		return nil, nil, fmt.Errorf("publication file replaced while acquiring metadata witness")
	}
	reader, err = os.Open(path)
	return reader, observed, err
}

func openPublicationWitness(path string) (*os.File, error) {
	// Reuse the existing lexical Win32 preparation so deep members retain
	// Go's long-path support without changing short/device path lookup.
	name, err := renamePathUTF16(path)
	if err != nil {
		return nil, err
	}
	handle, err := windows.CreateFile(name, 0,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(handle), path), nil
}

// Compare the already captured native volume/file ID with a fresh metadata
// handle, rather than asking SameFile to reopen a lazy root observation with
// zero sharing while publication custody may hold directory readers.
func verifyPublicationRoot(path string, _ os.FileInfo, after os.FileInfo, identity string) error {
	if !after.IsDir() || after.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("publication root replaced while hashing")
	}
	current, err := directoryIdentity(path, after)
	if err != nil {
		return err
	}
	if current != identity {
		return fmt.Errorf("publication root replaced while hashing")
	}
	return nil
}
