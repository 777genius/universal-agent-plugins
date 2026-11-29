package processlock

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/ports"
)

// AcquireReadOnly uses the writer's OS mutex without publishing metadata or
// creating a path. Writers retain their lock file after release. If it is
// absent, release validates that no first writer invalidated the observation.
func (lock Lock) AcquireReadOnly(ctx context.Context) (ports.UnlockFunc, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(lock.Path) == "" {
		return nil, fmt.Errorf("agentplugins mutation lock path is required")
	}
	absolute, err := filepath.Abs(lock.Path)
	if err != nil {
		return nil, fmt.Errorf("resolve mutation lock path: %w", err)
	}
	parent := filepath.Dir(filepath.Clean(absolute))
	parentFile, err := openLockParent(parent)
	if os.IsNotExist(err) {
		return absentLockRelease(absolute), nil
	}
	if err != nil {
		return nil, err
	}
	if err := verifyLockParent(parentFile, parent); err != nil {
		return nil, errors.Join(err, parentFile.Close())
	}
	before, err := os.Lstat(absolute)
	if os.IsNotExist(err) {
		if parentErr := verifyLockParent(parentFile, parent); parentErr != nil {
			return nil, errors.Join(parentErr, parentFile.Close())
		}
		if closeErr := parentFile.Close(); closeErr != nil {
			return nil, closeErr
		}
		return absentLockRelease(absolute), nil
	}
	if err != nil {
		return nil, errors.Join(fmt.Errorf("inspect mutation lock: %w", err), parentFile.Close())
	}
	if !before.Mode().IsRegular() {
		return nil, errors.Join(fmt.Errorf("mutation lock must be a regular non-symlink file"), parentFile.Close())
	}
	file, opened, err := acquireVerifiedLock(absolute, before, false)
	if err != nil {
		return nil, errors.Join(err, parentFile.Close())
	}
	if err := ctx.Err(); err != nil {
		return nil, errors.Join(err, releaseFile(file), file.Close(), parentFile.Close())
	}
	if err := verifyLockParent(parentFile, parent); err != nil {
		return nil, errors.Join(err, releaseFile(file), file.Close(), parentFile.Close())
	}
	return verifiedReadOnlyLockRelease(file, parentFile, absolute, parent, opened), nil
}

func absentLockRelease(path string) ports.UnlockFunc {
	var once sync.Once
	var result error
	return func() error {
		once.Do(func() {
			parent := filepath.Dir(filepath.Clean(path))
			parentFile, err := openLockParent(parent)
			if os.IsNotExist(err) {
				return
			}
			if err != nil {
				result = err
				return
			}
			defer func() { result = errors.Join(result, parentFile.Close()) }()
			if err := verifyLockParent(parentFile, parent); err != nil {
				result = err
				return
			}
			current, err := os.Lstat(path)
			if os.IsNotExist(err) {
				result = verifyLockParent(parentFile, parent)
				return
			}
			if err != nil {
				result = fmt.Errorf("recheck absent mutation lock: %w", err)
			} else if !current.Mode().IsRegular() {
				result = fmt.Errorf("mutation lock must be a regular non-symlink file")
			} else {
				result = ErrActive
			}
			result = errors.Join(result, verifyLockParent(parentFile, parent))
		})
		return result
	}
}

func verifiedReadOnlyLockRelease(file, parentFile *os.File, path, parent string, opened os.FileInfo) ports.UnlockFunc {
	var once sync.Once
	var result error
	unlock := verifiedLockRelease(file, path, opened)
	return func() error {
		once.Do(func() {
			result = errors.Join(verifyLockParent(parentFile, parent), unlock(), parentFile.Close())
		})
		return result
	}
}

func verifiedLockRelease(file *os.File, path string, opened os.FileInfo) ports.UnlockFunc {
	var once sync.Once
	var result error
	return func() error {
		once.Do(func() {
			_, err := verifyLockFile(file, path, opened)
			result = errors.Join(err, releaseFile(file), file.Close())
		})
		return result
	}
}
