package agentpluginscli

import (
	"bytes"
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

// Native results may omit every ID and even be identical. The coordinator's
// binding status remains the authority; neither row position in reports nor a
// peer's failure can determine whether this particular result succeeded.
func TestObservedDependencyResultsKeepMixedBindingProvenance(t *testing.T) {
	for _, status := range []environment.BindingStatus{environment.BindingApplied, environment.BindingUnchanged} {
		for _, failedFirst := range []bool{false, true} {
			name := string(status)
			if failedFirst {
				name += "/failed-first"
			}
			t.Run(name, func(t *testing.T) {
				native := installer.Result{Outcome: installer.OutcomeCompleted, Reason: "Keep this native reason",
					NextActions:   []installer.NextAction{{Kind: "activate", Reason: "Keep this native next action"}},
					ManualActions: []string{"Keep this native manual action"}}
				healthy := environment.BindingOutcome{Binding: dependencyAction{Alias: "healthy", ClientID: "claude"}, Status: status, Result: &native}
				failed := environment.BindingOutcome{Binding: dependencyAction{Alias: "failed", ClientID: "codex"}, Status: environment.BindingFailed, Result: &native, Err: context.Canceled}
				outcomes := []environment.BindingOutcome{healthy, failed}
				if failedFirst {
					outcomes[0], outcomes[1] = outcomes[1], outcomes[0]
				}
				// A preceding binding without a Result must not shift the
				// correspondence between produced native rows and their facts.
				outcomes = append([]environment.BindingOutcome{{Binding: dependencyAction{Alias: "unreached", ClientID: "gemini"}, Status: environment.BindingNotAttempted, Err: context.Canceled}}, outcomes...)
				items := outcomeAgentItems(outcomes)
				// Reports may use a different canonical order from native results.
				items[0], items[2] = items[2], items[0]
				opts := &options{format: "human", installResult: &installOutcome{Items: items, Agents: reportByAgent(items)}}
				projected := dependencyBindingResultOutput(outcomes)
				if len(projected) != 2 {
					t.Fatalf("nil native result changed the produced row count: %+v", projected)
				}
				for index, row := range projected {
					displayed := dependencyHumanResult(opts, row)
					isHealthy := index == 0 != failedFirst
					if isHealthy {
						if !reflect.DeepEqual(displayed, row) {
							t.Fatalf("unrelated failure rewrote healthy native result with no IDs: before=%+v after=%+v", row, displayed)
						}
					} else if displayed.Outcome != "failed" || displayed.displayStatus != "failed" || displayed.needsReview || len(displayed.NextActions)+len(displayed.ManualActions) != 0 || displayed.Reason != "The installation was canceled." {
						t.Fatalf("failed binding borrowed identical completed native facts: %+v", displayed)
					}
				}
				// Private provenance must be absent from the public JSON and
				// must leave the original native value and slices unchanged.
				plainJSON, _ := json.Marshal(dependencyResultOutput(environment.Results(outcomes)))
				boundJSON, _ := json.Marshal(projected)
				if !bytes.Equal(plainJSON, boundJSON) {
					t.Fatalf("binding provenance changed public JSON:\n%s\n%s", plainJSON, boundJSON)
				}
				cmd, output, _ := retryTestCommand(t)
				if err := renderDependencyBindingResults(cmd, opts, nil, outcomes, context.Canceled); err != nil {
					t.Fatal(err)
				}
				for _, retained := range []string{"Keep this native reason", "Keep this native next action", "Keep this native manual action"} {
					if strings.Count(output.String(), retained) != 1 {
						t.Fatalf("mixed output lost healthy guidance or leaked failed guidance %q: %s", retained, output.String())
					}
				}
			})
		}
	}
}

func TestUnattributedHealthyMissingIdentityIgnoresUnrelatedFailure(t *testing.T) {
	result := dependencyResultDTO{Outcome: "completed", Reason: "Healthy result", ManualActions: []string{"Keep this action"}}
	items := []agentItem{failedItem("unrelated", "codex", context.Canceled)}
	opts := &options{installResult: &installOutcome{Agents: reportByAgent(items), Items: items}}
	if displayed := dependencyHumanResult(opts, result); !reflect.DeepEqual(displayed, result) {
		t.Fatal("another binding's failure was treated as authority over an unattributed healthy result")
	}
}

func TestObservedPrecommitFailureKeepsPackageAndAgentNames(t *testing.T) {
	native := installer.Result{InstallationID: "not-yet-committed", Operation: installer.OpInstall,
		Outcome: installer.OutcomeIncomplete, Reason: "observe native identity: context deadline exceeded"}
	outcomes := []environment.BindingOutcome{
		{Binding: dependencyAction{Alias: "playwright", ClientID: "codex"}, Status: environment.BindingFailed,
			Result: &native, Err: context.DeadlineExceeded},
		{Binding: dependencyAction{Alias: "playwright", ClientID: "opencode"}, Status: environment.BindingNotAttempted,
			Err: context.DeadlineExceeded},
	}
	items := outcomeAgentItems(outcomes)
	opts := &options{format: "human", installResult: &installOutcome{Items: items, Agents: reportByAgent(items)}}
	cmd, output, _ := retryTestCommand(t)
	if err := renderDependencyBindingResults(cmd, opts, nil, outcomes, context.DeadlineExceeded); err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		"Install playwright for OpenAI Codex: failed A step took too long and was stopped.",
		"Installation: not-yet-committed (playwright)",
	} {
		if !strings.Contains(output.String(), expected) {
			t.Fatalf("precommit failure lost its reviewed identity %q: %s", expected, output.String())
		}
	}
	if strings.Contains(output.String(), "for :") || strings.Contains(output.String(), "Install not-yet-committed") {
		t.Fatalf("precommit failure displayed missing native identity: %s", output.String())
	}
	plainJSON, _ := json.Marshal(dependencyResultOutput(environment.Results(outcomes)))
	boundJSON, _ := json.Marshal(dependencyBindingResultOutput(outcomes))
	if !bytes.Equal(plainJSON, boundJSON) || native.Client.ClientID != "" {
		t.Fatal("human binding identity rewrote public JSON or manufactured a native result")
	}
	// A saved technical log must not put the raw error back in the terminal.
	opts.installResult.LogFile = "/logs/install.jsonl"
	output.Reset()
	if err := renderDependencyBindingResults(cmd, opts, nil, outcomes, context.DeadlineExceeded); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(output.String(), "observe native identity") || !strings.Contains(output.String(), "Technical details: /logs/install.jsonl") {
		t.Fatalf("technical log and concise failure summary diverged: %s", output.String())
	}
}

func TestFailedBindingCannotKeepInstalledDisplay(t *testing.T) {
	for _, outcome := range []string{"completed", "unchanged"} {
		for _, display := range []string{"installed", "not completed"} {
			result := dependencyResultDTO{Outcome: outcome, displayStatus: display, needsReview: true,
				bindingObserved: true, bindingStatus: environment.BindingFailed, bindingFailure: describeSyncFailure(context.Canceled)}
			got := dependencyHumanResult(&options{}, result)
			if got.Outcome != "failed" || got.displayStatus != "failed" || got.needsReview {
				t.Fatalf("failed binding retained native presentation: %+v", got)
			}
		}
	}
}
