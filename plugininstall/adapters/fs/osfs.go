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
	info, err := os.Lstat(path)
	if err == nil {
		if !info.IsDir() && !info.Mode().IsRegular() {
			return ports.PathInfo{}, domain.NewError(domain.ExitFS, "install path must be a real directory or regular file: "+path)
		}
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
// Link is atomic no-replace publication on supporting filesystems. Never fall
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
	defer func() { _ = os.Remove(tmpPath) }()

	written, err := io.Copy(f, io.LimitReader(r, size+1))
	if err != nil {
		_ = f.Close()
		return domain.NewError(domain.ExitFS, "write: "+err.Error())
	}
	if written != size {
		_ = f.Close()
		return domain.NewError(domain.ExitFS, "installed file size differs from verified payload")
	}
	if err := f.Chmod(os.FileMode(perm)); err != nil {
		_ = f.Close()
		return domain.NewError(domain.ExitFS, "chmod: "+err.Error())
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return domain.NewError(domain.ExitFS, "sync: "+err.Error())
	}
	if err := f.Close(); err != nil {
		return domain.NewError(domain.ExitFS, "close temp: "+err.Error())
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if replace {
		info, err := os.Lstat(dest)
		if err == nil && !info.Mode().IsRegular() {
			return domain.NewError(domain.ExitFS, "install destination must be a regular file")
		}
		if err != nil && !os.IsNotExist(err) {
			return domain.NewError(domain.ExitFS, "inspect install destination: "+err.Error())
		}
		// Same-volume replacement on Windows can fail on sharing violations.
		// Never unlink the previous executable to work around that failure.
		if err := os.Rename(tmpPath, dest); err != nil {
			return domain.NewError(domain.ExitFS, "replace: "+err.Error())
		}
	} else {
		if err := os.Link(tmpPath, dest); err != nil {
			return domain.NewError(domain.ExitFS, "exclusive publish: "+err.Error())
		}
	}
	_ = os.Remove(tmpPath)
	syncParentDir(dir)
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
