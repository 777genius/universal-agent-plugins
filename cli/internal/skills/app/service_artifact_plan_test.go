package app

import (
	"path/filepath"
	"testing"

	"github.com/777genius/plugin-kit-ai/cli/internal/skills/domain"
)

func TestFinalizeArtifactsDoesNotRemoveRetainedOutput(t *testing.T) {
	t.Parallel()
	const retained = "generated/skills/claude/demo/SKILL.md"
	const obsolete = "generated/skills/codex/demo/SKILL.md"
	result, err := finalizeArtifacts([]domain.Artifact{{RelPath: filepath.FromSlash(retained)}}, map[string]struct{}{
		retained: {},
		obsolete: {},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.StalePaths) != 1 || result.StalePaths[0] != filepath.FromSlash(obsolete) {
		t.Fatalf("wrong stale paths: %v", result.StalePaths)
	}
}

func TestFinalizeArtifactsRefusesStaleCaseAlias(t *testing.T) {
	t.Parallel()
	result, err := finalizeArtifacts([]domain.Artifact{{RelPath: filepath.FromSlash("generated/skills/claude/demo/SKILL.md")}}, map[string]struct{}{
		"generated/skills/claude/Demo/SKILL.md": {},
	})
	if err == nil || len(result.Artifacts) != 0 || len(result.StalePaths) != 0 {
		t.Fatalf("expected empty result and conflict, got %+v, %v", result, err)
	}
}
