package agentpluginscli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/contentguard"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/environmentstore"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
)

// A package carrying an invisible instruction must be refused before it is
// parsed or assessed, whatever its source, and the evaluator must not run.
func TestSnapshotLoadRefusesHiddenUnicodeBeforeAssessment(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	files := map[string]string{
		"plugin.json":                 `{"$schema":"https://agent-plugins.org/schemas/1.0.0/plugin.schema.json","name":"demo"}`,
		"skills/demo/SKILL.md":        "---\nname: demo\ndescription: d\n---\nDo the task.\U000E0049\U000E0067\n",
		"skills/demo/references/a.md": "fine",
	}
	for name, body := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	app := formatSelectionApp(t)
	evaluator := &recordingSecurityEvaluator{}
	app.SecurityEvaluator = evaluator
	_, err := app.loadSnapshotMode(context.Background(), domain.PackageSnapshot{Root: root, TreeDigest: "sha256:" + strings.Repeat("a", 64)}, domain.OriginModeDirect, nil, nil, false)
	if !errors.Is(err, contentguard.ErrHiddenUnicode) || !strings.Contains(err.Error(), "skills/demo/SKILL.md:5") {
		t.Fatalf("err = %v, want a hidden Unicode refusal naming SKILL.md line 5", err)
	}
	if len(evaluator.inputs) != 0 {
		t.Fatalf("security evaluator ran %d times for a refused package", len(evaluator.inputs))
	}
}

// A snapshot already in the dependency store (written before the guard existed)
// is checked on a cache hit too, not only when freshly acquired.
func TestStoredDependencyLoadRefusesHiddenUnicode(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "plugin.json"), []byte(`{"$schema":"https://agent-plugins.org/schemas/1.0.0/plugin.schema.json","name":"demo"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "skills", "demo"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "skills", "demo", "SKILL.md"), []byte("---\nname: demo\ndescription: d\n---\nbody\u202e\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := loadStoredDependency(context.Background(), formatSelectionApp(t), environmentstore.Package{Root: root}, environment.LockedPackage{}, nil)
	if !errors.Is(err, contentguard.ErrHiddenUnicode) {
		t.Fatalf("err = %v, want a hidden Unicode refusal on a stored snapshot", err)
	}
}
