package filesystem

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"

	"github.com/777genius/plugin-kit-ai/cli/internal/skills/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/atomicfile"
)

type artifactOwnedDirectory struct {
	ID       string `json:"id"`
	ParentID string `json:"parent_id"`
	Retiring bool   `json:"retiring,omitempty"`
}

func validArtifactOwnedDirectory(path string) bool {
	switch path {
	case "commands", "generated", "generated/skills", "generated/skills/claude", "generated/skills/codex":
		return true
	}
	if !strings.HasPrefix(path, "generated/skills/") {
		return false
	}
	canonical, err := domain.CanonicalArtifactPath(path + "/SKILL.md")
	return err == nil && canonical == path+"/SKILL.md"
}

func validateArtifactOwnedDirectories(records map[string]artifactOwnedDirectory) error {
	if len(records) > 2048 {
		return fmt.Errorf("artifact directory inventory limit exceeded")
	}
	paths, objects := map[string]bool{}, map[string]bool{}
	for path, receipt := range records {
		if len(path) > 4096 || !validArtifactOwnedDirectory(path) ||
			receipt.ID == "" || len(receipt.ID) > 256 || receipt.ParentID == "" || len(receipt.ParentID) > 256 ||
			receipt.ID == receipt.ParentID || paths[strings.ToLower(path)] || objects[receipt.ID] {
			return fmt.Errorf("invalid or aliased artifact directory receipt")
		}
		paths[strings.ToLower(path)], objects[receipt.ID] = true, true
	}
	return nil
}

func (owner *artifactStateOwner) recordArtifactDirectory(path string, receipt *artifactOwnedDirectory) error {
	next := owner.record
	next.Directories = make(map[string]artifactOwnedDirectory, len(owner.record.Directories)+1)
	for key, value := range owner.record.Directories {
		next.Directories[key] = value
	}
	if receipt == nil {
		delete(next.Directories, path)
	} else {
		next.Directories[path] = *receipt
	}
	return owner.saveState(next)
}

// Only create the missing parents of admitted create actions. Keep the first
// observation alive and refuse any newcomer that was not created here.
func (owner *artifactStateOwner) prepareArtifactDirectories(batch *observedArtifactBatch, artifacts []domain.Artifact, stale []string, original map[string]domain.ArtifactFacts) (*observedArtifactBatch, error) {
	if err := batch.revalidate(); err != nil {
		return nil, err
	}
	byPath := make(map[string]*artifactObservation, len(batch.observations))
	for _, observation := range batch.observations {
		byPath[observation.path] = observation
	}
	created := map[string]artifactOwnedDirectory{}
	for _, step := range batch.steps {
		observation := byPath[step.Path]
		if step.Mutation == domain.ArtifactCreate && len(observation.parents) < strings.Count(step.Path, "/") {
			if err := owner.createMissingArtifactParents(observation, created); err != nil {
				return nil, err
			}
		}
	}
	if len(created) == 0 {
		return batch, nil
	}
	prepared, err := prepareObservedArtifactBatch(owner.project.canonical, artifacts, stale, original)
	if err != nil {
		return nil, err
	}
	if err := verifyPreparedArtifactParents(batch, prepared, created); err != nil {
		return nil, errors.Join(err, prepared.close())
	}
	return prepared, nil
}

func (owner *artifactStateOwner) createMissingArtifactParents(observation *artifactObservation, created map[string]artifactOwnedDirectory) (resultErr error) {
	if err := observation.revalidatePath(); err != nil {
		return err
	}
	parts := strings.Split(observation.path, "/")
	parents := parts[:len(parts)-1]
	parent := observation.parent()
	held := make([]heldArtifactDirectory, 0, len(parents)-len(observation.parents))
	defer func() {
		for i := len(held) - 1; i >= 0; i-- {
			resultErr = errors.Join(resultErr, held[i].root.Close())
		}
	}()
	for i := len(observation.parents); i < len(parents); i++ {
		path := strings.Join(parents[:i+1], "/")
		child, err := owner.prepareMissingArtifactDirectory(parent, parents[i], path, created)
		if err != nil {
			return err
		}
		held = append(held, child)
		parent = child
	}
	return owner.verifyAuthority()
}

