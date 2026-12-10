//go:build darwin || linux

package agentpluginscli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
	legacyports "github.com/777genius/plugin-kit-ai/install/integrationctl/ports"
	"github.com/spf13/cobra"
	"golang.org/x/sys/unix"
)

type progressBlockedRegistry struct{ entered chan struct{} }

func (r progressBlockedRegistry) Run(ctx context.Context, _ legacyports.Command) (legacyports.CommandResult, error) {
	close(r.entered)
	<-ctx.Done()
	return legacyports.CommandResult{CleanupComplete: true}, ctx.Err()
}

// Actual dependency preparation authorizes security before SDK Prepare. Review output
// must not freeze the board during the subsequent blocked native query.
func TestDependencyProgressPreparationResumesAfterSecurityReview(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	client := fixtureClient(t, domain.ClientCodex)
	client.ExecutablePath = filepath.Join(t.TempDir(), "codex")
	dependencyWrite(t, client.ExecutablePath, "explicit fixture; never executed")
	if err := os.MkdirAll(client.ConfigRoot, 0700); err != nil {
		t.Fatal(err)
	}
	runner := &progressBlockedRegistry{entered: make(chan struct{})}
	f, _ := newDependencyHarness(t, "", []domain.DetectedClient{client}, installer.Config{Runner: runner, EnableNativeObserver: true})
	pin := seedDependencyTimeoutPackage(t, f)
	pin.Targets = []string{"codex"}
	writeDependencyCheckAgreement(t, f, []environment.LockedPackage{pin}, "demo")
	master, slave := commandActivityPTY(t)
	if err := unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Col: 100, Row: 30}); err != nil {
		t.Fatal(err)
	}
	app := f.app
	app.Terminal, app.Input, app.Output, app.ErrorOutput = true, slave, slave, slave
	cmd := &cobra.Command{Use: "sync"}
	cmd.SetIn(slave)
	cmd.SetOut(slave)
	cmd.SetErr(slave)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	cmd.SetContext(ctx)
	opts := &options{format: "human", scope: "user", yes: true}
	action := dependencyAction{Alias: "demo", ClientID: "codex", Action: environment.ActionInstall, Package: &pin}
	app, progress, stop := beginDependencyApplyProgress(cmd, app, opts, []dependencyAction{action})
	defer stop()
	adapter := &dependencyInstaller{app: app, opts: opts, cmd: cmd}
	attachDependencyProgress(adapter, progress)
	adapter.onPrepare(action)
	done := make(chan error, 1)
	go func() {
		prepared, err := adapter.prepareDependencyPackage(ctx, action, installer.Request{Operation: installer.OpInstall, Scope: domain.ScopeUser, ClientID: "codex", ClientConfigRoot: client.ConfigRoot, ClientExecutable: client.ExecutablePath}, nil)
		if prepared != nil {
			_ = prepared.Close()
		}
		done <- err
	}()
	defer func() {
		cancel()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Error("apply did not join")
		}
	}()
	select {
	case <-runner.entered:
	case err := <-done:
		done <- err
		t.Fatalf("native fixture not reached: %v", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	var view strings.Builder
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		view.WriteString(readCommandProgressOutput(t, master))
		i := strings.LastIndex(view.String(), "Automated review: no blocking findings.")
		if i >= 0 && strings.Count(view.String()[i:], "preparing") >= 2 {
			return
		}
	}
	t.Fatalf("board did not animate during native work after review: %q", view.String())
}

