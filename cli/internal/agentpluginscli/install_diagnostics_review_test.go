package agentpluginscli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

func TestFailedNativeSuccessStatusIsNormalizedWithOrWithoutSavedLog(t *testing.T) {
	for _, nativeStatus := range []installer.Outcome{installer.OutcomeCompleted, installer.OutcomeUnchanged} {
		for _, saved := range []bool{false, true} {
			name := string(nativeStatus) + "/disabled-log"
			if saved {
				name = string(nativeStatus) + "/saved-log"
			}
			t.Run(name, func(t *testing.T) {
				failed := installer.Result{Outcome: nativeStatus, Reason: "original native reason", ManualActions: []string{"original native instruction"}}
				healthy := installer.Result{Outcome: nativeStatus, Reason: "healthy native reason", ManualActions: []string{"healthy native instruction"}}
				nativeBefore, err := json.Marshal([]installer.Result{failed, healthy})
				if err != nil {
					t.Fatal(err)
				}
				cause := fmt.Errorf("original private runner explanation: %w", context.Canceled)
				outcomes := []environment.BindingOutcome{
					{Binding: dependencyAction{Alias: "failed", ClientID: "codex"}, Status: environment.BindingFailed, Result: &failed, Err: cause},
					{Binding: dependencyAction{Alias: "healthy", ClientID: "claude"}, Status: environment.BindingApplied, Result: &healthy},
				}
				app := App{}
				if saved {
					app.InstallLogDir = t.TempDir()
				}
				opts := &options{format: "human"}
				outcome := app.finishInstall(opts, "install", outcomeAgentItems(outcomes))
				if saved {
					assertNormalizedFailureLog(t, outcome.LogFile, cause.Error()+"\n"+failed.Reason+"\nManual: "+failed.ManualActions[0], string(nativeStatus))
				}
				rows := dependencyBindingResultOutput(outcomes)
				before, _ := json.Marshal(rows)
				displayed := dependencyHumanResult(opts, rows[0])
				if displayed.Outcome != "failed" {
					t.Fatalf("log availability promoted failed binding to native success: %+v", displayed)
				}
				summary, _, _ := applyFailureWording(failureCanceled)
				if displayed.Reason != summary || len(displayed.ManualActions) != 0 || len(displayed.NextActions) != 0 {
					t.Fatalf("log availability changed the safe classified human explanation: %+v", displayed)
				}
				if rows[0].Reason != failed.Reason || !reflect.DeepEqual(rows[0].ManualActions, failed.ManualActions) {
					t.Fatal("native JSON projection lost the original reason or instructions")
				}
				if !reflect.DeepEqual(dependencyHumanResult(opts, rows[1]), rows[1]) {
					t.Fatal("failed peer changed an authoritative healthy row")
				}
				after, _ := json.Marshal(rows)
				nativeAfter, err := json.Marshal([]installer.Result{failed, healthy})
				if err != nil {
					t.Fatal(err)
				}
				if string(before) != string(after) || string(nativeBefore) != string(nativeAfter) {
					t.Fatal("human status correction changed original native/JSON facts")
				}
			})
		}
	}
}

func assertNormalizedFailureLog(t *testing.T, path, detail, healthyStatus string) {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("fixture did not save the real technical record: %v", err)
	}
	defer func() { _ = file.Close() }()
	decoder := json.NewDecoder(file)
	var header, failed, healthy map[string]any
	for _, record := range []*map[string]any{&header, &failed, &healthy} {
		if err := decoder.Decode(record); err != nil {
			t.Fatalf("invalid saved JSONL: %v", err)
		}
	}
	if header["type"] != "run" || header["command"] != "install" || failed["type"] != "binding" ||
		failed["alias"] != "failed" || failed["client"] != "codex" || failed["status"] != "failed" ||
		failed["code"] != string(failureCanceled) || failed["detail"] != detail {
		t.Fatalf("saved JSONL lost binding identity, failure classification or private cause: %v %v", header, failed)
	}
	if healthy["alias"] != "healthy" || healthy["client"] != "claude" || healthy["status"] != healthyStatus || healthy["code"] != nil || healthy["detail"] != nil {
		t.Fatalf("healthy peer borrowed failed binding detail: %v", healthy)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		t.Fatalf("unexpected saved JSONL record: %v %v", extra, err)
	}
}

