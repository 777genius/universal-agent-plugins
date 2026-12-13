package domain

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"testing"
)

func TestPlanArtifactMutationsAllOrNothing(t *testing.T) {
	const first = "commands/a.md"
	const last = "generated/skills/claude/b/SKILL.md"
	foreign := ArtifactFacts{Path: last, RootID: "root", ParentID: "parent", FileID: "file", SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte("foreign")))}
	artifacts := []Artifact{{RelPath: first, Content: []byte("new")}, {RelPath: last, Content: []byte("different")}}
	for _, test := range []struct {
		name     string
		observed map[string]*ArtifactFacts
	}{
		{"foreign conflict", map[string]*ArtifactFacts{first: nil, last: &foreign}},
		{"incomplete observation", map[string]*ArtifactFacts{first: nil}},
	} {
		t.Run(test.name, func(t *testing.T) {
			steps, err := PlanArtifactMutations(artifacts, nil, nil, test.observed)
			if err == nil || steps != nil {
				t.Fatalf("expected complete batch refusal, got %+v, %v", steps, err)
			}
		})
	}
	steps, err := PlanArtifactMutations(artifacts[:1], []string{last}, nil, map[string]*ArtifactFacts{first: nil, last: &foreign})
	want := []ArtifactMutationStep{{Path: first, Mutation: ArtifactCreate}, {Path: last, Mutation: ArtifactUnchanged}}
	if err != nil || !reflect.DeepEqual(steps, want) {
		t.Fatalf("plan = %+v, %v; want %+v", steps, err, want)
	}
}

func TestPlanArtifactMutationsRejectsAmbiguousPath(t *testing.T) {
	steps, err := PlanArtifactMutations([]Artifact{{RelPath: "commands/Demo.md"}}, []string{"commands/demo.md"}, nil, nil)
	if err == nil || steps != nil {
		t.Fatalf("ambiguous plan accepted: %+v, %v", steps, err)
	}
}
