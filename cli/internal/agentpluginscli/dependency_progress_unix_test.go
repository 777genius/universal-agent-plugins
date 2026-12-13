//go:build darwin || linux

package agentpluginscli

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/sys/unix"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

func TestDependencyProgressPTYAnimatesAndJoinsBeforeDiagnostic(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	master, slave := commandActivityPTY(t)
	if err := unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Col: 100, Row: 30}); err != nil {
		t.Fatal(err)
	}
	cmd := &cobra.Command{}
	cmd.SetIn(slave)
	cmd.SetOut(slave)
	cmd.SetErr(slave)
	actions := []dependencyAction{{Alias: "playwright", ClientID: "codex", Action: environment.ActionInstall}, {Alias: "playwright", ClientID: "opencode", Action: environment.ActionInstall}}
	progress, stop := startDependencyProgress(cmd, App{Terminal: true}, &options{format: "human"}, actions)
	if progress == nil {
		t.Fatal("rich saved install did not start binding board")
	}
	t.Cleanup(stop)
	adapter := &dependencyInstaller{}
	attachDependencyProgress(adapter, progress)
	adapter.onPrepare(actions[0])
	var frames strings.Builder
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		frames.WriteString(readCommandProgressOutput(t, master))
		if strings.Contains(frames.String(), "⠋") && strings.Contains(frames.String(), "⠙") {
			break
		}
	}
	view := frames.String()
	for _, want := range []string{"Installation progress", "Codex", "OpenCode", "queued", "⠋", "⠙"} {
		if !strings.Contains(view, want) {
			t.Fatalf("missing live frame %q: %q", want, view)
		}
	}
	stop()
	select {
	case <-progress.done:
	default:
		t.Fatal("stop did not join ticker")
	}
	_, _ = slave.WriteString("Security warning\n")
	time.Sleep(150 * time.Millisecond)
	after := readCommandProgressOutput(t, master)
	if strings.Contains(after, "\x1b[") || !strings.Contains(after, "Security warning") {
		t.Fatalf("ticker retained terminal after diagnostic handoff: %q", after)
	}
	finishDependencyProgress(progress, actions, nil, nil)
	final := readCommandProgressOutput(t, master)
	if strings.Contains(final, "\x1b[") || !strings.Contains(final, "not attempted") {
		t.Fatalf("final reconciliation corrupted diagnostic or claimed success: %q", final)
	}
}

func TestDependencyProgressCommandOutputHandoff(t *testing.T) {
	for _, stream := range []string{"stdout", "stderr"} {
		t.Run(stream, func(t *testing.T) {
			t.Setenv("TERM", "xterm-256color")
			master, slave := commandActivityPTY(t)
			if err := unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Col: 100, Row: 30}); err != nil {
				t.Fatal(err)
			}
			cmd := &cobra.Command{}
			cmd.SetIn(slave)
			cmd.SetOut(slave)
			cmd.SetErr(slave)
			actions := []dependencyAction{{Alias: "playwright", ClientID: "codex", Action: environment.ActionInstall}}
			progress, stop := startDependencyProgress(cmd, App{Terminal: true}, &options{format: "human"}, actions)
			if progress == nil {
				t.Fatal("rich progress missing")
			}
			t.Cleanup(stop)
			adapter := &dependencyInstaller{}
			attachDependencyProgress(adapter, progress)
			adapter.onPrepare(actions[0])
			_ = readCommandProgressOutput(t, master)
			writer := cmd.OutOrStdout()
			if stream == "stderr" {
				writer = cmd.ErrOrStderr()
			}
			if _, err := fmt.Fprintln(writer, "Automated review: no blocking findings."); err != nil {
				t.Fatal(err)
			}
			progress.board.mu.Lock()
			paused := progress.board.suspended && !progress.board.live
			progress.board.mu.Unlock()
			if !paused {
				t.Fatal("output did not suspend painting")
			}
			time.Sleep(150 * time.Millisecond)
			view := readCommandProgressOutput(t, master)
			if strings.Contains(view, "\x1b[") || !strings.Contains(view, "Automated review: no blocking findings.") {
				t.Fatalf("output overwritten: %q", view)
			}
			adapter.onApply(actions[0])
			finishDependencyProgress(progress, actions, nil, nil)
			after := readCommandProgressOutput(t, master)
			if !strings.Contains(after, "installing") {
				t.Fatalf("explicit work boundary did not resume progress: %q", after)
			}
		})
	}
}

