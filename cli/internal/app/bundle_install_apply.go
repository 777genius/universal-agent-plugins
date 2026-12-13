package app

import (
	"errors"
	"fmt"
	"path/filepath"
)

func installBundleArchive(archivePath, dest string, force bool) (_ string, resultErr error) {
	dest = filepath.Clean(dest)
	absolute, err := filepath.Abs(dest)
	if err != nil {
		return "", err
	}
	if filepath.Dir(absolute) == absolute {
		return "", fmt.Errorf("bundle install refuses a filesystem root")
	}
	stage, err := prepareBundleInstallWorkspace(absolute)
	if err != nil {
		return "", err
	}
	cleanupStaging := true
	defer func() {
		resultErr = errors.Join(resultErr, stage.close(cleanupStaging))
	}()

	if err := stage.extractArchive(archivePath); err != nil {
		return "", err
	}
	if err := stage.verify(); err != nil {
		return "", err
	}
	if err := syncBundleDirectories(stage.path); err != nil {
		return "", err
	}
	if err := stage.verify(); err != nil {
		return "", err
	}
	proof, err := stage.sealPublication()
	if err != nil {
		return "", err
	}
	retain, err := replacePreparedBundle(stage.root, stage.path, stage.dest, force, proof, nil)
	if err != nil {
		cleanupStaging = !retain
		return "", err
	}
	cleanupStaging = false // publication moved staging to the destination
	return stage.dest, nil
}
