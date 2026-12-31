package domain

import (
	"path/filepath"
	"testing"
)

func TestCanonicalArtifactPath(t *testing.T) {
	t.Parallel()
	for _, path := range []string{"commands/Demo_1.md", "generated/skills/claude/demo/SKILL.md", "generated/skills/codex/demo/SKILL.md"} {
		for _, input := range []string{path, filepath.FromSlash(path)} {
			got, err := CanonicalArtifactPath(input)
			if err != nil || got != path {
				t.Fatalf("canonical(%q) = %q, %v; want %q", input, got, err, path)
			}
		}
	}
	for _, path := range []string{"", "/commands/demo.md", "../commands/demo.md", "commands/../commands/demo.md", "commands//demo.md", "commands/demo.md/", "commands/demo.md:stream", "commands/CON.md", "commands/lpt1.md", "generated/skills/claude/NUL/SKILL.md", "generated/skills/claude/ghost/notes.md", "generated/skills/claude/ghost/sub/SKILL.md", "generated/skills/other/demo/SKILL.md", "generated/skills/codex/demo/skill.md", "commands/.md", "commands/name with spaces.md", "C:/commands/demo.md"} {
		if _, err := CanonicalArtifactPath(path); err == nil {
			t.Errorf("accepted invalid path %q", path)
		}
	}
}

func TestValidateArtifactBatch(t *testing.T) {
	t.Parallel()
	const path = "generated/skills/claude/demo/SKILL.md"
	writes := []Artifact{{RelPath: path}}
	if err := ValidateArtifactBatch(writes, []string{"commands/demo.md"}); err != nil {
		t.Fatal(err)
	}
	for _, stale := range [][]string{{path}, {filepath.FromSlash(path)}, {"generated/skills/claude/DEMO/SKILL.md"}, {"commands/demo.md", "commands/DEMO.md"}, {"../outside"}} {
		if err := ValidateArtifactBatch(writes, stale); err == nil {
			t.Errorf("accepted conflicting batch: %v", stale)
		}
	}
	if err := ValidateArtifactBatch([]Artifact{writes[0], writes[0]}, nil); err == nil {
		t.Fatal("accepted duplicate write")
	}
}
