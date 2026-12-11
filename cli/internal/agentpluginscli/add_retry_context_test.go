package agentpluginscli

import (
	"bytes"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/usecase"
)

func TestActiveRetryAdvicePreservesOriginalInvocation(t *testing.T) {
	for _, scope := range []string{"user", "project"} {
		t.Run(scope, func(t *testing.T) {
			opts := &options{format: "human", scope: scope, noSave: true, target: "codex,cursor"}
			if scope == "project" {
				opts.projectRoot = filepath.Join(t.TempDir(), "project with spaces")
			}
			failure := &usecase.GroupTargetFailure{Stage: "activation", Message: "activation failed"}
			result := addMultiResult{Batch: true, Plugin: "demo", Status: string(usecase.GroupPhaseExternalPartialFailure), Succeeded: 1, Failed: 1,
				Targets: []addTargetResult{
					{Target: "codex", Status: string(usecase.GroupTargetExternalCompleted), Output: addResultData{Result: usecase.AddResult{
						GroupPhase: usecase.GroupTargetExternalCompleted, Activation: domain.ActivationOutcome{Activation: domain.ActivationActive, Authentication: domain.AuthenticationNotRequired, Verification: domain.VerificationInstalled}}}},
					{Target: "cursor", Status: string(usecase.GroupTargetExternalFailed), Error: failure, Output: addResultData{Result: usecase.AddResult{GroupPhase: usecase.GroupTargetExternalFailed, Failure: failure}}},
				}}
			before, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			original := *opts
			var out bytes.Buffer
			cmd := &cobra.Command{}
			cmd.SetOut(&out)
			if err := renderAddMultiResult(cmd, opts, result, domain.PackageEnvelope{}); err != nil {
				t.Fatal(err)
			}
			assertOriginalCommandRetry(t, out.String(), "cursor")
			if strings.Count(out.String(), "Retry:") != 1 {
				t.Fatalf("healthy target acquired retry advice: %s", out.String())
			}
			after, err := json.Marshal(result)
			if err != nil || !bytes.Equal(before, after) || !reflect.DeepEqual(*opts, original) {
				t.Fatalf("inspecting advice changed result or invocation: err=%v", err)
			}
		})
	}
}

// The existing local-backed acquisition fixture supplies immutable remote bytes;
// the actual public command, group commit and activation boundary still run.
func TestGroupedActiveFailureOmitsRetryCommand(t *testing.T) {
	for _, format := range []string{"human", "json"} {
		t.Run(format, func(t *testing.T) {
			fixture := newCLIFixture(t, []domain.DetectedClient{fixtureClient(t, domain.ClientCodex), fixtureClient(t, domain.ClientCursor)})
			acquirer := &localBackedSourceAcquirer{delegate: fixture.app.SourceAcquirer, root: writeCLIPlugin(t)}
			fixture.app.SourceAcquirer = acquirer
			activator := &failSecondCLIGroupActivator{}
			fixture.app.Lifecycle.Activator = activator
			out, _, err := fixture.execute(false, "add", "owner/repo@"+strings.Repeat("a", 40)+"//plugins/demo", "--target", "codex,cursor", "--no-save", "--format", format)
			if err == nil || activator.calls != 2 || acquirer.directGitCalls != 1 {
				t.Fatalf("active failure not reached: acquisitions=%d calls=%d err=%v\n%s", acquirer.directGitCalls, activator.calls, err, out)
			}
			if format == "human" {
				assertOriginalCommandRetry(t, out, "cursor")
				return
			}
			var document struct {
				Data struct {
					Succeeded int                          `json:"succeeded"`
					Failed    int                          `json:"failed"`
					Targets   []map[string]json.RawMessage `json:"targets"`
				} `json:"data"`
			}
			if err := json.Unmarshal([]byte(out), &document); err != nil {
				t.Fatal(err)
			}
			if document.Data.Succeeded != 1 || document.Data.Failed != 1 || len(document.Data.Targets) != 2 {
				t.Fatalf("native group counts changed: %s", out)
			}
			for _, target := range document.Data.Targets {
				if _, exists := target["retry_command"]; exists {
					t.Fatalf("context-changing executable advice in JSON: %s", out)
				}
			}
		})
	}
}

