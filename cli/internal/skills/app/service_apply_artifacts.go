package app

import (
	"context"
	"path/filepath"
	"sort"
	"strings"

	"github.com/777genius/plugin-kit-ai/cli/internal/skills/domain"
)

// GenerateAndApply is the single legacy CLI mutation path. Rendering and
// selecting stale records happen under the private transaction's writer lock.
func (s Service) GenerateAndApply(ctx context.Context, opts RenderOptions) (RenderResult, error) {
	var result RenderResult
	err := s.Repo.ApplyArtifacts(ctx, opts.Root, func(recorded map[string]domain.ArtifactFacts) ([]domain.Artifact, []string, error) {
		rendered, err := s.generateWithInventory(opts, recordedArtifactInventory(recorded))
		if err != nil {
			return nil, nil, err
		}
		result = rendered
		return rendered.Artifacts, rendered.StalePaths, nil
	})
	if err != nil {
		return RenderResult{}, err
	}
	return result, nil
}

func recordedArtifactInventory(recorded map[string]domain.ArtifactFacts) artifactInventoryReader {
	return func(_ string, selected map[string]struct{}) ([]string, error) {
		paths := make([]string, 0, len(recorded))
		for path := range recorded {
			parts := strings.Split(path, "/")
			if len(parts) == 2 && parts[0] == "commands" {
				paths = append(paths, filepath.FromSlash(path))
				continue
			}
			if len(parts) == 5 && parts[0] == "generated" && parts[1] == "skills" {
				if _, ok := selected[parts[2]]; ok {
					paths = append(paths, filepath.FromSlash(path))
				}
			}
		}
		sort.Strings(paths)
		return paths, nil
	}
}
