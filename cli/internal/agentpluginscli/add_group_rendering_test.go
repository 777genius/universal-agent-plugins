package agentpluginscli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/usecase"
	"github.com/spf13/cobra"
)

func TestSharedGroupHumanReviewIdentifiesLogicalTargets(t *testing.T) {
	for _, order := range [][]domain.ClientID{{domain.ClientCopilot, domain.ClientVSCode}, {domain.ClientVSCode, domain.ClientCopilot}} {
		t.Run(string(order[0]), func(t *testing.T) {
			first, second := fixtureClient(t, order[0]), fixtureClient(t, order[1])
			if first.ClientID == domain.ClientCopilot {
				first.ExecutablePath = "/test/bin/copilot"
			} else {
				second.ExecutablePath = "/test/bin/copilot"
			}
			f := newCLIFixture(t, []domain.DetectedClient{first, second})
			out, _, err := f.executeInput(true, "\nn\n", "add", writeCLIPlugin(t))
			if err != nil {
				t.Fatal(err)
			}
			for _, target := range []string{"copilot", "vscode"} {
				if strings.Count(out, "Target: "+target+"\n") != 1 {
					t.Fatalf("selected target missing or repeated: %s", out)
				}
			}
			if !strings.Contains(out, "Uses shared physical binding owned by ") ||
				strings.Count(out, "Authentication: not_checked") != 2 || !strings.Contains(out, "Installation not applied") {
				t.Fatal(out)
			}
			state, err := f.store.Load()
			if err != nil || len(state.Installations) != 0 {
				t.Fatalf("declined review mutated state: %+v, %v", state, err)
			}
		})
	}
}

// A foreign native identity at one target fails only that target, in plain
// words, and leaves the other selected target installed.
func TestGroupForeignIdentityFailsOnlyThatTarget(t *testing.T) {
	f := newCLIFixture(t, []domain.DetectedClient{fixtureClient(t, domain.ClientCursor), fixtureClient(t, domain.ClientKiro)})
	f.app.Lifecycle.NativeObserver = selectiveNativeObserver{foreign: domain.ClientCursor}
	stdout, _, err := f.execute(false, "add", writeCLIPlugin(t), "--target", "cursor,kiro")
	if err == nil || err.Error() != "1 of 2 client installations failed; see results above" ||
		!strings.Contains(stdout, "A requested native entry already exists and is not owned by UAP.") {
		t.Fatalf("collision error: %v\n%s", err, stdout)
	}
	state, loadErr := f.store.Load()
	if loadErr != nil || len(state.Installations) != 1 || len(state.Installations[0].Clients) != 1 {
		t.Fatalf("collision state: %+v, %v", state, loadErr)
	}
	for _, binding := range state.Installations[0].Clients {
		if binding.ClientID != string(domain.ClientKiro) {
			t.Fatalf("collision installed %s", binding.ClientID)
		}
	}
}

func TestRuntimePreparationFailureIsNotPresentedAsPreflightOrActivation(t *testing.T) {
	result := addMultiResult{Batch: true, Status: "preparation_failed", Failed: 2, Plugin: "playwright"}
	for _, format := range []string{"human", "json"} {
		t.Run(format, func(t *testing.T) {
			var out bytes.Buffer
			command := &cobra.Command{}
			command.SetOut(&out)
			if err := renderAddMultiResult(command, &options{format: format}, result, domain.PackageEnvelope{}); err != nil {
				t.Fatal(err)
			}
			body := out.String()
			if format == "human" {
				if !strings.Contains(body, "No selected client was changed: package preparation failed") ||
					strings.Contains(body, "preflight") || strings.Contains(body, "activation") {
					t.Fatalf("misleading preparation failure: %s", body)
				}
			} else if !strings.Contains(body, `"status":"preparation_failed"`) ||
				!strings.Contains(body, `"result":"failure"`) {
				t.Fatalf("structured preparation failure: %s", body)
			}
		})
	}
}

