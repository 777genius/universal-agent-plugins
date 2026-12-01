package app

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/dirswap"
)

// A staging directory is disposable only while it is the object we created.
// Keep the parent rooted across extraction, publication and cleanup.
type bundleInstallWorkspace struct {
	root             *os.Root
	creation         *os.File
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
	stage.creation, err = createBundleStageDirectory(stage.root, stage.name, stage.path)
	if err != nil {
		return err
	}
	stage.identity, err = stage.creation.Stat()
	if err != nil {
		// No captured ownership: never delete a potentially substituted tree.
		return fmt.Errorf("bundle staging identity unavailable at %q: %w", stage.path, err)
	}
	if !stage.identity.IsDir() || stage.identity.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("bundle staging creation did not yield a real directory")
	}
	if err := stage.verify(); err != nil {
		return errors.Join(err, stage.reportRetainedStage())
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

// A rooted lookup prevents escape from the parent, but cannot make a
// subsequent RemoveAll conditional on the identity of the child. Do not
// recursively delete a name that another process could have rebound.
// Retain an unpublished workspace and tell the caller where to inspect it.
func (stage *bundleInstallWorkspace) reportRetainedStage() error {
	_, err := stage.root.Lstat(stage.name)
	if os.IsNotExist(err) {
		return nil // publication or rollback already moved this directory
	}
	if err != nil {
		return fmt.Errorf("preserve workspace at %q: %w", stage.path, err)
	}
	return fmt.Errorf("preserve workspace at %q: exclusive cleanup custody unavailable; inspect before removing", stage.path)
}

func (stage *bundleInstallWorkspace) close(cleanup bool) error {
	var err error
	if cleanup {
		err = stage.reportRetainedStage()
	}
	return errors.Join(err, stage.releaseCreationHandle(), stage.root.Close())
}

// Keep the creation handle through extraction and sealing. Windows rooted
// child opens share delete, so they cannot replace the original guard.
// Release only after the dirswap proof has captured the original identity.
func (stage *bundleInstallWorkspace) releaseCreationHandle() error {
	if stage.creation == nil {
		return nil
	}
	file := stage.creation
	stage.creation = nil
	return file.Close()
}

// Open the child relative to the held parent and verify the original identity.
// All extraction writes then stay within that held child, even if renamed.
func (stage *bundleInstallWorkspace) openExtractionRoot() (*os.Root, error) {
	if err := stage.verify(); err != nil {
		return nil, err
	}
	root, err := stage.root.OpenRoot(stage.name)
	if err != nil {
		return nil, err
	}
	current, err := bundleRootIdentity(root, ".")
	if err != nil {
		return nil, errors.Join(err, root.Close())
	}
	if !os.SameFile(stage.identity, current) {
		return nil, errors.Join(fmt.Errorf("bundle staging identity changed before extraction"), root.Close())
	}
	return root, nil
}

func (stage *bundleInstallWorkspace) extractArchive(archivePath string) (resultErr error) {
	root, err := stage.openExtractionRoot()
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, root.Close()) }()
	return extractBundleArchiveToDir(archivePath, root)
}

// Seal the extracted tree against the original held parent and verified child.
// The swap must consume this proof rather than capture whatever occupies the
// staging name later, after creating its operation journal.
func (stage *bundleInstallWorkspace) sealPublication() (dirswap.PreparedPublication, error) {
	parent, err := stage.root.Open(".")
	if err != nil {
		return dirswap.PreparedPublication{}, err
	}
	defer func() { _ = parent.Close() }()
	root, err := stage.openExtractionRoot()
	if err != nil {
		return dirswap.PreparedPublication{}, err
	}
	child, err := root.Open(".")
	if err != nil {
		_ = root.Close()
		return dirswap.PreparedPublication{}, err
	}
	stagedInfo, statErr := child.Stat()
	closeErr := errors.Join(child.Close(), root.Close())
	if err := errors.Join(statErr, closeErr); err != nil {
		return dirswap.PreparedPublication{}, err
	}
	proof, err := dirswap.CapturePreparedDirectory(stage.path, parent, stagedInfo)
	if err != nil {
		return dirswap.PreparedPublication{}, err
	}
	if err := stage.releaseCreationHandle(); err != nil {
		return dirswap.PreparedPublication{}, errors.Join(err, proof.Close())
	}
	return proof, nil
}
