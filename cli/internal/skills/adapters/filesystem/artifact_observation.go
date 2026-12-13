package filesystem

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/777genius/plugin-kit-ai/cli/internal/skills/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/atomicfile"
)

const maxObservedArtifactBytes int64 = 8 << 20

// An absent artifact still carries live custody of its existing ancestry and
// the first missing component. An unreadable object is never absence.
type artifactObservation struct {
	project  *heldArtifactProject
	path     string
	parents  []heldArtifactDirectory
	leaf     string
	missing  string
	file     *os.File
	original os.FileInfo
	facts    *domain.ArtifactFacts
}

func observeArtifact(project *heldArtifactProject, relative string) (_ *artifactObservation, resultErr error) {
	path, err := domain.CanonicalArtifactPath(relative)
	if err != nil {
		return nil, err
	}
	parts := strings.Split(path, "/")
	observation := &artifactObservation{project: project, path: path, leaf: parts[len(parts)-1], parents: make([]heldArtifactDirectory, 0, len(parts)-1)}
	defer func() {
		if resultErr != nil {
			resultErr = errors.Join(resultErr, observation.close())
		}
	}()
	if err := observation.openParents(parts[:len(parts)-1]); err != nil {
		return nil, err
	}
	if observation.missing == "" {
		if err := observation.openLeaf(); err != nil {
			return nil, err
		}
	}
	if err := observation.revalidate(); err != nil {
		return nil, err
	}
	return observation, nil
}

func (observation *artifactObservation) parent() heldArtifactDirectory {
	if len(observation.parents) == 0 {
		return observation.project.directory
	}
	return observation.parents[len(observation.parents)-1]
}

func (observation *artifactObservation) openParents(parts []string) error {
	if err := observation.project.revalidate(); err != nil {
		return err
	}
	for _, name := range parts {
		parent := observation.parent()
		before, err := parent.root.Lstat(name)
		if os.IsNotExist(err) {
			observation.missing = name
			return nil
		}
		if err != nil {
			return err
		}
		child, err := parent.child(name, before)
		if err != nil {
			return err
		}
		observation.parents = append(observation.parents, child)
	}
	return observation.revalidatePath()
}

func (observation *artifactObservation) openLeaf() error {
	parent := observation.parent()
	before, err := parent.root.Lstat(observation.leaf)
	if os.IsNotExist(err) {
		observation.missing = observation.leaf
		return nil
	}
	if err != nil {
		return err
	}
	if !boundedArtifactFile(before) {
		return fmt.Errorf("artifact %q is not a bounded ordinary file", observation.path)
	}
	file, err := atomicfile.OpenRootReadFile(parent.root, observation.leaf)
	if err != nil {
		return err
	}
	observation.file, observation.original = file, before
	facts, err := observation.readFacts()
	if err != nil {
		return err
	}
	observation.facts = &facts
	return nil
}

func (observation *artifactObservation) revalidatePath() error {
	if err := observation.project.revalidate(); err != nil {
		return err
	}
	parent := observation.project.directory
	for _, child := range observation.parents {
		named, err := parent.root.Lstat(child.name)
		if err != nil || !sameArtifactDirectory(child.info, named) {
			return errors.Join(err, fmt.Errorf("artifact parent %q changed", child.name))
		}
		if err := child.revalidateHeld(); err != nil {
			return err
		}
		parent = child
	}
	return nil
}

func (observation *artifactObservation) revalidate() error {
	if err := observation.revalidatePath(); err != nil {
		return err
	}
	if observation.missing != "" {
		_, err := observation.parent().root.Lstat(observation.missing)
		if !os.IsNotExist(err) {
			return errors.Join(err, fmt.Errorf("artifact %q no longer has its original absence", observation.path))
		}
		return observation.revalidatePath()
	}
	facts, err := observation.readFacts()
	if err != nil || observation.facts == nil || facts != *observation.facts {
		return errors.Join(err, fmt.Errorf("artifact %q observation changed", observation.path))
	}
	return observation.revalidatePath()
}

func (observation *artifactObservation) readFacts() (domain.ArtifactFacts, error) {
	identity, err := observation.verifyLeaf()
	if err != nil {
		return domain.ArtifactFacts{}, err
	}
	hash := sha256.New()
	n, err := io.Copy(hash, io.NewSectionReader(observation.file, 0, maxObservedArtifactBytes+1))
	if err != nil || n != observation.original.Size() || n > maxObservedArtifactBytes {
		return domain.ArtifactFacts{}, errors.Join(err, fmt.Errorf("artifact %q bytes changed during bounded read", observation.path))
	}
	after, err := observation.verifyLeaf()
	if err != nil || after != identity {
		return domain.ArtifactFacts{}, errors.Join(err, fmt.Errorf("artifact %q identity changed during read", observation.path))
	}
	return domain.ArtifactFacts{Path: observation.path, RootID: observation.project.directory.id,
		ParentID: observation.parent().id, FileID: identity, SHA256: fmt.Sprintf("%x", hash.Sum(nil))}, nil
}

func (observation *artifactObservation) verifyLeaf() (string, error) {
	held, err := observation.file.Stat()
	if err != nil || !sameObservedArtifact(observation.original, held) {
		return "", errors.Join(err, fmt.Errorf("held artifact %q changed", observation.path))
	}
	named, err := observation.parent().root.Lstat(observation.leaf)
	if err != nil || !sameObservedArtifact(held, named) {
		return "", errors.Join(err, fmt.Errorf("named artifact %q changed", observation.path))
	}
	return artifactLeafIdentity(observation.file)
}

func boundedArtifactFile(info os.FileInfo) bool {
	return info != nil && info.Mode().IsRegular() && info.Size() >= 0 && info.Size() <= maxObservedArtifactBytes
}

func sameObservedArtifact(before, after os.FileInfo) bool {
	return boundedArtifactFile(before) && boundedArtifactFile(after) && os.SameFile(before, after) &&
		before.Mode() == after.Mode() && before.Size() == after.Size() && before.ModTime().Equal(after.ModTime())
}

func (observation *artifactObservation) close() error {
	var err error
	if observation.file != nil {
		err = observation.file.Close()
		observation.file = nil
	}
	for i := len(observation.parents) - 1; i >= 0; i-- {
		err = errors.Join(err, observation.parents[i].root.Close())
	}
	observation.parents = nil
	return err
}
