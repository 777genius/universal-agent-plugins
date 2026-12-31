//go:build linux || darwin

package filesystem

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

func validateArtifactPrivateDirectory(state *heldArtifactProject) error {
	if err := state.revalidate(); err != nil {
		return err
	}
	for path := state.canonical; ; path = filepath.Dir(path) {
		info, err := os.Lstat(path)
		if err != nil || !ordinaryArtifactDirectory(info) {
			return errors.Join(err, fmt.Errorf("artifact state ancestor is not an ordinary directory"))
		}
		if err := validateArtifactStateAncestor(info, path == state.canonical); err != nil {
			return err
		}
		if filepath.Dir(path) == path {
			break
		}
	}
	return state.revalidate()
}

func validateArtifactStateAncestor(info os.FileInfo, private bool) error {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat == nil {
		return fmt.Errorf("artifact directory ownership unavailable")
	}
	uid := uint32(os.Geteuid())
	if private {
		if stat.Uid != uid || info.Mode().Perm() != 0700 {
			return fmt.Errorf("artifact state directory must be owned by the current user and private")
		}
		return nil
	}
	// A root-owned sticky temporary directory cannot let another ordinary
	// user replace our directory entry. Other writable ancestry is refused.
	if stat.Uid != uid && stat.Uid != 0 || info.Mode().Perm()&0022 != 0 && !(stat.Uid == 0 && info.Mode()&os.ModeSticky != 0) {
		return fmt.Errorf("artifact state directory has an untrusted ancestor")
	}
	return nil
}

func validateArtifactPrivateFile(file *os.File) error {
	info, err := file.Stat()
	if err != nil {
		return err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat == nil || stat.Uid != uint32(os.Geteuid()) || info.Mode().Perm() != 0600 {
		return fmt.Errorf("artifact state anchor must be owned by the current user and private")
	}
	_, err = artifactLeafIdentity(file)
	return err
}

func validateArtifactCleanupDirectory(info os.FileInfo) error {
	if !ordinaryArtifactDirectory(info) {
		return fmt.Errorf("artifact cleanup requires an ordinary private directory")
	}
	return validateArtifactStateAncestor(info, true)
}

func validateArtifactMutationProject(project *heldArtifactProject) error {
	if err := project.revalidate(); err != nil {
		return err
	}
	for path := project.canonical; ; path = filepath.Dir(path) {
		info, err := os.Lstat(path)
		if err != nil || !ordinaryArtifactDirectory(info) {
			return errors.Join(err, fmt.Errorf("artifact project has an unsafe ancestor"))
		}
		if path == project.canonical {
			if err := validateArtifactMutationDirectory(info); err != nil {
				return err
			}
		} else if err := validateArtifactStateAncestor(info, false); err != nil {
			return err
		}
		if filepath.Dir(path) == path {
			break
		}
	}
	return project.revalidate()
}

func validateArtifactMutationDirectory(info os.FileInfo) error {
	if !ordinaryArtifactDirectory(info) {
		return fmt.Errorf("artifact mutation requires an ordinary directory")
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat == nil || stat.Uid != uint32(os.Geteuid()) || info.Mode().Perm()&0022 != 0 {
		return fmt.Errorf("artifact mutation parent must be controlled by the current user")
	}
	return nil
}

func validateArtifactMutationFile(info os.FileInfo) error {
	if !boundedArtifactFile(info) {
		return fmt.Errorf("artifact mutation requires an ordinary file")
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat == nil || stat.Uid != uint32(os.Geteuid()) || info.Mode().Perm()&0022 != 0 {
		return fmt.Errorf("artifact mutation file must be controlled by the current user")
	}
	return nil
}
