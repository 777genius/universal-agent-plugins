package filesystem

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/777genius/plugin-kit-ai/cli/internal/skills/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/atomicfile"
)

// ArtifactRender is called under the same project writer lease as recovery
// and publication. Only independently recorded paths may be stale candidates.
type ArtifactRender func(map[string]domain.ArtifactFacts) ([]domain.Artifact, []string, error)

func (Repository) ApplyArtifacts(ctx context.Context, root string, render ArtifactRender) (resultErr error) {
	if render == nil {
		return fmt.Errorf("artifact renderer is required")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	state, err := provisionArtifactState(root)
	if err != nil {
		return err
	}
	owner, err := openArtifactStateOwner(ctx, root, state)
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, owner.close()) }()
	if err := owner.recoverArtifacts(); err != nil {
		return err
	}
	inventory, err := owner.inventory(owner.record.Inventory)
	if err != nil {
		return err
	}
	artifacts, stale, err := render(inventory)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return owner.applyArtifactBatch(artifacts, stale, nil)
}

// Keep the independent state anchor outside the project. The path hash chooses
// the namespace; the stored project and state IDs establish its actual authority.
func provisionArtifactState(root string) (_ string, resultErr error) {
	project, err := openArtifactProject(root)
	if err != nil {
		return "", err
	}
	defer func() { resultErr = errors.Join(resultErr, project.close()) }()
	// Refuse an unqualified host before creating any state directory. There
	// is deliberately no fallback to the old unowned writer.
	if err := validateArtifactMutationProject(project); err != nil {
		return "", err
	}
	homePath, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	home, err := openArtifactProject(homePath)
	if err != nil {
		return "", err
	}
	defer func() { resultErr = errors.Join(resultErr, home.close()) }()
	if err := validateArtifactMutationProject(home); err != nil {
		return "", err
	}
	const baseName = ".uap-skills-state-v1"
	namespace := fmt.Sprintf("%x", sha256.Sum256([]byte(project.canonical)))
	path := filepath.Join(home.canonical, baseName, namespace)
	if artifactPathContains(project.canonical, path) || artifactPathContains(path, project.canonical) {
		return "", fmt.Errorf("artifact state must be outside the project")
	}
	base, err := ensurePrivateArtifactStateChild(home.directory, baseName)
	if err != nil {
		return "", err
	}
	defer func() { resultErr = errors.Join(resultErr, base.root.Close()) }()
	state, err := ensurePrivateArtifactStateChild(base, namespace)
	if err != nil {
		return "", err
	}
	if err := errors.Join(state.root.Close(), home.revalidate(), project.revalidate()); err != nil {
		return "", err
	}
	return path, nil
}

func ensurePrivateArtifactStateChild(parent heldArtifactDirectory, name string) (heldArtifactDirectory, error) {
	if err := parent.revalidateHeld(); err != nil {
		return heldArtifactDirectory{}, err
	}
	err := parent.root.Mkdir(name, 0700)
	if err != nil && !os.IsExist(err) {
		return heldArtifactDirectory{}, err
	}
	child, err := captureNamedArtifactDirectory(parent, name)
	if err != nil {
		return heldArtifactDirectory{}, err
	}
	if err := errors.Join(validateArtifactCleanupDirectory(child.info), atomicfile.SyncRoot(parent.root)); err != nil {
		return heldArtifactDirectory{}, errors.Join(err, child.root.Close())
	}
	return child, nil
}
