package fs

import (
	"crypto/rand"
	"encoding/hex"
	"io"
	"os"

	"github.com/777genius/plugin-kit-ai/plugininstall/domain"
)

type stagedFile struct {
	file                  *os.File
	path                  string
	verifyParentFunc      func() error
	publishFunc           func(string, bool) error
	verifyDestinationFunc func(string) error
	committedPathFunc     func(string) string
	cleanupFunc           func(bool) error
	syncParentFunc        func() error
	committed             bool
}

func randomStageName() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	return ".plugin-kit-ai-install-" + hex.EncodeToString(value[:]), nil
}

func (stage *stagedFile) publish(name string, replace bool) error {
	if err := stage.verifyParent(); err != nil {
		return err
	}
	if err := stage.publishFunc(name, replace); err != nil {
		return err
	}
	// The syscall is the commit point, not the subsequent verification.
	stage.committed = true
	if stage.verifyDestinationFunc != nil {
		return stage.verifyDestinationFunc(name)
	}
	return nil
}

func (stage *stagedFile) committedDestination(name string) string {
	if stage.committedPathFunc == nil {
		return ""
	}
	return stage.committedPathFunc(name)
}

func (stage *stagedFile) verifyParent() error {
	return stage.verifyParentFunc()
}

func (stage *stagedFile) close(published bool) error {
	return stage.cleanupFunc(published)
}

func (stage *stagedFile) syncParent() error {
	if stage.syncParentFunc == nil {
		return nil
	}
	return stage.syncParentFunc()
}

// The caller retains the handle through publication. Closing it before the
// platform publication primitive would reopen a pathname race.
func writeStagedFile(f *os.File, r io.Reader, size int64, perm uint32) error {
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

// Kept as a narrow regression helper for callers which only have a pathname.
// Production publication does not rely on this check followed by a pathname
// operation; it uses the platform-specific held-object implementation.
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