func TestBindingFailureLogRetainsSanitizedNativeInstructions(t *testing.T) {
	cause := fmt.Errorf("private runner explanation: %w", context.Canceled)
	native := installer.Result{Outcome: installer.OutcomeIncomplete, Reason: "distinct private native explanation",
		ManualActions: []string{"perform private native step", "Authorization: Bearer sensitive-manual-value-987"},
		NextActions: []installer.NextAction{
			{Kind: "authenticate", Reason: "distinct private next-action explanation"},
			{Kind: "configure", Reason: "token=sensitive-next-value-123"},
			{Kind: "inspect-only"}, {Reason: "reason-only private action"}, {},
		}}
	outcomes := []environment.BindingOutcome{{Binding: dependencyAction{Alias: "demo", ClientID: "codex"}, Status: environment.BindingFailed, Result: &native, Err: cause}}
	opts := &options{format: "human"}
	outcome := (App{InstallLogDir: t.TempDir()}).finishInstall(opts, "install", outcomeAgentItems(outcomes))
	log, err := os.ReadFile(outcome.LogFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{cause.Error(), native.Reason, "Manual: perform private native step",
		"Next: authenticate: distinct private next-action explanation", "Next: configure: token=***", "Next: inspect-only", "Next: reason-only private action"} {
		if !strings.Contains(string(log), want) {
			t.Fatalf("saved technical detail lost %q: %s", want, log)
		}
	}
	if strings.Count(string(log), "Next: ") != 4 {
		t.Fatalf("empty next action became a diagnostic instruction: %s", log)
	}
	if strings.Contains(string(log), "sensitive-manual-value-987") || strings.Contains(string(log), "sensitive-next-value-123") || !strings.Contains(string(log), "***") {
		t.Fatalf("native instructions bypassed existing log sanitization: %s", log)
	}
	row := dependencyBindingResultOutput(outcomes)[0]
	before, _ := json.Marshal(row)
	human, _ := json.Marshal(dependencyHumanResult(opts, row))
	for _, private := range []string{cause.Error(), native.Reason, native.ManualActions[0], "sensitive-manual-value-987",
		native.NextActions[0].Reason, "sensitive-next-value-123", "reason-only private action"} {
		if strings.Contains(string(human), private) {
			t.Fatalf("private native detail reached human projection: %s", human)
		}
	}
	after, _ := json.Marshal(row)
	if string(before) != string(after) || !strings.Contains(string(after), "sensitive-manual-value-987") ||
		!strings.Contains(string(after), native.NextActions[0].Reason) || !strings.Contains(string(after), "sensitive-next-value-123") {
		t.Fatal("human/log sanitization changed the original native JSON")
	}
}

func TestUnknownObservedBindingStatusDoesNotBorrowNativeSuccess(t *testing.T) {
	native := installer.Result{Outcome: installer.OutcomeCompleted, Reason: "private unknown result", ManualActions: []string{"private unknown instruction"}}
	outcomes := []environment.BindingOutcome{{Binding: dependencyAction{Alias: "unknown", ClientID: "codex"}, Result: &native}}
	opts := &options{format: "human"}
	(App{}).finishInstall(opts, "install", outcomeAgentItems(outcomes))
	if !opts.installResult.Agents[0].Failed() || len(opts.installResult.Agents[0].Succeeded) != 0 {
		t.Fatal("unknown binding status became successful in the agent report")
	}
	observed := dependencyBindingResultOutput(outcomes)[0]
	if displayed := dependencyHumanResult(opts, observed); displayed.Outcome != "failed" || len(displayed.ManualActions) != 0 || displayed.Reason == native.Reason {
		t.Fatalf("unknown observed binding was treated as unattributed success: %+v", displayed)
	}
	// A legacy/native-only result carries no binding authority. An unrelated
	// unknown report cannot manufacture authority over that healthy native row.
	unattributed := dependencyResultOutput([]installer.Result{native})[0]
	if displayed := dependencyHumanResult(opts, unattributed); !reflect.DeepEqual(displayed, unattributed) {
		t.Fatal("legacy identity fallback inferred failure without a matching binding")
	}
}
