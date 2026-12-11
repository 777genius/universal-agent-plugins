package app

import (
	"path/filepath"
	"sort"

	"github.com/777genius/plugin-kit-ai/cli/internal/skills/domain"
)

// finalizeArtifacts uses a single path identity for renderer and inventory
// paths. On Windows these previously used different separator conventions.
func finalizeArtifacts(out []domain.Artifact, managed map[string]struct{}) (RenderResult, error) {
	sort.Slice(out, func(i, j int) bool { return out[i].RelPath < out[j].RelPath })
	keep := make(map[string]struct{}, len(out))
	for _, artifact := range out {
		keep[filepath.ToSlash(artifact.RelPath)] = struct{}{}
	}
	var stale []string
	for path := range managed {
		if _, ok := keep[path]; !ok {
			stale = append(stale, filepath.FromSlash(path))
		}
	}
	sort.Strings(stale)
	if err := domain.ValidateArtifactBatch(out, stale); err != nil {
		return RenderResult{}, err
	}
	return RenderResult{Artifacts: out, StalePaths: stale}, nil
}