func TestDependencyProgressNarrowTerminalKeepsCompleteStatus(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	master, slave := commandActivityPTY(t)
	if err := unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Col: 40, Row: 12}); err != nil {
		t.Fatal(err)
	}
	cmd := &cobra.Command{}
	cmd.SetIn(slave)
	cmd.SetOut(slave)
	cmd.SetErr(slave)
	actions := []dependencyAction{{Alias: "playwright", ClientID: "codex", Action: environment.ActionInstall}, {Alias: "playwright", ClientID: "cursor", Action: environment.ActionInstall}}
	progress, stop := startDependencyProgress(cmd, App{Terminal: true}, &options{format: "human"}, actions)
	if progress == nil || !progress.board.live {
		t.Fatal("expected animated narrow-terminal board")
	}
	t.Cleanup(stop)
	progress.board.mu.Lock()
	progress.board.rows[0].bindingState = "setup required"
	progress.board.rows[0].bindingsCompleted = 1
	progress.board.redrawLocked()
	progress.board.mu.Unlock()
	view := readCommandProgressOutput(t, master)
	if !strings.Contains(view, "verify plugin") {
		t.Fatalf("status was truncated: %q", view)
	}
	if progress.board.painted != 2 {
		t.Fatalf("narrow board did not repaint in place: %q", view)
	}
}

// A narrow, crowded terminal cannot repaint the table safely. It should show
// one activity message and one final row per agent, not a history of frames.
func TestDependencyProgressCrowdedTerminalPrintsOnlyFinalRows(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	master, slave := commandActivityPTY(t)
	if err := unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Col: 40, Row: 12}); err != nil {
		t.Fatal(err)
	}
	cmd := &cobra.Command{}
	cmd.SetIn(slave)
	cmd.SetOut(slave)
	cmd.SetErr(slave)
	actions := []dependencyAction{{Alias: "demo", ClientID: "codex", Action: environment.ActionInstall}, {Alias: "demo", ClientID: "antigravity", Action: environment.ActionInstall}}
	progress, stop := startDependencyProgress(cmd, App{Terminal: true}, &options{format: "human"}, actions)
	if progress == nil || progress.board.live {
		t.Fatal("expected compact fallback")
	}
	t.Cleanup(stop)
	adapter := &dependencyInstaller{}
	attachDependencyProgress(adapter, progress)
	adapter.onPrepare(actions[0])
	adapter.onApply(actions[0])
	result := installer.Result{Outcome: installer.OutcomeCompleted, Client: completedSkillClient()}
	adapter.onResult(actions[0], result)
	adapter.onPrepare(actions[1])
	adapter.onApply(actions[1])
	adapter.onResult(actions[1], result)
	outcomes := []environment.BindingOutcome{{Binding: actions[0], Status: environment.BindingApplied, Result: &result}, {Binding: actions[1], Status: environment.BindingApplied, Result: &result}}
	finishDependencyProgress(progress, actions, outcomes, nil)
	view := readCommandProgressOutput(t, master)
	if strings.Count(view, "OpenAI Codex") != 1 || strings.Count(view, "Google Antigravity") != 1 || strings.Count(view, "Installing selected agents") != 1 || strings.Contains(view, "preparing") {
		t.Fatalf("fallback repeated progress or lost final rows: %q", view)
	}
}
