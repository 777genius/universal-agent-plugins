package agentpluginscli

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

func TestDependencyProgressUsesBindingHooksAndAuthoritativeOutcomes(t *testing.T) {
	actions := []dependencyAction{
		{Alias: "playwright", ClientID: "codex", Action: environment.ActionInstall},
		{Alias: "playwright", ClientID: "opencode", Action: environment.ActionInstall},
		{Alias: "second", ClientID: "opencode", Action: environment.ActionInstall},
	}
	var output bytes.Buffer
	board := startSkillsProgressBoard(App{Terminal: true, ErrorOutput: &output}, &options{format: "human", plain: true}, dependencyProgressActions(actions))
	progress := newDependencyProgress(board)
	t.Cleanup(progress.join)
	adapter := &dependencyInstaller{}
	attachDependencyProgress(adapter, progress)
	native := installer.Result{Outcome: installer.OutcomeCompleted, Client: completedSkillClient()}
	adapter.onPrepare(actions[0])
	if progress.board.rows[0].bindingState != "preparing" || progress.board.rows[1].bindingState != "queued" {
		t.Fatalf("lost sequential preparation/queue: %+v", progress.board.rows)
	}
	adapter.onApply(actions[0])
	if progress.board.rows[0].bindingState != "installing" {
		t.Fatalf("missing real apply phase: %+v", progress.board.rows)
	}
	adapter.onResult(actions[0], native)
	adapter.onPrepare(actions[1]) // Prepare fails before any result callback.
	cause := errors.New("native prepare refused")
	outcomes := []environment.BindingOutcome{
		{Binding: actions[0], Status: environment.BindingApplied, Result: &native},
		{Binding: actions[1], Status: environment.BindingFailed, Err: cause},
		{Binding: actions[2], Status: environment.BindingNotAttempted, Err: cause},
	}
	finishDependencyProgress(progress, actions, outcomes, cause)
	if first, second := progress.board.rows[0], progress.board.rows[1]; first.bindingState != "installed" || first.bindingsCompleted != 1 || second.bindingState != "failed" || second.bindingsCompleted != 0 || second.bindingsTotal != 2 {
		t.Fatalf("outcomes shifted or overstated: %+v", progress.board.rows)
	}
	if strings.Contains(output.String(), "\x1b[") {
		t.Fatal("plain binding renderer emitted terminal controls")
	}
}

func TestDependencyProgressFinishLeavesMissingBindingUnattempted(t *testing.T) {
	actions := []dependencyAction{{Alias: "playwright", ClientID: "codex", Action: environment.ActionInstall}, {Alias: "playwright", ClientID: "opencode", Action: environment.ActionInstall}}
	var output bytes.Buffer
	board := startSkillsProgressBoard(App{Terminal: true, ErrorOutput: &output}, &options{format: "human", plain: true}, dependencyProgressActions(actions))
	progress := newDependencyProgress(board)
	t.Cleanup(progress.join)
	adapter := &dependencyInstaller{}
	attachDependencyProgress(adapter, progress)
	adapter.onResult(actions[0], installer.Result{Outcome: installer.OutcomeCompleted, Client: completedSkillClient()})
	finishDependencyProgress(progress, actions, nil, errors.New("stale plan"))
	for _, row := range progress.board.rows {
		if row.bindingState != "not attempted" || row.bindingsCompleted != 0 {
			t.Fatalf("animation overrode authoritative missing outcome: %+v", row)
		}
	}
}

func TestDependencyProgressFallbackPreservesMachineAndPlainOutput(t *testing.T) {
	for _, mode := range []struct {
		name, format    string
		terminal, plain bool
		want            string
	}{
		{"json", "json", true, false, ""},
		{"nonterminal", "human", false, false, ""},
		{"plain", "human", true, true, "Applying changes…\n"},
	} {
		t.Run(mode.name, func(t *testing.T) {
			var output bytes.Buffer
			cmd := &cobra.Command{}
			cmd.SetOut(&output)
			cmd.SetErr(&output)
			app := App{Terminal: mode.terminal, Output: &output, ErrorOutput: &output}
			progress, stop := startDependencyProgress(cmd, app, &options{format: mode.format, plain: mode.plain}, []dependencyAction{{Alias: "one", ClientID: "codex", Action: environment.ActionInstall}})
			stop()
			if progress != nil || output.String() != mode.want {
				t.Fatalf("changed %s contract: board=%v output=%q", mode.name, progress != nil, output.String())
			}
		})
	}
}

