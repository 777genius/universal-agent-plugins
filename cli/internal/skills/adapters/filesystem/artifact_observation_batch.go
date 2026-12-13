package filesystem

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/777genius/plugin-kit-ai/cli/internal/skills/domain"
)

// observedArtifactBatch keeps the observations that produced the domain plan
// alive. It does not yet perform a filesystem effect or write a receipt.
// The transaction must supply an authenticated inventory under its writer lock.
type observedArtifactBatch struct {
	project      *heldArtifactProject
	observations []*artifactObservation
	steps        []domain.ArtifactMutationStep
	desired      map[string]domain.Artifact
}

func prepareObservedArtifactBatch(root string, artifacts []domain.Artifact, stale []string, recorded map[string]domain.ArtifactFacts) (_ *observedArtifactBatch, resultErr error) {
	if err := domain.ValidateArtifactBatch(artifacts, stale); err != nil {
		return nil, err
	}
	sealed, desired, err := snapshotArtifactInputs(artifacts)
	if err != nil {
		return nil, err
	}
	project, err := openArtifactProject(root)
	if err != nil {
		return nil, err
	}
	batch := &observedArtifactBatch{project: project, observations: make([]*artifactObservation, 0, len(artifacts)+len(stale)), desired: desired}
	defer func() {
		if resultErr != nil {
			resultErr = errors.Join(resultErr, batch.close())
		}
	}()
	if err := domain.ValidateArtifactInventory(project.directory.id, recorded); err != nil {
		return nil, err
	}
	observed := make(map[string]*domain.ArtifactFacts, len(artifacts)+len(stale))
	for _, artifact := range sealed {
		if err := batch.observe(artifact.RelPath, observed); err != nil {
			return nil, err
		}
	}
	for _, path := range stale {
		if err := batch.observe(path, observed); err != nil {
			return nil, err
		}
	}
	batch.steps, err = domain.PlanArtifactMutations(sealed, stale, recorded, observed)
	if err != nil {
		return nil, err
	}
	if err := batch.revalidate(); err != nil {
		return nil, err
	}
	return batch, nil
}

func (batch *observedArtifactBatch) observe(path string, observed map[string]*domain.ArtifactFacts) error {
	observation, err := observeArtifact(batch.project, path)
	if err != nil {
		return err
	}
	batch.observations = append(batch.observations, observation)
	observed[observation.path] = observation.facts
	return nil
}

func (batch *observedArtifactBatch) revalidate() error {
	for _, observation := range batch.observations {
		if err := observation.revalidate(); err != nil {
			return err
		}
	}
	return batch.project.revalidate()
}

func (batch *observedArtifactBatch) close() error {
	var err error
	for _, observation := range batch.observations {
		err = errors.Join(err, observation.close())
	}
	return errors.Join(err, batch.project.close())
}

func snapshotArtifactInputs(artifacts []domain.Artifact) ([]domain.Artifact, map[string]domain.Artifact, error) {
	const maxTotalBytes int64 = 64 << 20
	sealed := make([]domain.Artifact, 0, len(artifacts))
	desired := make(map[string]domain.Artifact, len(artifacts))
	var total int64
	for _, artifact := range artifacts {
		path, err := domain.CanonicalArtifactPath(artifact.RelPath)
		if err != nil {
			return nil, nil, err
		}
		size := int64(len(artifact.Content))
		if size > maxObservedArtifactBytes || total > maxTotalBytes-size {
			return nil, nil, fmt.Errorf("artifact batch payload limit exceeded")
		}
		total += size
		copy := domain.Artifact{RelPath: path, Content: bytes.Clone(artifact.Content)}
		sealed = append(sealed, copy)
		desired[path] = copy
	}
	return sealed, desired, nil
}
