package skillsource

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/loader"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/packagedigest"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/specregistry"
)

// Source layouts match Vercel and Taste; canonical names must not rewrite raw bytes.
func TestGitImportCanonicalNamePreservesSourceLayout(t *testing.T) {
	for _, tc := range []struct{ path, name string }{
		{"skills/react-best-practices", "vercel-react-best-practices"},
		{"taste-skill", "design-taste-frontend"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, a := fixture(t)
			put(t, root, tc.path+"/SKILL.md", document(tc.name), 0600)
			put(t, root, tc.path+"/scripts/run", "#!/bin/sh\nprintf resource-only\n", 0700)
			put(t, root, tc.path+"/references/data", "upstream\x00\xff\r\n", 0600)
			sha := commitFixture(t, root)
			s, err := a.Open(t.Context(), Source{Repository: "example/fixture", Commit: sha})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = s.Close() }()
			catalog, err := s.Scan(t.Context(), "")
			if err != nil || !catalog.Complete || len(catalog.Candidates) != 1 {
				t.Fatalf("catalog=%+v %v", catalog, err)
			}
			candidate := catalog.Candidates[0]
			if candidate.Status != "available" || candidate.Name != tc.name || candidate.Path != tc.path || candidate.ID != digest([]byte("example/fixture\x00"+sha+"\x00"+tc.path)) {
				t.Fatalf("source identity changed: %+v", candidate)
			}
			preview, err := s.Preview(t.Context(), tc.path)
			if err != nil || preview.Path != tc.path || preview.Skill.Name != tc.name || preview.RawContent != document(tc.name) || string(preview.Skill.Raw) != document(tc.name) || len(preview.Resources) != 2 {
				t.Fatalf("preview=%+v %v", preview, err)
			}
			raw, err := a.AcquireGitHubSkill(t.Context(), "example/fixture", sha, tc.path)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = packagedigest.Remove(raw) }()
			key := "github-skill:example/fixture:" + tc.name + ":" + tc.path
			artifact, err := Normalize(t.Context(), raw, tc.name, key)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = packagedigest.Remove(artifact) }()
			registry, err := specregistry.New()
			if err != nil {
				t.Fatal(err)
			}
			envelope, err := (loader.Loader{Registry: registry}).LoadSnapshot(t.Context(), artifact)
			if err != nil || len(envelope.Skills) != 1 || envelope.Skills[tc.name].Name != tc.name {
				t.Fatalf("strict installed package: %+v %v", envelope, err)
			}
			for _, relative := range []string{"SKILL.md", "scripts/run", "references/data"} {
				before, err := os.ReadFile(filepath.Join(raw.Root, relative))
				if err != nil {
					t.Fatal(err)
				}
				after, err := os.ReadFile(filepath.Join(artifact.Root, "skills", tc.name, relative))
				if err != nil || string(before) != string(after) {
					t.Fatalf("upstream bytes changed: %s %v", relative, err)
				}
			}
			if !reflect.DeepEqual(artifact.ExecutableFiles, []string{"skills/" + tc.name + "/scripts/run"}) {
				t.Fatal("executable inventory changed", artifact.ExecutableFiles)
			}
			if _, err = Normalize(t.Context(), raw, "wrong-name", key); err == nil {
				t.Fatal("tampered expected name accepted")
			}
		})
	}
}