func TestFacadeActiveFailureOmitsRetryCommand(t *testing.T) {
	loaded := loadedPackage{origin: domain.OriginModeDirect}
	loaded.envelope.Manifest.Name = "demo"
	loaded.envelope.Source.RequestedSource = "owner/repo@" + strings.Repeat("b", 40)
	cause := errors.New("activation denied")
	native := installer.Result{Mutated: true, Outcome: installer.OutcomeIncomplete, Client: installer.ClientResult{Activation: string(domain.ActivationFailed)}}
	result := facadeResultAddResult(installer.Plan{ClientID: "codex"}, native, loaded.envelope)
	result.Failure = facadeApplyFailure(native, cause)
	for _, format := range []string{"human", "json"} {
		var out bytes.Buffer
		cmd := &cobra.Command{}
		cmd.SetOut(&out)
		if err := renderInstallerFacadeAdd(cmd, &options{format: format, scope: "project", projectRoot: "/project with spaces", noSave: true}, loaded, result, true, cause); err != nil {
			t.Fatal(err)
		}
		if format == "human" {
			assertOriginalCommandRetry(t, out.String(), "codex")
		} else if strings.Contains(out.String(), `"retry_command"`) || !strings.Contains(out.String(), `"stage":"activation"`) || !strings.Contains(out.String(), `"mutated":true`) {
			t.Fatalf("facade retry omission lost native facts: %s", out.String())
		}
	}
}

func TestBatchRetryAdviceKeepsStopConditions(t *testing.T) {
	for _, tc := range []struct {
		name    string
		phase   usecase.GroupTargetPhase
		stage   string
		failure *installFailure
		dryRun  bool
		want    bool
	}{
		{name: "active failure", phase: usecase.GroupTargetExternalFailed, want: true},
		{name: "canceled not attempted", phase: usecase.GroupTargetExternalNotAttempted, stage: "canceled", want: true},
		{name: "healthy", phase: usecase.GroupTargetExternalCompleted},
		{name: "unknown managed state", phase: usecase.GroupTargetManagedUnknown},
		{name: "persistence", phase: usecase.GroupTargetExternalNotAttempted, stage: "persist"},
		{name: "cleanup", phase: usecase.GroupTargetExternalFailed, stage: "cleanup"},
		{name: "dry run", phase: usecase.GroupTargetExternalFailed, dryRun: true},
		{name: "excluded retryable", phase: usecase.GroupTargetExternalFailed, failure: &installFailure{Kind: failurePermission, Retryable: true}, want: true},
		{name: "excluded foreign", phase: usecase.GroupTargetExternalFailed, failure: &installFailure{Kind: failureForeignTarget, Retryable: true}},
		{name: "excluded unsupported", phase: usecase.GroupTargetExternalFailed, failure: &installFailure{Kind: failureTargetUnsupported}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target := addTargetResult{Target: "cursor", Error: &usecase.GroupTargetFailure{Stage: tc.stage}, failure: tc.failure, Output: addResultData{Result: usecase.AddResult{GroupPhase: tc.phase}}}
			if got := batchRetryOffered(target, tc.dryRun); got != tc.want {
				t.Fatalf("retry offered=%v want=%v", got, tc.want)
			}
			var out bytes.Buffer
			if err := renderAddMultiApplySummary(&out, addMultiResult{Plugin: "demo", Failed: 1, DryRun: tc.dryRun, Targets: []addTargetResult{target}}, domain.PackageEnvelope{}); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(out.String(), "Retry:") != tc.want {
				t.Fatalf("rendered retry disagrees with eligibility: %s", out.String())
			}
		})
	}
}

func assertOriginalCommandRetry(t *testing.T, output, target string) {
	t.Helper()
	for _, want := range []string{"Retry: rerun the original command", "replacing its target selection with --target " + target, "keep every other flag and the same working directory"} {
		if !strings.Contains(output, want) {
			t.Fatalf("missing %q: %s", want, output)
		}
	}
	if strings.Contains(output, "npx universal-agent-plugins add ") {
		t.Fatalf("context-changing reconstructed command: %s", output)
	}
}
