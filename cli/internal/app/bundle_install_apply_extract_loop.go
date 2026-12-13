package app

import (
	"archive/tar"
	"io"
	"os"
)

func extractBundleArchive(tr *tar.Reader, dest *os.Root) error {
	policy := newBundleArchivePolicy()
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if err := extractBundleArchiveEntry(tr, dest, hdr, policy); err != nil {
			return err
		}
	}
}
