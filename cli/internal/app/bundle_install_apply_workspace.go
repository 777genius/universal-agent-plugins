package app

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// A staging directory is disposable only while it is the object we created.
// Keep the parent rooted across extraction, publication and cleanup.
type bundleInstallWorkspace struct {
	root             *os.Root
	path, dest, name string
	parent, identity os.FileInfo
}

func prepareBundleInstallWorkspace(dest string) (*bundleInstallWorkspace, error) {
	parent := filepath.Dir(dest)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return nil, err
	}
	parent, err := filepath.EvalSymlinks(parent)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(parent)
	if err != nil {
		return nil, err
	}
	stage := &bundleInstallWorkspace{
		root: root, dest: filepath.Join(parent, filepath.Base(dest)),
		name: ".plugin-kit-ai-bundle-" + rand.Text(),
	}
	stage.path = filepath.Join(parent, stage.name)
	if err := stage.prepare(); err != nil {
		return nil, errors.Join(err, stage.close(false))
	}
	return stage, nil
}

func (stage *bundleInstallWorkspace) prepare() error {
	var err error
	stage.parent, err = bundleRootIdentity(stage.root, ".")
	if err != nil {
		return err
	}
	if err := stage.root.Mkdir(stage.name, 0o700); err != nil {
		return err
	}
	stage.identity, err = bundleRootIdentity(stage.root, stage.name)
	if err != nil {
		// No captured ownership: never delete a potentially substituted tree.
		return fmt.Errorf("bundle staging identity unavailable at %q: %w", stage.path, err)
	}
	if err := stage.verify(); err != nil {
		return errors.Join(err, stage.removeOwned())
	}
	return nil
}

func bundleRootIdentity(root *os.Root, name string) (os.FileInfo, error) {
	before, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !before.IsDir() || before.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("bundle workspace must be a real directory")
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	info, statErr := file.Stat()
	if err := errors.Join(statErr, file.Close()); err != nil {
		return nil, err
	}
	if !info.IsDir() || !os.SameFile(before, info) {
		return nil, fmt.Errorf("bundle workspace identity changed")
	}
	return info, nil
}

// Recheck the original parent and staging object before any path-based handoff.
func (stage *bundleInstallWorkspace) verify() error {
	parent, err := inspectBundleDestination(filepath.Dir(stage.path), true)
	if err != nil {
		return err
	}
	if parent == nil || !os.SameFile(stage.parent, parent) {
		return fmt.Errorf("bundle staging parent changed; preserve workspace at %q", stage.path)
	}
	current, err := inspectBundleDestination(stage.path, true)
	if err != nil {
		return err
	}
	if current == nil || !os.SameFile(stage.identity, current) {
		return fmt.Errorf("bundle staging directory changed; preserve workspace at %q", stage.path)
	}
	return nil
}

func (stage *bundleInstallWorkspace) removeOwned() error {
	current, err := bundleRootIdentity(stage.root, stage.name)
	if os.IsNotExist(err) {
		return nil // publication or rollback already moved this directory
	}
	if err != nil {
		return fmt.Errorf("preserve bundle staging at %q: %w", stage.path, err)
	}
	if !os.SameFile(stage.identity, current) {
		return fmt.Errorf("bundle staging directory changed; preserve workspace at %q", stage.path)
	}
	return stage.root.RemoveAll(stage.name)
}

func (stage *bundleInstallWorkspace) close(remove bool) error {
	var err error
	if remove {
		err = stage.removeOwned()
	}
	return errors.Join(err, stage.root.Close())
}
