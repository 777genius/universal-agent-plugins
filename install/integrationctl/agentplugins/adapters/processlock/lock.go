package processlock

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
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

type metadata struct {
	PID        int    `json:"pid"`
	AcquiredAt string `json:"acquired_at"`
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
	defer parentFile.Close()
	before, err := os.Lstat(absolute)
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("inspect mutation lock path: %w", err)
	}
	if before != nil && !before.Mode().IsRegular() {
		return nil, fmt.Errorf("mutation lock must be a regular non-symlink file")
	}
	file, err := openLockFile(absolute, true)
	if err != nil {
		return nil, fmt.Errorf("open mutation lock: %w", err)
	}
	closeOnError := func(cause error) (ports.UnlockFunc, error) {
		_ = file.Close()
		return nil, cause
	}
	opened, err := verifyLockFile(file, absolute, before)
	if err != nil {
		return closeOnError(err)
	}
	if err := acquireFile(file); err != nil {
		return closeOnError(fmt.Errorf("%w: %v", ErrActive, err))
	}
	failLocked := func(cause error) (ports.UnlockFunc, error) {
		return nil, errors.Join(cause, releaseFile(file), file.Close())
	}
	if err := ctx.Err(); err != nil {
		return failLocked(err)
	}
	if _, err := verifyLockFile(file, absolute, opened); err != nil {
		return failLocked(err)
	}
	if err := verifyLockParent(parentFile, parent); err != nil {
		return failLocked(err)
	}
	// On Windows chmod does not restrict directory ACLs. Do not reopen a
	// pathname to change its attributes; the POSIX parent is pinned by handle.
	if runtime.GOOS != "windows" {
		if err := parentFile.Chmod(0o700); err != nil {
			return failLocked(fmt.Errorf("protect mutation lock directory: %w", err))
		}
	}
	if err := file.Chmod(0o600); err != nil {
		return failLocked(fmt.Errorf("protect mutation lock: %w", err))
	}
	now := time.Now().UTC()
	if lock.Now != nil {
		now = lock.Now().UTC()
	}
	body, err := json.Marshal(metadata{PID: os.Getpid(), AcquiredAt: now.Format(time.RFC3339Nano)})
	if err != nil {
		_ = releaseFile(file)
		return closeOnError(err)
	}
	body = append(body, '\n')
	if _, err := verifyLockFile(file, absolute, opened); err != nil {
		return failLocked(err)
	}
	if err := file.Truncate(0); err != nil {
		_ = releaseFile(file)
		return closeOnError(fmt.Errorf("truncate mutation lock metadata: %w", err))
	}
	if _, err := file.Seek(0, 0); err != nil {
		_ = releaseFile(file)
		return closeOnError(fmt.Errorf("seek mutation lock metadata: %w", err))
	}
	if _, err := file.Write(body); err != nil {
		_ = releaseFile(file)
		return closeOnError(fmt.Errorf("write mutation lock metadata: %w", err))
	}
	if err := file.Sync(); err != nil {
		_ = releaseFile(file)
		return closeOnError(fmt.Errorf("sync mutation lock metadata: %w", err))
	}
	var once sync.Once
	var releaseErr error
	return func() error {
		once.Do(func() {
			_, identityErr := verifyLockFile(file, absolute, opened)
			releaseErr = errors.Join(identityErr, releaseFile(file), file.Close())
		})
		return releaseErr
	}, nil
}