func (owner *artifactStateOwner) prepareMissingArtifactDirectory(parent heldArtifactDirectory, name, path string, created map[string]artifactOwnedDirectory) (heldArtifactDirectory, error) {
	if err := owner.verifyAuthority(); err != nil {
		return heldArtifactDirectory{}, err
	}
	if err := parent.revalidateHeld(); err != nil {
		return heldArtifactDirectory{}, err
	}
	info, err := parent.root.Stat(".")
	if err != nil {
		return heldArtifactDirectory{}, err
	}
	if err := validateArtifactMutationDirectory(info); err != nil {
		return heldArtifactDirectory{}, err
	}
	if receipt, ok := created[path]; ok {
		return reopenOwnedArtifactDirectory(parent, name, receipt)
	}
	if _, recorded := owner.record.Directories[path]; recorded {
		return heldArtifactDirectory{}, fmt.Errorf("recorded artifact parent %q is missing", path)
	}
	if !validArtifactOwnedDirectory(path) {
		return heldArtifactDirectory{}, fmt.Errorf("unrecognized artifact parent %q", path)
	}
	// Exclusive creation; never open an unexpected pre-existing directory
	// and assign it a fresh ownership receipt.
	if err := parent.root.Mkdir(name, 0755); err != nil {
		return heldArtifactDirectory{}, err
	}
	child, err := captureNamedArtifactDirectory(parent, name)
	if err != nil {
		return heldArtifactDirectory{}, err
	}
	receipt := artifactOwnedDirectory{ID: child.id, ParentID: parent.id}
	if err := errors.Join(validateArtifactMutationDirectory(child.info), atomicfile.SyncRoot(parent.root)); err != nil {
		return heldArtifactDirectory{}, errors.Join(err, child.root.Close())
	}
	if err := owner.recordArtifactDirectory(path, &receipt); err != nil {
		return heldArtifactDirectory{}, errors.Join(err, child.root.Close())
	}
	created[path] = receipt
	return child, nil
}

func captureNamedArtifactDirectory(parent heldArtifactDirectory, name string) (heldArtifactDirectory, error) {
	info, err := parent.root.Lstat(name)
	if err != nil {
		return heldArtifactDirectory{}, err
	}
	return parent.child(name, info)
}

func reopenOwnedArtifactDirectory(parent heldArtifactDirectory, name string, receipt artifactOwnedDirectory) (heldArtifactDirectory, error) {
	child, err := captureNamedArtifactDirectory(parent, name)
	if err != nil {
		return heldArtifactDirectory{}, err
	}
	if parent.id != receipt.ParentID || child.id != receipt.ID {
		return heldArtifactDirectory{}, errors.Join(fmt.Errorf("artifact directory authority changed"), child.root.Close())
	}
	return child, nil
}

func verifyPreparedArtifactParents(before, after *observedArtifactBatch, created map[string]artifactOwnedDirectory) error {
	if before.project.directory.id != after.project.directory.id || !reflect.DeepEqual(before.steps, after.steps) ||
		!reflect.DeepEqual(before.desired, after.desired) ||
		len(before.observations) != len(after.observations) {
		return fmt.Errorf("artifact plan changed during directory preparation")
	}
	for i, original := range before.observations {
		current := after.observations[i]
		if err := verifyPreparedArtifactObservation(original, current, created); err != nil {
			return err
		}
	}
	return validateArtifactBatchMutationParents(after)
}

func verifyPreparedArtifactObservation(original, current *artifactObservation, created map[string]artifactOwnedDirectory) error {
	if original.path != current.path || !reflect.DeepEqual(original.facts, current.facts) || len(original.parents) > len(current.parents) {
		return fmt.Errorf("artifact observation changed during directory preparation")
	}
	parts := strings.Split(current.path, "/")
	for i, parent := range current.parents {
		if i < len(original.parents) {
			if parent.id != original.parents[i].id || parent.name != original.parents[i].name {
				return fmt.Errorf("original artifact parent changed during directory preparation")
			}
			continue
		}
		receipt, ok := created[strings.Join(parts[:i+1], "/")]
		if !ok || receipt.ID != parent.id {
			return fmt.Errorf("unrecorded artifact parent appeared during preparation")
		}
	}
	return original.revalidatePath()
}

func (owner *artifactStateOwner) pruneArtifactDirectories() error {
	inventory, err := owner.inventory(owner.record.Inventory)
	if err != nil {
		return err
	}
	paths := make([]string, 0, len(owner.record.Directories))
	for path := range owner.record.Directories {
		paths = append(paths, path)
	}
	// Children before parents, stable ordering for the same depth.
	sort.Sort(sort.Reverse(sort.StringSlice(paths)))
	for _, path := range paths {
		receipt := owner.record.Directories[path]
		if artifactDirectoryNeeded(path, inventory) {
			if receipt.Retiring {
				return fmt.Errorf("active artifact inventory references retiring directory")
			}
			continue
		}
		if err := owner.pruneArtifactDirectory(path, receipt); err != nil {
			return err
		}
	}
	return nil
}

func artifactDirectoryNeeded(path string, inventory map[string]domain.ArtifactFacts) bool {
	for artifact := range inventory {
		if strings.HasPrefix(artifact, path+"/") {
			return true
		}
	}
	return false
}
