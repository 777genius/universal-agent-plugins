package filesystem

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/directoryidentity"
)

// This is live read-only custody, not a durable ownership receipt. Keep the
// original handles until the planned operation has been settled.
type heldArtifactDirectory struct {
	root *os.Root
	info os.FileInfo
	name string
	id   string
}

type heldArtifactProject struct {
	selected  string
	canonical string
	directory heldArtifactDirectory
}

func openArtifactProject(path string) (_ *heldArtifactProject, resultErr error) {
	selected, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	before, err := os.Lstat(selected)
	if err != nil || !ordinaryArtifactDirectory(before) {
		return nil, errors.Join(err, fmt.Errorf("artifact project must be an ordinary directory"))
	}
	canonical, err := filepath.EvalSymlinks(selected)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(canonical)
	if err != nil {
		return nil, err
	}
	directory, err := captureArtifactDirectory(root, ".", before)
	if err != nil {
		return nil, err
	}
	project := &heldArtifactProject{selected: selected, canonical: canonical, directory: directory}
	if err := project.revalidate(); err != nil {
		return nil, errors.Join(err, project.close())
	}
	return project, nil
}

// captureArtifactDirectory consumes root, including on failure. The ID comes
// from the held directory, never a later pathname observation.
func captureArtifactDirectory(root *os.Root, name string, expected os.FileInfo) (_ heldArtifactDirectory, resultErr error) {
	defer func() {
		if resultErr != nil {
			resultErr = errors.Join(resultErr, root.Close())
		}
	}()
	file, err := root.Open(".")
	if err != nil {
		return heldArtifactDirectory{}, err
	}
	defer func() { resultErr = errors.Join(resultErr, file.Close()) }()
	info, err := file.Stat()
	if err != nil || !sameArtifactDirectory(expected, info) {
		return heldArtifactDirectory{}, errors.Join(err, fmt.Errorf("artifact directory changed while opening"))
	}
	id, err := directoryidentity.LegacyHandleIdentity(file)
	if err != nil {
		return heldArtifactDirectory{}, err
	}
	return heldArtifactDirectory{root: root, info: info, name: name, id: id}, nil
}

func (project *heldArtifactProject) revalidate() error {
	canonical, err := filepath.EvalSymlinks(project.selected)
	if err != nil || canonical != project.canonical {
		return errors.Join(err, fmt.Errorf("artifact project pathname changed"))
	}
	for _, path := range []string{project.selected, project.canonical} {
		named, err := os.Lstat(path)
		if err != nil || !sameArtifactDirectory(project.directory.info, named) {
			return errors.Join(err, fmt.Errorf("artifact project identity changed"))
		}
	}
	return project.directory.revalidateHeld()
}

func (project *heldArtifactProject) close() error { return project.directory.root.Close() }

func (directory heldArtifactDirectory) child(name string, expected os.FileInfo) (heldArtifactDirectory, error) {
	if !ordinaryArtifactDirectory(expected) {
		return heldArtifactDirectory{}, fmt.Errorf("artifact parent %q is not an ordinary directory", name)
	}
	root, err := directory.root.OpenRoot(name)
	if err != nil {
		return heldArtifactDirectory{}, err
	}
	return captureArtifactDirectory(root, name, expected)
}

func (directory heldArtifactDirectory) revalidateHeld() error {
	current, err := directory.root.Stat(".")
	if err != nil || !sameArtifactDirectory(directory.info, current) {
		return errors.Join(err, fmt.Errorf("held artifact directory changed"))
	}
	return nil
}

func ordinaryArtifactDirectory(info os.FileInfo) bool {
	return info != nil && info.IsDir() && info.Mode()&os.ModeSymlink == 0
}

func sameArtifactDirectory(before, after os.FileInfo) bool {
	return ordinaryArtifactDirectory(before) && ordinaryArtifactDirectory(after) &&
		os.SameFile(before, after) && before.Mode() == after.Mode()
}
