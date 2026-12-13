package pluginkitairepo_test

import (
	"fmt"
	"slices"
	"testing"

	"gopkg.in/yaml.v3"
)

type mainSupersessionWorkflow struct {
	On          map[string]yaml.Node `yaml:"on"`
	Concurrency struct {
		Group  string `yaml:"group"`
		Cancel string `yaml:"cancel-in-progress"`
	} `yaml:"concurrency"`
}

func TestCIMainPushEvidenceIsNeverCancelledByNextMerge(t *testing.T) {
	const suffix = "${{ github.event_name }}-${{ github.event_name == 'pull_request' && (github.event.pull_request.number || github.ref) || github.run_id }}"
	const prOnly = "${{ github.event_name == 'pull_request' }}"
	cases := []struct {
		file, prefix string
		triggers     []string
	}{
		{"package-manager-e2e.yml", "package-manager-e2e", []string{"pull_request", "push", "schedule", "workflow_dispatch"}},
		{"source-transports.yml", "source-transports", []string{"pull_request", "push", "workflow_dispatch"}},
		{"landing.yml", "landing", []string{"pull_request", "push", "schedule", "workflow_dispatch"}},
		{"opencode-sdk.yml", "opencode-sdk", []string{"pull_request", "push", "workflow_dispatch"}},
		{"coverage.yml", "coverage", []string{"pull_request", "push"}},
		{"agentplugins-native-install.yml", "agentplugins-native-install", []string{"pull_request", "push", "workflow_run", "schedule", "workflow_dispatch"}},
	}
	for _, tc := range cases {
		t.Run(tc.file, func(t *testing.T) {
			var w mainSupersessionWorkflow
			if err := yaml.Unmarshal([]byte(readRepoFile(t, RepoRoot(t), ".github", "workflows", tc.file)), &w); err != nil {
				t.Fatal(err)
			}
			actual := make([]string, 0, len(w.On))
			for name := range w.On {
				actual = append(actual, name)
			}
			slices.Sort(actual)
			slices.Sort(tc.triggers)
			if !slices.Equal(actual, tc.triggers) {
				t.Fatalf("original qualification event roster changed: got %v, want %v", actual, tc.triggers)
			}
			wantGroup, wantCancel := tc.prefix+"-"+suffix, prOnly
			if tc.file == "package-manager-e2e.yml" {
				wantGroup = tc.prefix + "-${{ github.event_name }}-${{ " + heavyPRLaneRealRun + " && github.event.pull_request.number || github.run_id }}"
				wantCancel = heavyPRLaneCancel
			}
			if got, want := w.Concurrency.Group, wantGroup; got != want {
				t.Fatalf("main push must retain exact run identity: got %q, want %q", got, want)
			}
			if w.Concurrency.Cancel != wantCancel {
				t.Fatalf("only obsolete PR runs may be canceled: %s", w.Concurrency.Cancel)
			}
		})
	}
}

func TestCIPackageManagerConcurrencyPreservesPRIsolationAndEveryMainPush(t *testing.T) {
	var w mainSupersessionWorkflow
	if err := yaml.Unmarshal([]byte(readRepoFile(t, RepoRoot(t), ".github", "workflows", "package-manager-e2e.yml")), &w); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, event, action, label string
		draft, sharePR             bool
	}{
		{"synchronize", "pull_request", "synchronize", "", false, true},
		{"opened draft", "pull_request", "opened", "", true, true},
		{"full draft label", "pull_request", "labeled", "ci:full", true, true},
		{"unrelated draft label", "pull_request", "labeled", "docs", true, false},
		{"unrelated ready label", "pull_request", "labeled", "docs", false, false},
		{"full ready label", "pull_request", "labeled", "ci:full", false, false},
		{"main push", "push", "", "", false, false},
		{"dispatch", "workflow_dispatch", "", "", false, false},
		{"schedule", "schedule", "", "", false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, runID := range []int{7001, 7002} {
				ctx := map[string]any{
					"github.event_name": tc.event, "github.event.action": tc.action,
					"github.event.label.name": tc.label, "github.event.pull_request.draft": tc.draft,
					"github.event.pull_request.number": 42, "github.ref": "refs/heads/main",
					"github.run_id": runID,
				}
				identity := runID
				if tc.sharePR {
					identity = 42
				}
				want := fmt.Sprintf("package-manager-e2e-%s-%d", tc.event, identity)
				if got := renderTemplate(t, w.Concurrency.Group, ctx); got != want {
					t.Errorf("group=%q, want %q", got, want)
				}
				if got := truthy(evalTemplate(t, w.Concurrency.Cancel, ctx)); got != tc.sharePR {
					t.Errorf("cancel=%v, want %v", got, tc.sharePR)
				}
			}
		})
	}
}
