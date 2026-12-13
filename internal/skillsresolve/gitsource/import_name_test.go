package gitsource

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/777genius/plugin-kit-ai/internal/skillsresolve"
)

func TestGitImportNameResolutionAndRawPreview(t *testing.T) {
	for _, tc := range []struct{ path, name string }{{"skills/react-best-practices", "vercel-react-best-practices"}, {"taste-skill", "design-taste-frontend"}} {
		t.Run(tc.name, func(t *testing.T) {
			root, source, scratch := fixture(t)
			raw := document(tc.name)
			put(t, root, tc.path+"/SKILL.md", raw)
			sha := commit(t, root)
			service := skillsresolve.New(source)
			result, err := service.Resolve(t.Context(), skillsresolve.Request{Repository: "example/fixture", SkillNameHint: pointer(tc.name)})
			digest := sha256.Sum256([]byte(raw))
			if err != nil || result.Status != "resolved" || result.Skill == nil || result.Skill.Path != tc.path || result.Commit != sha || result.Skill.RawContent != raw || result.Skill.RawSHA256 != hex.EncodeToString(digest[:]) {
				t.Fatalf("canonical API resolution: %+v %v", result, err)
			}
			assertClean(t, scratch)
			put(t, root, "duplicate/upstream-name/SKILL.md", raw)
			sha = commit(t, root)
			result, err = service.Resolve(t.Context(), skillsresolve.Request{Repository: "example/fixture", SkillNameHint: pointer(tc.name)})
			if err != nil || result.Status != "selection_required" || len(result.Candidates) != 2 {
				t.Fatalf("duplicate canonical names guessed: %+v %v", result, err)
			}
			result, err = service.Resolve(t.Context(), skillsresolve.Request{Repository: "example/fixture", Path: pointer(tc.path), Commit: &sha})
			if err != nil || result.Status != "resolved" || result.Skill == nil || result.Skill.Path != tc.path || result.Skill.RawContent != raw {
				t.Fatalf("pinned path selection: %+v %v", result, err)
			}
			assertClean(t, scratch)
		})
	}
}
