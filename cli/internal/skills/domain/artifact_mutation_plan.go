package domain

import (
	"fmt"
	"sort"
)

// ArtifactMutationStep is an intended change, not a filesystem authorization.
// The effect adapter must retain and revalidate the original observations.
type ArtifactMutationStep struct {
	Path     string
	Mutation ArtifactMutation
}

// PlanArtifactMutations decides the entire batch before exposing any action.
// recorded must come from the authenticated receipt inventory. observed must
// contain an explicit entry for every requested path: nil represents proven
// absence, while a missing key is an incomplete observation and is refused.
// Keys use CanonicalArtifactPath's slash spelling. Unselected records are not
// inspected or changed by this plan.
func PlanArtifactMutations(artifacts []Artifact, stale []string, recorded map[string]ArtifactFacts, observed map[string]*ArtifactFacts) ([]ArtifactMutationStep, error) {
	if err := ValidateArtifactBatch(artifacts, stale); err != nil {
		return nil, err
	}
	steps := make([]ArtifactMutationStep, 0, len(artifacts)+len(stale))
	for i := range artifacts {
		step, err := planArtifactMutation(artifacts[i].RelPath, &artifacts[i], recorded, observed)
		if err != nil {
			return nil, err
		}
		steps = append(steps, step)
	}
	for _, rel := range stale {
		step, err := planArtifactMutation(rel, nil, recorded, observed)
		if err != nil {
			return nil, err
		}
		steps = append(steps, step)
	}
	sort.Slice(steps, func(i, j int) bool { return steps[i].Path < steps[j].Path })
	return steps, nil
}

func planArtifactMutation(rel string, desired *Artifact, recorded map[string]ArtifactFacts, observed map[string]*ArtifactFacts) (ArtifactMutationStep, error) {
	canonical, err := CanonicalArtifactPath(rel)
	if err != nil {
		return ArtifactMutationStep{}, err
	}
	current, ok := observed[canonical]
	if !ok {
		return ArtifactMutationStep{}, fmt.Errorf("missing artifact observation: %q", canonical)
	}
	var previous *ArtifactFacts
	if facts, ok := recorded[canonical]; ok {
		previous = &facts
	}
	mutation, err := DecideArtifactMutation(canonical, desired, previous, current)
	if err != nil {
		return ArtifactMutationStep{}, err
	}
	return ArtifactMutationStep{Path: canonical, Mutation: mutation}, nil
}
