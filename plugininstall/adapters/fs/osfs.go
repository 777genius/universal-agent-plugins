package fs

import (
	"context"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"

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

// PublishFileAtomic keeps the staging object bound to an open directory/file
// handle until publication and cleanup finish. The platform implementation
// uses directory-relative publication on Unix and handle-based rename on Windows.
func (OS) PublishFileAtomic(ctx context.Context, dir, name string, r io.Reader, size int64, perm uint32, replace bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if size < 0 || size == math.MaxInt64 {
		return domain.NewError(domain.ExitFS, "invalid installed file size")
	}
	if name == "" || name == "." || name == ".." || filepath.Base(name) != name {
		return domain.NewError(domain.ExitFS, "installed file name must be a single path component")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return domain.NewError(domain.ExitFS, "mkdir: "+err.Error())
	}
	stage, err := createStagedFile(dir)
	if err != nil {
		return err
	}
	return publishStagedFile(ctx, stage, dir, name, r, size, perm, replace)
}

func publishStagedFile(ctx context.Context, stage *stagedFile, dir, name string, r io.Reader, size int64, perm uint32, replace bool) (resultErr error) {
	defer func() {
		destination := ""
		if stage.committed {
			destination = stage.committedDestination(name)
			if destination == "" && resultErr == nil {
				resultErr = domain.NewError(domain.ExitFS, "published destination could not be verified")
			}
		}
		cleanupErr := stage.close(stage.committed)
		if stage.committed && (resultErr != nil || cleanupErr != nil) {
			resultErr = &domain.CommittedPublicationError{
				Destination:   destination,
				RequestedPath: filepath.Join(dir, name),
				Cause:         errors.Join(resultErr, cleanupErr),
			}
			return
		}
		if cleanupErr != nil {
			resultErr = errors.Join(resultErr, cleanupErr)
		}
	}()
	if err := writeStagedFile(stage.file, r, size, perm); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	publishErr := stage.publish(name, replace)
	if stage.committed {
		if syncErr := stage.syncParent(); syncErr != nil {
			publishErr = errors.Join(publishErr, domain.NewError(domain.ExitFS,
				"sync install directory after publication: "+syncErr.Error()))
		}
	}
	if publishErr != nil {
		return publishErr
	}
	// A moved ancestor can change the requested path even after the last
	// pre-publication check. Do not report it as an installed location.
	if err := stage.verifyParent(); err != nil {
		return err
	}
	return nil
}