func TestDependencyProgressPromptBoundaryAndResizeFallback(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	master, slave := commandActivityPTY(t)
	if err := unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Col: 100, Row: 30}); err != nil {
		t.Fatal(err)
	}
	cmd := &cobra.Command{}
	cmd.SetIn(slave)
	cmd.SetOut(slave)
	cmd.SetErr(slave)
	actions := []dependencyAction{{Alias: "demo", ClientID: "codex", Action: environment.ActionInstall}}
	app, progress, stop := beginDependencyApplyProgress(cmd, App{Terminal: true, Input: slave, Output: slave, ErrorOutput: slave}, &options{format: "human"}, actions)
	defer stop()
	adapter := &dependencyInstaller{}
	attachDependencyProgress(adapter, progress)
	adapter.onPrepare(actions[0])
	_ = readCommandProgressOutput(t, master)
	_, _ = fmt.Fprint(cmd.OutOrStdout(), "Review warning\nContinue? ")
	_ = readCommandProgressOutput(t, master)
	time.Sleep(150 * time.Millisecond)
	if extra := readCommandProgressOutput(t, master); extra != "" {
		t.Fatalf("painted over prompt: %q", extra)
	}
	adapter.onPreparationWork()
	view := readCommandProgressOutput(t, master)
	if !strings.HasPrefix(view, "\n") || !strings.Contains(view, "preparing") {
		t.Fatalf("did not resume below partial line: %q", view)
	}
	_, _ = fmt.Fprintln(app.ErrorOutput, "Another warning")
	_ = readCommandProgressOutput(t, master)
	if err := unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Col: 90, Row: 30}); err != nil {
		t.Fatal(err)
	}
	adapter.onApply(actions[0])
	view = readCommandProgressOutput(t, master)
	if strings.Contains(view, "\x1b[") || !strings.Contains(view, "installing") {
		t.Fatalf("resize did not retain safe plain fallback: %q", view)
	}
	stop()
	select {
	case <-progress.done:
	default:
		t.Fatal("stop did not join")
	}
	if cmd.OutOrStdout() != slave || cmd.ErrOrStderr() != slave {
		t.Fatal("writers not restored")
	}
}

func TestDependencyProgressFinalizesPartialDiagnosticWithoutResuming(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	for _, cause := range []error{context.Canceled, fmt.Errorf("prepare refused")} {
		t.Run(cause.Error(), func(t *testing.T) {
			master, slave := commandActivityPTY(t)
			if err := unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Col: 100, Row: 30}); err != nil {
				t.Fatal(err)
			}
			cmd := &cobra.Command{}
			cmd.SetIn(slave)
			cmd.SetOut(slave)
			cmd.SetErr(slave)
			actions := []dependencyAction{{Alias: "demo", ClientID: "codex", Action: environment.ActionInstall}}
			_, progress, stop := beginDependencyApplyProgress(cmd, App{Terminal: true, Input: slave, Output: slave, ErrorOutput: slave}, &options{format: "human"}, actions)
			defer stop()
			adapter := &dependencyInstaller{}
			attachDependencyProgress(adapter, progress)
			adapter.onPrepare(actions[0])
			_ = readCommandProgressOutput(t, master)
			_, _ = fmt.Fprint(cmd.OutOrStdout(), "Incomplete ")
			_, _ = fmt.Fprint(cmd.ErrOrStderr(), "diagnostic")
			_, _ = cmd.OutOrStdout().Write(nil)
			view := readCommandProgressOutput(t, master)
			if view != "Incomplete diagnostic" {
				t.Fatalf("message bytes changed: %q", view)
			}
			adapter.onPrepareFailure(actions[0], cause)
			finishDependencyProgress(progress, actions, []environment.BindingOutcome{{Binding: actions[0], Status: environment.BindingFailed, Err: cause}}, cause)
			stop()
			view = readCommandProgressOutput(t, master)
			if !strings.HasPrefix(view, "\r\n  ") || !strings.Contains(view, "Codex") || strings.Contains(view, "\x1b[") {
				t.Fatalf("final rows collided with diagnostic or resumed animation: %q", view)
			}
			time.Sleep(150 * time.Millisecond)
			if extra := readCommandProgressOutput(t, master); extra != "" {
				t.Fatalf("repaint after finalization: %q", extra)
			}
		})
	}
}