func TestManagedKernelFailureIsNotLabeledRuntimePreparation(t *testing.T) {
	if got := groupFailureStatus(usecase.GroupPhaseManagedUnchanged); got != "apply_failed" {
		t.Fatalf("managed kernel failure status = %q, want apply_failed", got)
	}
	if got := groupFailureStatus(usecase.GroupPhasePreparationFailed); got != "preparation_failed" {
		t.Fatalf("preparation status = %q, want preparation_failed", got)
	}
}

func TestBatchActivationApplySummaryAndExitCodes(t *testing.T) {
	t.Parallel()
	t.Run("human summary keeps order and hides technical phases", func(t *testing.T) {
		result := addMultiResult{
			Plugin: "demo", Version: "1.0.0", Status: string(usecase.GroupPhaseExternalPartialFailure),
			Succeeded: 3, Failed: 1, ActionRequired: 2,
			Targets: []addTargetResult{
				{Target: "codex", displayName: "OpenAI Codex", Status: string(usecase.GroupTargetExternalCompleted), Output: addResultData{Result: usecase.AddResult{
					GroupPhase: usecase.GroupTargetExternalCompleted,
					Activation: domain.ActivationOutcome{Activation: domain.ActivationActive, Authentication: domain.AuthenticationNotRequired, Verification: domain.VerificationInstalled},
				}}},
				{Target: "kiro", displayName: "Kiro", Status: string(usecase.GroupTargetExternalCompleted), NextAction: "Restart Kiro and approve the connection.", Output: addResultData{Result: usecase.AddResult{
					GroupPhase: usecase.GroupTargetExternalCompleted,
					Activation: domain.ActivationOutcome{Activation: domain.ActivationActive, Authentication: domain.AuthenticationPending, Verification: domain.VerificationInstalled},
				}}},
				{Target: "chatgpt", displayName: "ChatGPT", Status: "action_required", NextAction: "Finish ChatGPT setup."},
				{Target: "claude", displayName: "Claude Code", Status: string(usecase.GroupTargetExternalFailed), RetryCommand: "npx universal-agent-plugins add demo --target claude",
					Error:  &usecase.GroupTargetFailure{Stage: "activation", Message: "Could not update ~/.claude/config.json: permission denied."},
					Output: addResultData{Result: usecase.AddResult{GroupPhase: usecase.GroupTargetExternalFailed, Failure: &usecase.GroupTargetFailure{Stage: "activation", Message: "Could not update ~/.claude/config.json: permission denied."}}}},
			},
		}
		var out bytes.Buffer
		cmd := &cobra.Command{}
		cmd.SetOut(&out)
		if err := renderAddMultiResult(cmd, &options{format: "human"}, result, domain.PackageEnvelope{Manifest: domain.PluginManifest{Name: "demo"}}); err != nil {
			t.Fatal(err)
		}
		body := out.String()
		if !strings.Contains(body, "demo installation finished with issues") || !strings.Contains(body, "Client") || !strings.Contains(body, "Result") {
			t.Fatalf("summary header missing: %s", body)
		}
		for _, want := range []string{"OpenAI Codex", "Installed", "Kiro", "Sign-in required", "ChatGPT", "Setup required", "Claude Code", "Failed"} {
			if !strings.Contains(body, want) {
				t.Fatalf("missing %q in %s", want, body)
			}
		}
		if strings.Contains(body, "external_completed") || strings.Contains(body, "external_failed") {
			t.Fatalf("technical phases leaked: %s", body)
		}
		attention := strings.Index(body, "Needs attention")
		if attention < 0 {
			t.Fatalf("needs attention missing: %s", body)
		}
		detail := body[attention:]
		if !strings.Contains(detail, "Restart Kiro") || !strings.Contains(detail, "Finish ChatGPT setup.") ||
			!strings.Contains(detail, "permission denied") || !strings.Contains(detail, "Retry:") ||
			!strings.Contains(detail, "replacing its target selection with --target claude") {
			t.Fatalf("attention details = %s", detail)
		}
		if strings.Contains(detail, "OpenAI Codex") {
			t.Fatalf("installed target listed under needs attention: %s", detail)
		}
		codexPos := strings.Index(body, "OpenAI Codex")
		kiroPos := strings.Index(body, "Kiro")
		chatgptPos := strings.Index(body, "ChatGPT")
		claudePos := strings.Index(body, "Claude Code")
		if !(codexPos < kiroPos && kiroPos < chatgptPos && chatgptPos < claudePos) {
			t.Fatalf("client order broken: %s", body)
		}
	})
	t.Run("long failure keeps two column summary", func(t *testing.T) {
		long := strings.Repeat("permission denied while writing managed config path ", 8)
		result := addMultiResult{
			Plugin: "demo", Status: string(usecase.GroupPhaseExternalPartialFailure), Succeeded: 1, Failed: 1,
			Targets: []addTargetResult{
				{Target: "codex", displayName: "Codex", Status: string(usecase.GroupTargetExternalCompleted), Output: addResultData{Result: usecase.AddResult{
					GroupPhase: usecase.GroupTargetExternalCompleted,
					Activation: domain.ActivationOutcome{Activation: domain.ActivationActive, Authentication: domain.AuthenticationNotRequired, Verification: domain.VerificationInstalled},
				}}},
				{Target: "cursor", displayName: "Cursor", Status: string(usecase.GroupTargetExternalFailed), RetryCommand: "npx universal-agent-plugins add demo --target cursor",
					Error:  &usecase.GroupTargetFailure{Stage: "activation", Message: long},
					Output: addResultData{Result: usecase.AddResult{GroupPhase: usecase.GroupTargetExternalFailed}}},
			},
		}
		var out bytes.Buffer
		cmd := &cobra.Command{}
		cmd.SetOut(&out)
		if err := renderAddMultiResult(cmd, &options{format: "human"}, result, domain.PackageEnvelope{Manifest: domain.PluginManifest{Name: "demo"}}); err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(out.String(), "\n")
		var summaryLines []string
		for _, line := range lines {
			if strings.HasPrefix(line, "Codex") || strings.HasPrefix(line, "Cursor") || strings.HasPrefix(line, "Client") {
				summaryLines = append(summaryLines, line)
			}
		}
		if len(summaryLines) < 3 {
			t.Fatalf("summary lines = %#v body=%s", summaryLines, out.String())
		}
		for _, line := range summaryLines {
			if strings.Contains(line, "permission denied") {
				t.Fatalf("long error leaked into summary columns: %q", line)
			}
		}
	})
	t.Run("action required only keeps exit zero", func(t *testing.T) {
		fixture := newCLIFixture(t, []domain.DetectedClient{fixtureClient(t, domain.ClientCodex), fixtureClient(t, domain.ClientCursor)})
		stdout, _, err := fixture.execute(false, "add", writeCLIPlugin(t), "--target", "codex,cursor", "--format", "json")
		if err != nil {
			t.Fatal(err)
		}
		var output struct {
			Data addMultiResult `json:"data"`
		}
		if err := json.Unmarshal([]byte(stdout), &output); err != nil {
			t.Fatal(err)
		}
		if output.Data.Failed != 0 || output.Data.Succeeded != 2 {
			t.Fatalf("success counts = %+v", output.Data)
		}
	})
	t.Run("real failure exit one and continues activation", func(t *testing.T) {
		fixture := newCLIFixture(t, []domain.DetectedClient{
			fixtureClient(t, domain.ClientCodex), fixtureClient(t, domain.ClientCursor), fixtureClient(t, domain.ClientKiro),
		})
		activator := &failSecondCLIGroupActivator{}
		fixture.app.Lifecycle.Activator = activator
		stdout, _, err := fixture.execute(false, "add", writeCLIPlugin(t), "--target", "codex,cursor,kiro")
		if err == nil || !strings.Contains(err.Error(), "1 of 3 client installations failed; see results above") {
			t.Fatalf("err = %v", err)
		}
		if activator.calls != 3 {
			t.Fatalf("Activate calls = %d, want 3", activator.calls)
		}
		if !strings.Contains(stdout, "Needs attention") || !strings.Contains(stdout, "Failed") || !strings.Contains(stdout, "Installed") {
			t.Fatalf("human summary = %s", stdout)
		}
		if strings.Contains(stdout, "injected grouped activation failure") && strings.Count(stdout, "injected grouped activation failure") > 1 {
			t.Fatalf("raw failure duplicated after summary: %s", stdout)
		}
	})
	t.Run("dry-run output unchanged shape", func(t *testing.T) {
		fixture := newCLIFixture(t, []domain.DetectedClient{fixtureClient(t, domain.ClientCodex), fixtureClient(t, domain.ClientCursor)})
		stdout, _, err := fixture.execute(false, "add", writeCLIPlugin(t), "--target", "codex,cursor", "--dry-run")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(stdout, "Plugin:") || !strings.Contains(stdout, "Targets:") || !strings.Contains(stdout, "No changes made (dry run).") {
			t.Fatalf("dry-run changed: %s", stdout)
		}
		if strings.Contains(stdout, "Needs attention") || strings.Contains(stdout, "Client  Result") {
			t.Fatalf("apply summary leaked into dry-run: %s", stdout)
		}
	})
	t.Run("auth pending and not-checked stay action-required", func(t *testing.T) {
		pending := addTargetResult{Target: "kiro", displayName: "Kiro", Status: string(usecase.GroupTargetExternalCompleted), Output: addResultData{Result: usecase.AddResult{
			GroupPhase: usecase.GroupTargetExternalCompleted,
			Activation: domain.ActivationOutcome{Activation: domain.ActivationActive, Authentication: domain.AuthenticationPending, Verification: domain.VerificationInstalled},
		}}}
		unchecked := addTargetResult{Target: "codex", displayName: "Codex", Status: string(usecase.GroupTargetExternalCompleted), Output: addResultData{Result: usecase.AddResult{
			GroupPhase: usecase.GroupTargetExternalCompleted,
			Activation: domain.ActivationOutcome{Activation: domain.ActivationActive, Authentication: domain.AuthenticationNotChecked, Verification: domain.VerificationInstalled},
		}}}
		if classifyBatchPresentation(pending) != batchPresentationSignInRequired {
			t.Fatalf("pending = %s", classifyBatchPresentation(pending))
		}
		if classifyBatchPresentation(unchecked) != batchPresentationSetupRequired {
			t.Fatalf("not-checked = %s", classifyBatchPresentation(unchecked))
		}
		var counts addMultiResult
		countBatchTarget(&counts, pending)
		countBatchTarget(&counts, unchecked)
		if counts.Failed != 0 || counts.Succeeded != 2 || counts.ActionRequired != 2 {
			t.Fatalf("counts = %+v", counts)
		}
	})
	t.Run("unknown commit and persist skips omit retry", func(t *testing.T) {
		unknown := addTargetResult{Target: "cursor", displayName: "Cursor", Status: string(usecase.GroupTargetManagedUnknown), Output: addResultData{Result: usecase.AddResult{GroupPhase: usecase.GroupTargetManagedUnknown}}}
		persistSkipped := addTargetResult{Target: "kiro", displayName: "Kiro", Status: string(usecase.GroupTargetExternalNotAttempted),
			Error:  &usecase.GroupTargetFailure{Stage: "persist", Message: "processing stopped because installation state could not be saved safely"},
			Output: addResultData{Result: usecase.AddResult{GroupPhase: usecase.GroupTargetExternalNotAttempted}}}
		canceledSkipped := addTargetResult{Target: "codex", displayName: "Codex", Status: string(usecase.GroupTargetExternalNotAttempted),
			Error:  &usecase.GroupTargetFailure{Stage: "canceled", Message: "processing stopped because the operation was canceled"},
			Output: addResultData{Result: usecase.AddResult{GroupPhase: usecase.GroupTargetExternalNotAttempted}}}
		if batchRetryOffered(unknown, false) {
			t.Fatal("unknown commit must not get retry")
		}
		if batchRetryOffered(persistSkipped, false) {
			t.Fatal("persist skip must not get retry")
		}
		if !batchRetryOffered(canceledSkipped, false) {
			t.Fatal("canceled not-attempted target must retain retry advice")
		}
		result := addMultiResult{Plugin: "demo", Failed: 2, Targets: []addTargetResult{unknown, persistSkipped}}
		var out bytes.Buffer
		cmd := &cobra.Command{}
		cmd.SetOut(&out)
		if err := renderAddMultiResult(cmd, &options{format: "human"}, result, domain.PackageEnvelope{Manifest: domain.PluginManifest{Name: "demo"}}); err != nil {
			t.Fatal(err)
		}
		body := out.String()
		if !strings.Contains(body, "Needs attention") || !strings.Contains(body, "Managed commit state is unknown") || !strings.Contains(body, "doctor before retrying") || !strings.Contains(body, "Not completed") {
			t.Fatalf("body = %s", body)
		}
		if strings.Contains(body, "Retry:") {
			t.Fatalf("unsafe persist/unknown retry present: %s", body)
		}
	})
	t.Run("json failure status without failed count", func(t *testing.T) {
		result := addMultiResult{Batch: true, Status: "apply_failed", Plugin: "demo", Version: "1.0.0", Source: "direct local source"}
		var out bytes.Buffer
		cmd := &cobra.Command{}
		cmd.SetOut(&out)
		if err := renderAddMultiResult(cmd, &options{format: "json"}, result, domain.PackageEnvelope{Manifest: domain.PluginManifest{Name: "demo"}}); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), `"result":"failure"`) || strings.Contains(out.String(), `"result":"success"`) {
			t.Fatalf("json = %s", out.String())
		}
	})
	t.Run("rolled back appears under needs attention", func(t *testing.T) {
		result := addMultiResult{Plugin: "demo", Failed: 2, Targets: []addTargetResult{
			{
				Target: "cursor", displayName: "Cursor", Status: string(usecase.GroupTargetManagedRolledBack),
				Output: addResultData{Result: usecase.AddResult{GroupPhase: usecase.GroupTargetManagedRolledBack}},
			},
			{
				Target: "kiro", displayName: "Kiro", Status: string(usecase.GroupTargetManagedRolledBack),
				Output: addResultData{Result: usecase.AddResult{GroupPhase: usecase.GroupTargetManagedRolledBack}},
			},
		}}
		var out bytes.Buffer
		cmd := &cobra.Command{}
		cmd.SetOut(&out)
		if err := renderAddMultiResult(cmd, &options{format: "human"}, result, domain.PackageEnvelope{Manifest: domain.PluginManifest{Name: "demo"}}); err != nil {
			t.Fatal(err)
		}
		body := out.String()
		if !strings.Contains(body, "Rolled back") || !strings.Contains(body, "Needs attention") || !strings.Contains(body, "rolled back") {
			t.Fatalf("body = %s", body)
		}
	})
	t.Run("aggregate error excludes deferred chatgpt", func(t *testing.T) {
		result := addMultiResult{
			Succeeded: 1, Failed: 1, ActionRequired: 1,
			Targets: []addTargetResult{
				{Target: "codex", Status: string(usecase.GroupTargetExternalCompleted), Output: addResultData{Result: usecase.AddResult{GroupPhase: usecase.GroupTargetExternalCompleted}}},
				{Target: "cursor", Status: string(usecase.GroupTargetExternalFailed), Output: addResultData{Result: usecase.AddResult{GroupPhase: usecase.GroupTargetExternalFailed}}},
				{Target: "chatgpt", Status: "action_required", NextAction: "Finish ChatGPT setup."},
			},
		}
		err := batchActivationAggregateError(result)
		if err == nil || err.Error() != "1 of 2 client installations failed; see results above" {
			t.Fatalf("aggregate = %v", err)
		}
	})
	t.Run("single target failure uses apply summary", func(t *testing.T) {
		result := addMultiResult{Plugin: "demo", Failed: 1, Status: string(usecase.GroupPhaseManagedActivationFailed), Targets: []addTargetResult{{
			Target: "kiro", displayName: "Kiro", Status: string(usecase.GroupTargetExternalFailed),
			RetryCommand: "npx universal-agent-plugins add context7 --target kiro",
			Error:        &usecase.GroupTargetFailure{Stage: "activation", Message: "could not write kiro config"},
			Output:       addResultData{Result: usecase.AddResult{GroupPhase: usecase.GroupTargetExternalFailed}},
		}}}
		var out bytes.Buffer
		cmd := &cobra.Command{}
		cmd.SetOut(&out)
		if err := renderAddMultiResult(cmd, &options{format: "human"}, result, domain.PackageEnvelope{Manifest: domain.PluginManifest{Name: "demo"}}); err != nil {
			t.Fatal(err)
		}
		body := out.String()
		if strings.Contains(body, "Add: external_failed") || !strings.Contains(body, "Needs attention") || !strings.Contains(body, "could not write kiro config") || !strings.Contains(body, "Retry:") {
			t.Fatalf("single-target summary = %s", body)
		}
	})
	t.Run("chatgpt-only json is success with action_required", func(t *testing.T) {
		if batchStatusIndicatesFailure("action_required") {
			t.Fatal("action_required must not be treated as failure status")
		}
		result := map[string]any{"status": "action_required", "target": "chatgpt", "mutated": false}
		var out bytes.Buffer
		if err := writeJSONResult(&out, "add", outputResultSuccess, result); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), `"result":"success"`) || !strings.Contains(out.String(), `"status":"action_required"`) {
			t.Fatalf("json = %s", out.String())
		}
	})
	t.Run("deferred chatgpt remains visible when peers fail", func(t *testing.T) {
		result := addMultiResult{
			Plugin: "demo", Status: string(usecase.GroupPhaseManagedActivationFailed), Failed: 1, ActionRequired: 1,
			Targets: []addTargetResult{
				{Target: "kiro", displayName: "Kiro", Status: string(usecase.GroupTargetExternalFailed),
					Error:  &usecase.GroupTargetFailure{Stage: "activation", Message: "kiro failed"},
					Output: addResultData{Result: usecase.AddResult{GroupPhase: usecase.GroupTargetExternalFailed}}},
				{Target: "chatgpt", displayName: "ChatGPT", Status: "action_required", NextAction: "Finish ChatGPT setup."},
			},
		}
		var out bytes.Buffer
		cmd := &cobra.Command{}
		cmd.SetOut(&out)
		if err := renderAddMultiResult(cmd, &options{format: "human"}, result, domain.PackageEnvelope{Manifest: domain.PluginManifest{Name: "demo"}}); err != nil {
			t.Fatal(err)
		}
		body := out.String()
		if !strings.Contains(body, "ChatGPT") || !strings.Contains(body, "Setup required") || !strings.Contains(body, "Finish ChatGPT setup.") {
			t.Fatalf("missing deferred chatgpt: %s", body)
		}
	})
	t.Run("multiline failure stays under attention only", func(t *testing.T) {
		result := addMultiResult{
			Plugin: "demo", Succeeded: 1, Failed: 1,
			Targets: []addTargetResult{
				{Target: "codex", displayName: "Codex", Status: string(usecase.GroupTargetExternalCompleted), Output: addResultData{Result: usecase.AddResult{
					GroupPhase: usecase.GroupTargetExternalCompleted,
					Activation: domain.ActivationOutcome{Activation: domain.ActivationActive, Authentication: domain.AuthenticationNotRequired, Verification: domain.VerificationInstalled},
				}}},
				{Target: "cursor", displayName: "Cursor", Status: string(usecase.GroupTargetExternalFailed),
					Error:  &usecase.GroupTargetFailure{Stage: "activation", Message: "first line\nsecond line with agentplugins add resume --foo"},
					Output: addResultData{Result: usecase.AddResult{GroupPhase: usecase.GroupTargetExternalFailed}}},
			},
		}
		var out bytes.Buffer
		cmd := &cobra.Command{}
		cmd.SetOut(&out)
		if err := renderAddMultiResult(cmd, &options{format: "human"}, result, domain.PackageEnvelope{Manifest: domain.PluginManifest{Name: "demo"}}); err != nil {
			t.Fatal(err)
		}
		body := out.String()
		lines := strings.Split(body, "\n")
		for _, line := range lines {
			if strings.HasPrefix(line, "Cursor") && strings.Contains(line, "first line") {
				t.Fatalf("multiline leaked into summary row: %q", line)
			}
		}
		if !strings.Contains(body, "first line") || !strings.Contains(body, "second line") {
			t.Fatalf("attention lost multiline detail: %s", body)
		}
	})
}

