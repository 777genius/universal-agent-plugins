package domain

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

func TestDecideArtifactMutation(t *testing.T) {
	const path = "generated/skills/claude/demo/SKILL.md"
	old := Artifact{RelPath: path, Content: []byte("original")}
	next := Artifact{RelPath: path, Content: []byte("updated")}
	owned := ArtifactFacts{Path: path, RootID: "root-1", ParentID: "parent-1", FileID: "file-1", SHA256: fmt.Sprintf("%x", sha256.Sum256(old.Content))}
	change := func(mutate func(*ArtifactFacts)) *ArtifactFacts {
		copy := owned
		mutate(&copy)
		return &copy
	}
	for _, tc := range []struct {
		name               string
		desired            *Artifact
		recorded, observed *ArtifactFacts
		want               ArtifactMutation
	}{
		{"new destination", &next, nil, nil, ArtifactCreate},
		{"owned unchanged", &old, &owned, &owned, ArtifactUnchanged},
		{"owned replace", &next, &owned, &owned, ArtifactReplace},
		{"owned stale", nil, &owned, &owned, ArtifactRemove},
		{"foreign identical is no-op", &old, nil, &owned, ArtifactUnchanged},
		{"foreign stale is retained", nil, nil, &owned, ArtifactUnchanged},
		{"foreign absent is no-op", nil, nil, nil, ArtifactUnchanged},
		{"foreign differing", &next, nil, &owned, ""},
		{"owned missing", &next, &owned, nil, ""},
		{"owned missing stale", nil, &owned, nil, ""},
		{"edited content", &next, &owned, change(func(f *ArtifactFacts) { f.SHA256 = fmt.Sprintf("%x", sha256.Sum256(next.Content)) }), ""},
		{"same bytes replacement", nil, &owned, change(func(f *ArtifactFacts) { f.FileID = "replacement" }), ""},
		{"changed parent", nil, &owned, change(func(f *ArtifactFacts) { f.ParentID = "replacement" }), ""},
		{"changed root", &old, &owned, change(func(f *ArtifactFacts) { f.RootID = "replacement" }), ""},
		{"foreign receipt path", &old, change(func(f *ArtifactFacts) { f.Path = "commands/other.md" }), &owned, ""},
		{"incomplete receipt", nil, change(func(f *ArtifactFacts) { f.FileID = "" }), &owned, ""},
		{"invalid digest", &old, nil, change(func(f *ArtifactFacts) { f.SHA256 = "invalid" }), ""},
		{"mismatched desired path", &Artifact{RelPath: "commands/other.md"}, &owned, &owned, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := DecideArtifactMutation(path, tc.desired, tc.recorded, tc.observed)
			if (err != nil) != (tc.want == "") || got != tc.want {
				t.Fatalf("got %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}