func TestDependencyProgressDiagnosticReleasesCursorWithoutFinishingFacts(t *testing.T) {
	var output bytes.Buffer
	actions := []dependencyAction{{Alias: "one", ClientID: "codex", Action: environment.ActionInstall}}
	board := startSkillsProgressBoard(App{Terminal: true, ErrorOutput: &output}, &options{format: "human", plain: true}, dependencyProgressActions(actions))
	progress := newDependencyProgress(board)
	t.Cleanup(progress.join)
	progress.board.mu.Lock()
	progress.board.live = true
	progress.board.painted = 1
	progress.board.mu.Unlock()
	pauseDependencyProgress(progress)
	if progress.board.live || progress.board.painted != 0 || !progress.board.forcePlain || progress.board.rows[0].bindingState != "queued" {
		t.Fatalf("diagnostic changed authority or retained cursor: %+v", progress.board)
	}
	output.Reset()
	output.WriteString("Security warning\n")
	attach := &dependencyInstaller{}
	attachDependencyProgress(attach, progress)
	attach.onPrepare(actions[0])
	if !strings.HasPrefix(output.String(), "Security warning\n") || strings.Contains(output.String(), "\x1b[") {
		t.Fatalf("progress overwrote diagnostic: %q", output.String())
	}
}

func TestDependencyProgressPrepareFailureStopsFailedAgentBeforeNextPrepare(t *testing.T) {
	actions := []dependencyAction{{Alias: "playwright", ClientID: "codex", Action: environment.ActionInstall}, {Alias: "playwright", ClientID: "opencode", Action: environment.ActionInstall}}
	var output bytes.Buffer
	board := startSkillsProgressBoard(App{Terminal: true, ErrorOutput: &output}, &options{format: "human", plain: true}, dependencyProgressActions(actions))
	progress := newDependencyProgress(board)
	t.Cleanup(progress.join)
	adapter := &dependencyInstaller{}
	attachDependencyProgress(adapter, progress)
	_, firstErr := adapter.Prepare(context.Background(), actions[0])
	if !errors.Is(firstErr, installer.ErrTargetFactsUnavailable) {
		t.Fatalf("unexpected real prepare error: %v", firstErr)
	}
	secondErr := errors.New("second prepare guard")
	adapter.beforeApply = func() error {
		board.board.mu.Lock()
		defer board.board.mu.Unlock()
		first, second := board.board.rows[0], board.board.rows[1]
		if first.bindingState != "failed" || first.bindingsCompleted != 0 || second.bindingState != "preparing" {
			t.Fatalf("failed first agent still active during second preparation: %+v", board.board.rows)
		}
		return secondErr
	}
	_, err := adapter.Prepare(context.Background(), actions[1])
	if !errors.Is(err, secondErr) {
		t.Fatalf("presentation changed prepare cause: %v", err)
	}
	progress.join()
	if board.board.rows[0].bindingState != "failed" || board.board.rows[1].bindingState != "failed" {
		t.Fatalf("prepare failures did not finish rows: %+v", board.board.rows)
	}
}

func TestDependencyProgressPlainFallbackOnlyPrintsChangedRows(t *testing.T) {
	actions := []dependencyAction{{Alias: "demo", ClientID: "codex", Action: environment.ActionInstall}, {Alias: "demo", ClientID: "opencode", Action: environment.ActionInstall}}
	var output bytes.Buffer
	board := startSkillsProgressBoard(App{Terminal: true, ErrorOutput: &output}, &options{format: "human", plain: true}, dependencyProgressActions(actions))
	progress := newDependencyProgress(board)
	t.Cleanup(progress.join)
	adapter := &dependencyInstaller{}
	attachDependencyProgress(adapter, progress)
	adapter.onPrepare(actions[0])
	adapter.onApply(actions[0])
	adapter.onResult(actions[0], installer.Result{Outcome: installer.OutcomeCompleted, Client: completedSkillClient()})
	if count := strings.Count(output.String(), "OpenCode"); count != 1 {
		t.Fatalf("unchanged rows repeated %d times:\n%s", count, output.String())
	}
	if !strings.Contains(output.String(), "preparing") || !strings.Contains(output.String(), "installing") || !strings.Contains(output.String(), "installed") {
		t.Fatalf("changed statuses missing:\n%s", output.String())
	}
}
