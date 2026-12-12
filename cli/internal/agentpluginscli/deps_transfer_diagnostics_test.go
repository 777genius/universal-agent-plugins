package agentpluginscli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environmentapp"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

func transferDiagnosticExchange(t *testing.T, fixture cliFixture) (string, string, string) {
	t.Helper()
	manifest, lock := fixture.app.dependencyPaths()
	manifestBody, lockBody := dependencyRead(t, manifest), dependencyRead(t, lock)
	exchange := t.TempDir()
	transferPair(t, exchange, manifestBody, lockBody)
	for _, path := range []string{manifest, lock} {
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	return exchange, manifestBody, lockBody
}

// The real importer publishes the exact pair and the real installer commits.
// Only the existing post-commit embedding handoff returns the controlled cause.
func TestImportCommittedFailureUsesBindingDiagnostics(t *testing.T) {
	for _, mode := range []string{"saved", "disabled", "unwritable"} {
		for _, format := range []string{"human", "json"} {
			t.Run(mode+"/"+format, func(t *testing.T) {
				private := "opaque-transfer-handoff-604117"
				cause := fmt.Errorf("%s: %w", private, installer.ErrTargetFactsUnavailable)
				fixture, runner, commits := diagnosticDependencyFixture(t, cause)
				fixture.app.InstallLogDir = diagnosticLogDirectory(t, mode)
				exchange, manifestBody, lockBody := transferDiagnosticExchange(t, fixture)
				output, stderr, err := fixture.execute(false, "deps", "import", exchange, "--install", "--yes", "--format", format, "--plain")
				var syncErr *environment.SyncError
				if !errors.Is(err, cause) || !errors.As(err, &syncErr) || *commits != 1 || runner.calls != 0 {
					t.Fatalf("handoff outcome changed: commits=%d native=%d err=%v", *commits, runner.calls, err)
				}
				if len(syncErr.Outcomes) != 1 || syncErr.Outcomes[0].Status != environment.BindingFailed || syncErr.Outcomes[0].Result == nil {
					t.Fatalf("real binding failure lost: %+v", syncErr.Outcomes)
				}
				manifest, lock := fixture.app.dependencyPaths()
				if dependencyRead(t, manifest) != manifestBody || dependencyRead(t, lock) != lockBody {
					t.Fatal("failed installation changed the saved imported pair")
				}
				state, loadErr := fixture.store.Load()
				if loadErr != nil || len(state.Installations) != 1 || len(state.EnvironmentReceipts) != 1 {
					t.Fatalf("diagnostic changed real commit: %v %+v", loadErr, state)
				}
				if format == "json" {
					assertTransferNativeJSON(t, output, syncErr.Outcomes)
				} else {
					public := output + stderr + err.Error()
					for _, want := range []string{"Install demo for OpenAI Codex: conflict", "Needs attention", "configuration or version could not be verified", "Destination agreement before transfer was invalid/incomplete:", "The imported agreement is saved.", "agentplugins install --locked", "Scope: user", "Manifest: " + manifest, "Lock: " + lock} {
						if !strings.Contains(output, want) {
							t.Fatalf("missing transfer guidance %q:\n%s", want, output)
						}
					}
					if strings.Contains(public, private) || strings.Contains(output, "run the same command again") || strings.Contains(output, "--target") {
						t.Fatalf("transfer leaked private detail or suggested publication retry:\n%s", public)
					}
					if mode != "saved" {
						assertUnavailableDiagnostic(t, public, mode)
					}
				}
				if mode == "saved" {
					logs, globErr := filepath.Glob(filepath.Join(fixture.app.InstallLogDir, "install-*.jsonl"))
					if globErr != nil || len(logs) != 1 {
						t.Fatalf("failed transfer did not record one log: %v %v", logs, globErr)
					}
					body, readErr := os.ReadFile(logs[0])
					if readErr != nil || !bytes.Contains(body, []byte(private)) || !bytes.Contains(body, []byte(`"alias":"demo"`)) {
						t.Fatalf("log omitted binding detail: %v %s", readErr, body)
					}
					if format == "human" && !strings.Contains(output, "Technical details: "+logs[0]) {
						t.Fatal("human transfer omitted saved diagnostic path")
					}
				}
			})
		}
	}
}

func assertTransferNativeJSON(t *testing.T, output string, outcomes []environment.BindingOutcome) {
	t.Helper()
	data := transferJSON(t, output)
	if string(data["outcome"]) != `"partial"` || string(data["agreement_saved"]) != "true" || len(data["destination_diagnostic"]) == 0 {
		t.Fatalf("transfer JSON lost publication/history: %s", output)
	}
	want, err := json.Marshal(dependencyResultOutput(environment.Results(outcomes)))
	if err != nil {
		t.Fatal(err)
	}
	var gotResults, wantResults any
	if err := json.Unmarshal(data["results"], &gotResults); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(want, &wantResults); err != nil || !reflect.DeepEqual(gotResults, wantResults) {
		t.Fatalf("binding presentation changed native JSON: %v\ngot=%s\nwant=%s", err, data["results"], want)
	}
	if _, exists := data["bindings"]; exists || strings.Contains(output, "Needs attention") {
		t.Fatal("transfer JSON acquired human diagnostics or a new public member")
	}
}

func TestImportFailureBeforeCoordinatorRetainsReviewedBindings(t *testing.T) {
	for _, cause := range []error{context.Canceled, fmt.Errorf("opaque-preview-promotion: %w", installer.ErrTargetFactsUnavailable)} {
		t.Run(cause.Error(), func(t *testing.T) {
			fixture, runner, commits := diagnosticDependencyFixture(t, errors.New("handoff must not run"))
			exchange, manifestBody, lockBody := transferDiagnosticExchange(t, fixture)
			fixture.app.CommitDirectoryPreview = func(DirectoryClient) error { return cause }
			output, stderr, err := fixture.execute(false, "deps", "import", exchange, "--install", "--yes", "--format", "human", "--plain")
			if !errors.Is(err, cause) || *commits != 0 || runner.calls != 0 {
				t.Fatalf("early failure reached coordinator: commits=%d native=%d err=%v", *commits, runner.calls, err)
			}
			for _, want := range []string{"Needs attention", "OpenAI Codex", "demo", "The imported agreement is saved.", "agentplugins install --locked"} {
				if !strings.Contains(output, want) {
					t.Fatalf("reviewed binding omitted %q: %s", want, output)
				}
			}
			_, final, hasFinal := strings.Cut(output, "Agreement transfer: partial")
			if !hasFinal || strings.Contains(final, "Install demo for") || strings.Contains(final, "Installation:") || strings.Contains(output+stderr+err.Error(), "opaque-preview") {
				t.Fatalf("early failure invented native output or leaked detail: %s\n%s\n%v", output, stderr, err)
			}
			manifest, lock := fixture.app.dependencyPaths()
			if dependencyRead(t, manifest) != manifestBody || dependencyRead(t, lock) != lockBody {
				t.Fatal("early failure rolled back saved imported intent")
			}
		})
	}
}

func TestTransferCompletionKeepsSparseBindingTruthAndProjectRecovery(t *testing.T) {
	cmd, output, _ := retryTestCommand(t)
	app := App{Scope: domain.ScopeProject, ProjectRoot: "/exact/project with spaces", InstallLogDir: t.TempDir()}
	opts := &options{format: "human"}
	actions := []dependencyAction{{Alias: "healthy", ClientID: "claude"}, {Alias: "failed", ClientID: "codex"}, {Alias: "unreached", ClientID: "opencode"}}
	native := installer.Result{Outcome: installer.OutcomeCompleted, Operation: installer.OpInstall, Reason: "Keep healthy guidance"}
	outcomes := []environment.BindingOutcome{
		{Binding: actions[0], Status: environment.BindingApplied, Result: &native},
		{Binding: actions[1], Status: environment.BindingFailed, Err: installer.ErrRecoveryRequired},
		{Binding: actions[2], Status: environment.BindingNotAttempted, Err: installer.ErrRecoveryRequired},
	}
	request := dependencySyncRequest{prepared: actions, intent: environmentapp.Intent{ManifestPath: "/exact/project with spaces/uap.toml", LockPath: "/exact/project with spaces/uap.lock"}}
	transfer := dependencyTransfer{output: dependencyTransferOutput{Operation: "import", Scope: "project", AgreementSaved: true, InstallRequested: true}}
	err := finishDependencyTransferInstall(cmd, app, opts, &transfer, request, outcomes, installer.ErrRecoveryRequired)
	if !errors.Is(err, installer.ErrRecoveryRequired) || len(opts.installResult.Items) != 3 || len(transfer.output.Results) != 1 {
		t.Fatalf("sparse completion lost outcome authority: %v %+v", err, opts.installResult)
	}
	for _, want := range []string{"Keep healthy guidance", "OpenAI Codex", "OpenCode", "failed", "unreached", "agentplugins deps recover", "setting --scope to the value shown below", "set --project-root to the exact root shown below", "Scope: project", "Project root: /exact/project with spaces", "Manifest: " + request.intent.ManifestPath} {
		if !strings.Contains(output.String(), want) {
			t.Fatalf("sparse completion omitted %q: %s", want, output.String())
		}
	}
	if native.Client.ClientID != "" || len(retryableAgents(opts.installResult.Agents)) != 0 || strings.Contains(output.String(), "--target") {
		t.Fatal("recovery presentation changed native truth or retry admission")
	}
	bound, _ := json.Marshal(transfer.output.Results)
	plain, _ := json.Marshal(dependencyResultOutput(environment.Results(outcomes)))
	if !bytes.Equal(bound, plain) {
		t.Fatal("sparse completion manufactured native JSON")
	}
}

func TestImportDiagnosticOutputFailurePreservesApplyCause(t *testing.T) {
	for _, short := range []bool{false, true} {
		t.Run(fmt.Sprint(short), func(t *testing.T) {
			cause := fmt.Errorf("opaque-transfer-provider: %w", installer.ErrTargetFactsUnavailable)
			fixture, runner, commits := diagnosticDependencyFixture(t, cause)
			exchange, manifestBody, lockBody := transferDiagnosticExchange(t, fixture)
			broken := &diagnosticResultWriter{fail: func(body []byte) bool { return bytes.Contains(body, []byte("Needs attention")) }, short: short, err: errors.New("opaque-transfer-writer")}
			fixture.app.Output = broken
			var stderr bytes.Buffer
			fixture.app.ErrorOutput = &stderr
			command := NewRoot(fixture.app)
			command.SetArgs([]string{"deps", "import", exchange, "--install", "--yes", "--format", "human", "--plain"})
			err := command.ExecuteContext(t.Context())
			outputCause := broken.err
			if short {
				outputCause = io.ErrShortWrite
			}
			if !errors.Is(err, cause) || !errors.Is(err, outputCause) || !errors.Is(err, errInstallOutput) || broken.failures != 1 || *commits != 1 || runner.calls != 0 {
				t.Fatalf("output failure changed apply authority: writes=%d commits=%d native=%d err=%v", broken.failures, *commits, runner.calls, err)
			}
			if strings.Contains(err.Error(), "opaque-") {
				t.Fatalf("human output failure exposed detail: %v", err)
			}
			manifest, lock := fixture.app.dependencyPaths()
			if dependencyRead(t, manifest) != manifestBody || dependencyRead(t, lock) != lockBody {
				t.Fatal("output failure changed saved agreement")
			}
		})
	}
}
