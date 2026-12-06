package agentpluginscli

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/skillsource"
)

func TestGitSkillCanonicalNameColdLifecycle(t *testing.T) {
	for _, tc := range []struct{ path, name string }{{"skills/react-best-practices", "vercel-react-best-practices"}, {"taste-skill", "design-taste-frontend"}} {
		t.Run(tc.name, func(t *testing.T) {
			j, repo, _ := skillJourney(t)
			raw := "---\r\nname: " + tc.name + "\r\ndescription: Import source identity\r\nmetadata: {version: original}\r\n---\r\nExact upstream bytes.\r\n"
			upstream := filepath.Join(repo, filepath.FromSlash(tc.path))
			writeImportSkillFile(t, filepath.Join(upstream, "SKILL.md"), raw)
			writeImportSkillFile(t, filepath.Join(upstream, "scripts/run"), "#!/bin/sh\nprintf inert\n")
			writeImportSkillFile(t, filepath.Join(upstream, "references/data"), "resource\x00\xff\r\n")
			writeImportSkillFile(t, filepath.Join(repo, "duplicate", "upstream-copy", "SKILL.md"), raw)
			savedJourneyGit(t, repo, "add", ".")
			savedJourneyGit(t, repo, "update-index", "--chmod=+x", tc.path+"/scripts/run")
			savedJourneyGit(t, repo, "commit", "-m", "test: canonical name differs from upstream folder")
			sha := savedJourneyGit(t, repo, "rev-parse", "HEAD")
			args := []string{"skills", "add", "acme/tools", "--skill", tc.name, "--path", tc.path, "--ref", "main", "--target", "codex", "--no-ui", "--yes", "--format", "json"}
			if _, _, err := j.cli.execute(false, "skills", "add", "acme/tools", "--skill", tc.name, "--target", "codex", "--no-ui", "--yes", "--format", "json"); err == nil {
				t.Fatal("duplicate canonical names were selected without --path")
			}
			j.run(t, args...)
			req, lock := j.intent(t)
			pin := lock.Packages[0]
			if pin.Source.Git.Skill != tc.name || pin.Source.Git.Path != tc.path || pin.Source.Git.ResolvedSkillPath != tc.path || pin.Source.Git.Commit != sha || pin.Source.Git.RawTreeDigest == "" {
				t.Fatalf("source facts lost: %+v", pin)
			}
			initial := j.state(t).Installations[0]
			if err := os.RemoveAll(filepath.Join(repo, "duplicate")); err != nil {
				t.Fatal(err)
			}
			// Advance and relocate upstream; fresh locked restore must use the old commit/path.
			moved := "relocated/source-copy"
			if err := os.MkdirAll(filepath.Join(repo, "relocated"), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(upstream, filepath.Join(repo, filepath.FromSlash(moved))); err != nil {
				t.Fatal(err)
			}
			writeImportSkillFile(t, filepath.Join(repo, filepath.FromSlash(moved), "references/data"), "updated upstream resource")
			savedJourneyGit(t, repo, "add", "-A")
			savedJourneyGit(t, repo, "commit", "-m", "test: relocate canonical Skill")
			fresh := newSavedJourney(t, repo)
			fresh.cli.app.SourceAcquirer = skillsource.Acquirer{Acquirer: fresh.source.Acquirer}
			mp, lp := j.cli.app.dependencyPaths()
			fmp, flp := fresh.cli.app.dependencyPaths()
			for from, to := range map[string]string{mp: fmp, lp: flp} {
				body, err := os.ReadFile(from)
				if err != nil {
					t.Fatal(err)
				}
				writeImportSkillFile(t, to, string(body))
			}
			fresh.run(t, "deps", "sync", "--locked", "--yes", "--format", "json")
			_, restored := fresh.intent(t)
			if !reflect.DeepEqual(lock, restored) {
				t.Fatal("cold restore changed immutable lock")
			}
			snapshot, err := fresh.cli.app.dependencyStore().Get(t.Context(), pin.DigestAlgorithm, pin.TreeDigest)
			if err != nil {
				t.Fatal(err)
			}
			for relative, want := range map[string]string{"SKILL.md": raw, "references/data": "resource\x00\xff\r\n", "scripts/run": "#!/bin/sh\nprintf inert\n"} {
				got, err := os.ReadFile(filepath.Join(snapshot.Root, "skills", tc.name, filepath.FromSlash(relative)))
				if err != nil || string(got) != want {
					t.Fatalf("cold bytes %s: %q %v", relative, got, err)
				}
			}
			if !reflect.DeepEqual(pin.ExecutableFiles, []string{"skills/" + tc.name + "/scripts/run"}) {
				t.Fatal("executable identity lost", pin.ExecutableFiles)
			}
			j.run(t, "update", pin.Alias, "--format", "json")
			updatedReq, updated := j.intent(t)
			after := j.state(t).Installations[0]
			facts := updated.Packages[0].Source.Git
			if facts.Path != tc.path || facts.ResolvedSkillPath != moved || facts.Commit == sha || facts.RawTreeDigest == pin.Source.Git.RawTreeDigest || updated.Packages[0].TreeDigest == pin.TreeDigest || !reflect.DeepEqual(req, updatedReq) || initial.InstallationID != after.InstallationID {
				t.Fatalf("update lost identity: %+v", updated)
			}
			j.run(t, "remove", pin.Alias, "--external-uninstalled", "--format", "json")
			remaining, _ := j.intent(t)
			if len(remaining.Dependencies) != 0 || len(j.state(t).EnvironmentReceipts) != 0 {
				t.Fatal("remove left canonical Skill ownership")
			}
		})
	}
}

func writeImportSkillFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
}
