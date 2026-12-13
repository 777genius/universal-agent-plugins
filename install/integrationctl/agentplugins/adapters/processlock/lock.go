package processlock

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/ports"
)

// ErrActive lets callers report deterministic conflict diagnostics without
// parsing platform-specific advisory-lock errors.
var ErrActive = errors.New(
	"another agentplugins mutation is active; wait for it to finish, then retry the same command; no target was changed")

type Lock struct {
	Path string
	Now  func() time.Time
}

func (lock Lock) Acquire(ctx context.Context) (ports.UnlockFunc, error) {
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
	if err := os.MkdirAll(parent, 0o700); err != nil {
		return nil, fmt.Errorf("create mutation lock directory: %w", err)
	}
	parentFile, err := openLockParent(parent)
	if err != nil {
		return nil, err
	}
	defer func() { _ = parentFile.Close() }()
	before, err := os.Lstat(absolute)
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("inspect mutation lock path: %w", err)
	}
	if before != nil && !before.Mode().IsRegular() {
		return nil, fmt.Errorf("mutation lock must be a regular non-symlink file")
	}
	file, opened, err := acquireVerifiedLock(absolute, before, true)
	if err != nil {
		return nil, err
	}
	// Once the nonblocking kernel lock is acquired, finish publishing its
	// metadata before returning control to the caller. In particular, do not
	// invoke a caller's cancellation checkpoint in this partial state.
	if err := protectWriterLock(file, parentFile, absolute, opened); err != nil {
		return nil, errors.Join(err, releaseFile(file), file.Close())
	}
	if err := lock.writeMetadata(file, absolute, opened); err != nil {
		return nil, errors.Join(err, releaseFile(file), file.Close())
	}
	return verifiedLockRelease(file, absolute, opened), nil
}

func protectWriterLock(file, parentFile *os.File, path string, opened os.FileInfo) error {
	if err := verifyLockParent(parentFile, filepath.Dir(path)); err != nil {
		return err
	}
	if _, err := verifyLockFile(file, path, opened); err != nil {
		return err
	}
	// Windows chmod cannot restrict directory ACLs. On POSIX, change the
	// directory held by the verified handle, never a reopened pathname.
	if runtime.GOOS != "windows" {
		if err := parentFile.Chmod(0o700); err != nil {
			return fmt.Errorf("protect mutation lock directory: %w", err)
		}
	}
	if err := file.Chmod(0o600); err != nil {
		return fmt.Errorf("protect mutation lock: %w", err)
	}
	return nil
}
