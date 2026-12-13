package filesystem

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/atomicfile"
)

func (owner *artifactStateOwner) pruneArtifactDirectory(path string, receipt artifactOwnedDirectory) (resultErr error) {
	if err := owner.verifyAuthority(); err != nil {
		return err
	}
	parts := strings.Split(path, "/")
	parent := owner.project.directory
	held := make([]heldArtifactDirectory, 0, len(parts)-1)
	defer func() {
		for i := len(held) - 1; i >= 0; i-- {
			resultErr = errors.Join(resultErr, held[i].root.Close())
		}
	}()
	for _, name := range parts[:len(parts)-1] {
		child, err := captureNamedArtifactDirectory(parent, name)
		if err != nil {
			return err
		}
		held = append(held, child)
		parent = child
	}
	if parent.id != receipt.ParentID {
		return fmt.Errorf("artifact prune parent authority changed")
	}
	chain := &artifactObservation{project: owner.project, parents: held}
	if err := chain.revalidatePath(); err != nil {
		return err
	}
	for _, directory := range held {
		info, err := directory.root.Stat(".")
		if err != nil {
			return err
		}
		if err := validateArtifactMutationDirectory(info); err != nil {
			return err
		}
	}
	return owner.pruneArtifactDirectoryLeaf(parent, parts[len(parts)-1], path, receipt)
}

func (owner *artifactStateOwner) pruneArtifactDirectoryLeaf(parent heldArtifactDirectory, name, path string, receipt artifactOwnedDirectory) error {
	if err := parent.revalidateHeld(); err != nil {
		return err
	}
	info, err := parent.root.Stat(".")
	if err != nil {
		return err
	}
	if err := validateArtifactMutationDirectory(info); err != nil {
		return err
	}
	child, err := reopenOwnedArtifactDirectory(parent, name, receipt)
	if os.IsNotExist(err) && receipt.Retiring {
		return owner.recordArtifactDirectory(path, nil)
	}
	if err != nil {
		return err
	}
	empty, err := artifactDirectoryEmpty(child)
	if err := errors.Join(err, child.root.Close()); err != nil {
		return err
	}
	if !empty {
		if receipt.Retiring {
			return fmt.Errorf("retiring artifact directory gained content; preserve it")
		}
		return nil // Foreign side files are not owned; never recurse/delete them.
	}
	if !receipt.Retiring {
		receipt.Retiring = true
		if err := owner.recordArtifactDirectory(path, &receipt); err != nil {
			return err
		}
	}
	if err := owner.verifyAuthority(); err != nil {
		return err
	}
	current, err := parent.root.Lstat(name)
	if err != nil || !sameArtifactDirectory(child.info, current) {
		return errors.Join(err, fmt.Errorf("artifact prune target changed"))
	}
	if err := parent.root.Remove(name); err != nil {
		return err
	}
	if err := atomicfile.SyncRoot(parent.root); err != nil {
		return err
	}
	return owner.recordArtifactDirectory(path, nil)
}

func artifactDirectoryEmpty(child heldArtifactDirectory) (_ bool, resultErr error) {
	if err := child.revalidateHeld(); err != nil {
		return false, err
	}
	info, err := child.root.Stat(".")
	if err != nil {
		return false, err
	}
	if err := validateArtifactMutationDirectory(info); err != nil {
		return false, err
	}
	file, err := child.root.Open(".")
	if err != nil {
		return false, err
	}
	defer func() { resultErr = errors.Join(resultErr, file.Close()) }()
	names, err := file.Readdirnames(1)
	if err != nil && !errors.Is(err, io.EOF) {
		return false, err
	}
	return len(names) == 0, child.revalidateHeld()
}
