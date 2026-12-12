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

// Failure or a skipped dependency still needs its existing receipt verifier on
// a qualifying run. Workflow cancellation must stop the verifier so an obsolete
// run cannot retain its concurrency slot while waiting for another runner.
func TestCIEfficiencyAggregatesRetainFailureVerification(t *testing.T) {
	workflows := []struct {
		name, job string
		needs     []string
	}{
		{"pi-all-signed-test-only-saved.yml", "aggregate", []string{"saved-install"}},
		{"pi-full-modern-signed-v1-test.yml", "aggregate", []string{"saved-scope"}},
		{"pi-upstream-signed-test-only-saved.yml", "aggregate", []string{"saved-install"}},
		{"kiro-no-auth-installation.yml", "acceptance", []string{"lifecycle", "native"}},
	}
	for _, workflow := range workflows {
		w := readTierWorkflow(t, workflow.name)
		for _, affected := range workflow.needs {
			for _, result := range []string{"success", "failure", "skipped", tierCanceledName} {
				for _, scenario := range []struct {
					name, event string
					draft       bool
					labels      []string
					eligible    bool
				}{
					{"ready", "pull_request", false, nil, true},
					{"draft", "pull_request", true, nil, false},
					{"full-draft", "pull_request", true, []string{"ci:full"}, true},
					{"push", "push", false, nil, true},
					{"manual", "workflow_dispatch", false, nil, true},
				} {
					for _, canceled := range []bool{false, true} {
						name := workflow.name + "/" + affected + "/" + result + "/" + scenario.name +
							map[bool]string{false: "/active", true: "/canceled"}[canceled]
						t.Run(name, func(t *testing.T) {
							ctx := map[string]any{
								tierCanceledContext: canceled, "github.event_name": scenario.event,
								"github.event.action": "synchronize", "github.event.label.name": nil,
								"github.event.pull_request.draft": scenario.draft, "github.event.pull_request.labels.*.name": scenario.labels,
							}
							for _, dependency := range workflow.needs {
								ctx["needs."+dependency+".result"] = "success"
							}
							ctx["needs."+affected+".result"] = result
							if got, want := evalTierJob(t, w, workflow.job, ctx), scenario.eligible && !canceled; got != want {
								t.Fatalf("verifier admitted=%v, want %v after %s=%s, workflow canceled=%v", got, want, affected, result, canceled)
							}
						})
					}
				}
			}
		}
	}
}
