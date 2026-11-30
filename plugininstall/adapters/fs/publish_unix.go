//go:build !windows

package fs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/777genius/plugin-kit-ai/plugininstall/domain"
	"golang.org/x/sys/unix"
)

type unixStage struct {
	chain      *unixDirectoryChain
	dir        *os.File
	file       *os.File
	name       string
	parentPath string
}

func createStagedFile(dir string) (*stagedFile, error) {
	canonical, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil, domain.NewError(domain.ExitFS, "resolve install directory: "+err.Error())
	}
	chain, err := openUnixDirectoryChain(canonical)
	if err != nil {
		return nil, err
	}
	if chain.directory() == nil {
		return nil, errors.Join(domain.NewError(domain.ExitFS, "held install directory is unavailable"), chain.Close())
	}
	for attempt := 0; attempt < 4; attempt++ {
		name, err := randomStageName()
		if err != nil {
			return nil, errors.Join(domain.NewError(domain.ExitFS, "generate staging name: "+err.Error()), chain.Close())
		}
		held, err := openUnixStage(chain, canonical, name)
		if errors.Is(err, unix.EEXIST) {
			continue
		}
		if err != nil {
			return nil, errors.Join(err, chain.Close())
		}
		return &stagedFile{
			file:                  held.file,
			path:                  held.file.Name(),
			verifyParentFunc:      func() error { return verifyUnixRequestedDirectory(dir, chain) },
			publishFunc:           held.publish,
			verifyDestinationFunc: held.verifyDestination,
			committedPathFunc:     held.committedDestination,
			cleanupFunc:           held.cleanup,
			syncParentFunc:        func() error { return chain.directory().Sync() },
		}, nil
	}
	return nil, errors.Join(domain.NewError(domain.ExitFS, "could not allocate a unique staging directory"), chain.Close())
}

func openUnixStage(chain *unixDirectoryChain, canonical, name string) (*unixStage, error) {
	parentFD := int(chain.directory().Fd())
	if err := unix.Mkdirat(parentFD, name, 0o700); err != nil {
		if errors.Is(err, unix.EEXIST) {
			return nil, err
		}
		return nil, domain.NewError(domain.ExitFS, "create private staging directory: "+err.Error())
	}
	stageFD, err := unix.Openat(parentFD, name, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	if err != nil {
		_ = unix.Unlinkat(parentFD, name, unix.AT_REMOVEDIR)
		return nil, domain.NewError(domain.ExitFS, "open private staging directory: "+err.Error())
	}
	stageDir := os.NewFile(uintptr(stageFD), filepath.Join(canonical, name))
	fileFD, err := unix.Openat(stageFD, "payload", unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0o600)
	if err != nil {
		_ = stageDir.Close()
		_ = unix.Unlinkat(parentFD, name, unix.AT_REMOVEDIR)
		return nil, domain.NewError(domain.ExitFS, "create staged payload: "+err.Error())
	}
	file := os.NewFile(uintptr(fileFD), filepath.Join(canonical, name, "payload"))
	if _, err := file.Stat(); err != nil {
		_ = unix.Unlinkat(stageFD, "payload", 0)
		_ = file.Close()
		_ = stageDir.Close()
		_ = unix.Unlinkat(parentFD, name, unix.AT_REMOVEDIR)
		return nil, domain.NewError(domain.ExitFS, "inspect staged payload: "+err.Error())
	}
	return &unixStage{chain: chain, dir: stageDir, file: file, name: name, parentPath: canonical}, nil
}

func (stage *unixStage) publish(name string, replace bool) error {
	// Both operations are relative to held directory handles. The private
	// staging directory excludes other UIDs, not processes sharing this UID.
	if !sameUnixInode(int(stage.file.Fd()), int(stage.dir.Fd()), "payload") {
		return domain.NewError(domain.ExitFS, "staged file identity changed; preserve "+stage.file.Name())
	}
	return publishUnixPayload(int(stage.dir.Fd()), int(stage.chain.directory().Fd()), name, replace)
}

func (stage *unixStage) verifyDestination(name string) error {
	if !sameUnixInode(int(stage.file.Fd()), int(stage.chain.directory().Fd()), name) {
		return domain.NewError(domain.ExitFS, "published destination identity changed")
	}
	return nil
}

func (stage *unixStage) committedDestination(name string) string {
	if stage.chain.verify() != nil || stage.verifyDestination(name) != nil {
		return ""
	}
	return filepath.Join(stage.parentPath, name)
}

func (stage *unixStage) cleanup(published bool) error {
	fileFD, stageFD := int(stage.file.Fd()), int(stage.dir.Fd())
	parentFD := int(stage.chain.directory().Fd())
	var result error
	// Unlink through the original directory handle, never a substituted path.
	if sameUnixInode(fileFD, stageFD, "payload") {
		if err := unix.Unlinkat(stageFD, "payload", 0); err != nil && !errors.Is(err, unix.ENOENT) {
			result = errors.Join(result, fmt.Errorf("preserve staged payload at %q: %w", stage.file.Name(), err))
		}
	} else {
		var current unix.Stat_t
		if err := unix.Fstatat(stageFD, "payload", &current, unix.AT_SYMLINK_NOFOLLOW); err == nil {
			result = errors.Join(result, fmt.Errorf("preserve substituted staging entry at %q", stage.file.Name()))
		} else if !errors.Is(err, unix.ENOENT) {
			result = errors.Join(result, err)
		}
	}
	// Directory removal is name-based; preserve a substituted sibling.
	if sameUnixInode(stageFD, parentFD, stage.name) {
		if err := unix.Unlinkat(parentFD, stage.name, unix.AT_REMOVEDIR); err != nil && !errors.Is(err, unix.ENOENT) {
			result = errors.Join(result, fmt.Errorf("preserve staging directory at %q: %w", stage.dir.Name(), err))
		}
	} else if !published {
		result = errors.Join(result, fmt.Errorf("preserve staging directory at %q: its parent name changed", stage.dir.Name()))
	}
	return errors.Join(result, stage.file.Close(), stage.dir.Close(), stage.chain.Close())
}

func sameUnixInode(fileFD, directoryFD int, name string) bool {
	var held, named unix.Stat_t
	if unix.Fstat(fileFD, &held) != nil || unix.Fstatat(directoryFD, name, &named, unix.AT_SYMLINK_NOFOLLOW) != nil {
		return false
	}
	return held.Dev == named.Dev && held.Ino == named.Ino && held.Mode&unix.S_IFMT == named.Mode&unix.S_IFMT
}
