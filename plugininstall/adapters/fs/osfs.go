package fs

import (
	"context"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"

	"github.com/777genius/plugin-kit-ai/plugininstall/domain"
	"github.com/777genius/plugin-kit-ai/plugininstall/ports"
)

// OS implements ports.FileSystem using the real OS.
type OS struct{}

var _ ports.FileSystem = (*OS)(nil)
var _ ports.InstallPublisher = (*OS)(nil)

func (OS) PathInfo(ctx context.Context, path string) (ports.PathInfo, error) {
	if err := ctx.Err(); err != nil {
		return ports.PathInfo{}, err
	}
	info, err := os.Stat(path)
	if err == nil {
		return ports.PathInfo{Exists: true, IsDir: info.IsDir()}, nil
	}
	if os.IsNotExist(err) {
		return ports.PathInfo{}, nil
	}
	return ports.PathInfo{}, domain.NewError(domain.ExitFS, "stat: "+err.Error())
}

func (OS) RemoveBestEffort(ctx context.Context, path string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	err := os.Remove(path)
	if err == nil || os.IsNotExist(err) {
		return nil
	}
	return domain.NewError(domain.ExitFS, "remove: "+err.Error())
}

func (OS) MkdirAll(ctx context.Context, path string, perm uint32) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return os.MkdirAll(path, os.FileMode(perm))
}

// WriteFileAtomic retains the legacy explicit replacement contract.
func (fs OS) WriteFileAtomic(ctx context.Context, dir, name string, r io.Reader, size int64, perm uint32) error {
	return fs.PublishFileAtomic(ctx, dir, name, r, size, perm, true)
}

// PublishFileAtomic stages a complete same-directory file before publishing it.
// The platform's no-replace publication never falls
// back to a check followed by an overwriting rename.
func (OS) PublishFileAtomic(ctx context.Context, dir, name string, r io.Reader, size int64, perm uint32, replace bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if size < 0 || size == math.MaxInt64 {
		return domain.NewError(domain.ExitFS, "invalid installed file size")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return domain.NewError(domain.ExitFS, "mkdir: "+err.Error())
	}
	dest := filepath.Join(dir, name)
	f, err := os.CreateTemp(dir, ".plugin-kit-ai-install-*")
	if err != nil {
		return domain.NewError(domain.ExitFS, "temp file: "+err.Error())
	}
	tmpPath := f.Name()
	identity, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return domain.NewError(domain.ExitFS, "inspect staged file: "+err.Error())
	}
	published := false
	defer func() {
		// A successful replacement moved the staging name. An exclusive
		// hardlink publication may still have its original staging link.
		if !published || !replace {
			removeOwnedStage(tmpPath, identity)
		}
		if published {
			syncParentDir(dir)
		}
	}()
	if err := writeStagedFile(f, r, size, perm); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := publishStagedFile(tmpPath, dest, identity, replace); err != nil {
		return err
	}
	published = true
	return nil
}

// syncParentDir flushes directory metadata after rename (best effort; skipped on Windows).
func syncParentDir(dir string) {
	if runtime.GOOS == "windows" {
		return
	}
	d, err := os.Open(dir)
	if err != nil {
		return
	}
	_ = d.Sync()
	_ = d.Close()
}
