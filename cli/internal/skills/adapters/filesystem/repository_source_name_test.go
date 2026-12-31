package filesystem

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/777genius/plugin-kit-ai/cli/internal/skills/domain"
)

func TestRepositoryRejectsInvalidSourceNames(t *testing.T) {
	t.Parallel()
	base := t.TempDir()
	root := filepath.Join(base, "repo")
	if err := os.MkdirAll(filepath.Join(root, "skills"), 0o755); err != nil {
		t.Fatal(err)
	}
	const body = "---\nname: private\ndescription: private\n---\n# private\n"
	for _, target := range []string{filepath.Join(root, "private"), filepath.Join(base, "private")} {
		if err := os.MkdirAll(target, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(target, "SKILL.md"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"../private", "../../private", `..\private`, "", "con", "sub/name"} {
		t.Run(name, func(t *testing.T) {
			want := domain.ValidateSkillName(name)
			if want == nil {
				t.Fatal("invalid test name")
			}
			if _, err := (Repository{}).LoadSkill(root, name); err == nil || err.Error() != want.Error() {
				t.Errorf("LoadSkill(%q) = %v, want %v", name, err, want)
			}
		})
	}
}

func TestRepositoryInitRejectsInvalidNameBeforeMutation(t *testing.T) {
	t.Parallel()
	base := t.TempDir()
	root := filepath.Join(base, "repo")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"../private", "../../private", `..\private`, "", "con", "sub/name"} {
		t.Run(name, func(t *testing.T) {
			want := domain.ValidateSkillName(name)
			if want == nil {
				t.Fatal("invalid test name")
			}
			if err := (Repository{}).InitSkill(root, TemplateData{SkillName: name}, TemplateDocsOnly, true); err == nil || err.Error() != want.Error() {
				t.Errorf("InitSkill(%q) = %v, want %v", name, err, want)
			}
		})
	}
	for _, path := range []string{filepath.Join(root, "skills"), filepath.Join(root, "private"), filepath.Join(base, "private")} {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Errorf("unexpected filesystem effect at %q: %v", path, err)
		}
	}
}