func TestPreparedPluginSummaryUsesSpecificVerificationLabel(t *testing.T) {
	prepared := addTargetResult{Target: "cursor", Status: string(usecase.GroupTargetExternalCompleted), NextAction: "Reload Cursor and verify the plugin.", Output: addResultData{Result: usecase.AddResult{GroupPhase: usecase.GroupTargetExternalCompleted, Activation: domain.ActivationOutcome{Activation: domain.ActivationPrepared, Verification: domain.VerificationPackageValid, Authentication: domain.AuthenticationNotChecked}}}}
	result := addMultiResult{Plugin: "demo", Succeeded: 1, ActionRequired: 1, Targets: []addTargetResult{prepared}}
	var out bytes.Buffer
	if err := renderAddMultiApplySummary(&out, result, domain.PackageEnvelope{Manifest: domain.PluginManifest{Name: "demo"}}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Prepared") || !strings.Contains(out.String(), "Reload Cursor") || strings.Contains(out.String(), "Setup required") {
		t.Fatalf("ambiguous prepared result: %s", out.String())
	}
	if got := progressResultLabel(prepared.Output.Result); got != "prepared" {
		t.Fatalf("progress label = %q", got)
	}
}

func TestGroupSummaryOmitsTableOnlyAfterCompleteProgressBoard(t *testing.T) {
	target := addTargetResult{Target: "cursor", Status: string(usecase.GroupTargetExternalCompleted), NextAction: "Reload Cursor.", Output: addResultData{Result: usecase.AddResult{GroupPhase: usecase.GroupTargetExternalCompleted, Activation: domain.ActivationOutcome{Activation: domain.ActivationPrepared, Verification: domain.VerificationPackageValid, Authentication: domain.AuthenticationNotChecked}}}}
	result := addMultiResult{Plugin: "demo", Succeeded: 1, ActionRequired: 1, Targets: []addTargetResult{target}}
	var out bytes.Buffer
	if err := renderAddMultiApplySummary(&out, result, domain.PackageEnvelope{}, true); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "Client  Result") || !strings.Contains(out.String(), "Reload Cursor.") {
		t.Fatalf("duplicate table or missing next step: %s", out.String())
	}
	cases := []struct {
		clients []domain.DetectedClient
		rows    []addTargetResult
		want    bool
	}{
		{[]domain.DetectedClient{{ClientID: domain.ClientCursor}}, []addTargetResult{target}, true},
		{[]domain.DetectedClient{{ClientID: domain.ClientCursor}}, []addTargetResult{target, {Target: "chatgpt"}}, false},
		{[]domain.DetectedClient{{ClientID: domain.ClientCodex}}, []addTargetResult{target}, false},
	}
	for _, tc := range cases {
		if got := boardCoversAllTargets(tc.clients, tc.rows); got != tc.want {
			t.Fatalf("coverage = %v, want %v", got, tc.want)
		}
	}
}

func TestGroupBoardFinalLabelUsesAuthoritativeError(t *testing.T) {
	clients := []domain.DetectedClient{{ClientID: domain.ClientCodex}}
	row := addTargetResult{Target: "codex", Error: &usecase.GroupTargetFailure{Message: "failed"},
		Output: addResultData{Result: usecase.AddResult{GroupPhase: usecase.GroupTargetExternalCompleted,
			Activation: domain.ActivationOutcome{Activation: domain.ActivationActive, Verification: domain.VerificationInstalled, Authentication: domain.AuthenticationNotRequired}}}}
	if got := progressResultLabel(boardResults(clients, []addTargetResult{row})[0]); got != "failed" {
		t.Fatalf("board lost final error: %q", got)
	}
	if !boardCoversAllTargets(clients, []addTargetResult{row}) {
		t.Fatal("matching authoritative final result was not covered")
	}
	row = addTargetResult{Target: "codex", Status: "action_required"}
	if boardCoversAllTargets(clients, []addTargetResult{row}) {
		t.Fatal("deferred status was hidden by an incomplete board")
	}
}
