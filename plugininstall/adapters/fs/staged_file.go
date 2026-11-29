package fs

import (
	"io"
	"os"

	"github.com/777genius/plugin-kit-ai/plugininstall/domain"
)

func writeStagedFile(f *os.File, r io.Reader, size int64, perm uint32) (resultErr error) {
	defer func() {
		if err := f.Close(); err != nil && resultErr == nil {
			resultErr = domain.NewError(domain.ExitFS, "close temp: "+err.Error())
		}
	}()
	written, err := io.Copy(f, io.LimitReader(r, size+1))
	if err != nil {
		return domain.NewError(domain.ExitFS, "write: "+err.Error())
	}
	if written != size {
		return domain.NewError(domain.ExitFS, "installed file size differs from verified payload")
	}
	if err := f.Chmod(os.FileMode(perm)); err != nil {
		return domain.NewError(domain.ExitFS, "chmod: "+err.Error())
	}
	if err := f.Sync(); err != nil {
		return domain.NewError(domain.ExitFS, "sync: "+err.Error())
	}
	return nil
}

// The temporary name can disappear or be rebound while the original handle
// remains open. Refuse a known substitution, including a symlink, rather than
// publish an unverified file or delete the replacement during cleanup.
func verifyOwnedStage(path string, identity os.FileInfo) error {
	current, err := os.Lstat(path)
	if err != nil {
		return domain.NewError(domain.ExitFS, "inspect staged file: "+err.Error())
	}
	if !current.Mode().IsRegular() || !os.SameFile(identity, current) {
		return domain.NewError(domain.ExitFS, "staged file identity changed; preserve "+path)
	}
	return nil
}

func removeOwnedStage(path string, identity os.FileInfo) {
	if verifyOwnedStage(path, identity) == nil {
		_ = os.Remove(path)
	}
}

func publishStagedFile(source, dest string, identity os.FileInfo, replace bool) error {
	if replace {
		info, err := os.Lstat(dest)
		if err == nil && !info.Mode().IsRegular() {
			return domain.NewError(domain.ExitFS, "install destination must be a regular file")
		}
		if err != nil && !os.IsNotExist(err) {
			return domain.NewError(domain.ExitFS, "inspect install destination: "+err.Error())
		}
	}
	if err := verifyOwnedStage(source, identity); err != nil {
		return err
	}
	if replace {
		// Same-volume replacement on Windows can fail on sharing violations.
		// Never unlink the previous executable to work around that failure.
		if err := os.Rename(source, dest); err != nil {
			return domain.NewError(domain.ExitFS, "replace: "+err.Error())
		}
	} else if err := publishExclusive(source, dest); err != nil {
		return domain.NewError(domain.ExitFS, "exclusive publish: "+err.Error())
	}
	return nil
}
