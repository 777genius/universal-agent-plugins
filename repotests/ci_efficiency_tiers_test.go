package pluginkitairepo_test

import "testing"

func TestCIEfficiencyPiNativeRunnerLabelDoesNotRequestQualification(t *testing.T) {
	w := readTierWorkflow(t, "pi-project-native.yml")
	for _, tc := range []struct {
		name, action, added string
		draft               bool
		labels              []string
		want                bool
	}{
		{"draft push with routing label", "synchronize", "", true, []string{"ci:github-hosted"}, false},
		{"routing label added to draft", "labeled", "ci:github-hosted", true, []string{"ci:github-hosted"}, false},
		{"full qualification requested", "labeled", "ci:full", true, []string{"ci:github-hosted", "ci:full"}, true},
		{"routing label does not repeat full draft", "labeled", "ci:github-hosted", true, []string{"ci:full", "ci:github-hosted"}, false},
		{"ready push keeps routed qualification", "synchronize", "", false, []string{"ci:github-hosted"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := map[string]any{
				tierCanceledContext: false, "github.event_name": "pull_request",
				"github.event.action": tc.action, "github.event.label.name": tc.added,
				"github.event.pull_request.draft": tc.draft, "github.event.pull_request.labels.*.name": tc.labels,
			}
			if got := evalTierJob(t, w, "pi-project-native", ctx); got != tc.want {
				t.Fatalf("native qualification admitted=%v, want %v", got, tc.want)
			}
		})
	}
}

// A failed or skipped matrix still needs its existing receipt verifier on a
// qualifying run. An ordinary Draft must skip both the matrix and verifier;
// otherwise always() would turn intentional non-qualification into a failure.
func TestCIEfficiencyPiAggregatesRetainFailureVerification(t *testing.T) {
	workflows := map[string]string{
		"pi-all-signed-test-only-saved.yml":      "saved-install",
		"pi-full-modern-signed-v1-test.yml":      "saved-scope",
		"pi-upstream-signed-test-only-saved.yml": "saved-install",
	}
	for name, matrix := range workflows {
		w := readTierWorkflow(t, name)
		for _, result := range []string{"success", "failure", "skipped", tierCanceledName} {
			for _, draft := range []bool{false, true} {
				t.Run(name+"/"+result+map[bool]string{false: "/ready", true: "/draft"}[draft], func(t *testing.T) {
					ctx := map[string]any{
						tierCanceledContext: false, "github.event_name": "pull_request",
						"github.event.action": "synchronize", "github.event.label.name": nil,
						"github.event.pull_request.draft": draft, "github.event.pull_request.labels.*.name": []string(nil),
						"needs." + matrix + ".result": result,
					}
					if got := evalTierJob(t, w, "aggregate", ctx); got != !draft {
						t.Fatalf("aggregate admitted=%v after %s, draft=%v", got, result, draft)
					}
				})
			}
		}
	}
}
