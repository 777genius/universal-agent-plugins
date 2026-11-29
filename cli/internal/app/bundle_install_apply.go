package app

import (
	"fmt"
	"path/filepath"
)

func installBundleArchive(archivePath, dest string, force bool) (string, error) {
	dest = filepath.Clean(dest)
	absolute, err := filepath.Abs(dest)
	if err != nil {
		return "", err
	}
	if filepath.Dir(absolute) == absolute {
		return "", fmt.Errorf("bundle install refuses a filesystem root")
	}
	tmp, cleanup, err := prepareBundleInstallWorkspace(absolute)
	if err != nil {
		return "", err
	}
	cleanupStaging := true
	defer func() {
		if cleanupStaging {
			cleanup()
		}
	}()

	if err := extractBundleArchiveToDir(archivePath, tmp); err != nil {
		return "", err
	}
	if err := syncBundleDirectories(tmp); err != nil {
		return "", err
	}
	retain, err := replaceInstalledBundle(tmp, absolute, force)
	if err != nil {
		cleanupStaging = !retain
		return "", err
	}
	cleanupStaging = false // publication moved staging to the destination
	return dest, nil
}
