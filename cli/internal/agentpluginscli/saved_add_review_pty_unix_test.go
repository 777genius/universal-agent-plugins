//go:build darwin || linux

package agentpluginscli

import (
	"context"
	"errors"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"golang.org/x/sys/unix"
	"golang.org/x/term"

	"github.com/777genius/plugin-kit-ai/cli/internal/agentpluginscli/prompt"
	"github.com/777genius/plugin-kit-ai/cli/internal/terminalprompts"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/sourceacquisition"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

// Public saved add, real rich prompt/keyboard, strict snapshots/store and real
// installer effects in a disposable Cursor profile. Only remote transport and
// scanning are fixtures; no Git/vendor process or real user profile is touched.
func TestSavedAddRichReviewPTYPublicJourney(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	for _, answer := range []struct {
		name, keys                      string
		apply, cancel, queued, explicit bool
	}{
		{name: "enter-default-yes", keys: "\r", apply: true},
		{name: "right-enter-no", keys: "\x1b[C\r"},
		{name: "escape", keys: "\x1b", cancel: true},
		{name: "picker-queued-double-enter", queued: true},
		{name: "explicit-target-cards-without-prompt", explicit: true, apply: true},
	} {
		t.Run(answer.name, func(t *testing.T) {
			client := fixtureClient(t, domain.ClientCursor)
			clients := []domain.DetectedClient{client}
			if answer.queued {
				clients = append(clients, fixtureClient(t, domain.ClientGemini))
			}
			fixture, _ := newDependencyHarness(t, "", clients, installer.Config{})
			authored := writeCLIPlugin(t)
			writeCLIMCP(t, authored)
			fixture.app.SourceAcquirer = &localBackedSourceAcquirer{delegate: sourceacquisition.Acquirer{}, root: authored}
			master, slave := commandActivityPTY(t)
			if err := unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Col: 100, Row: 30}); err != nil {
				t.Fatal(err)
			}
			terminalBefore, err := term.GetState(int(slave.Fd()))
			if err != nil {
				t.Fatal(err)
			}
			stateBefore, err := fixture.store.Load()
			if err != nil {
				t.Fatal(err)
			}
			manifest, lock := fixture.app.dependencyPaths()
			app := fixture.app
			app.Terminal, app.Input, app.Output, app.ErrorOutput = true, slave, slave, slave
			app.PromptFactory = terminalprompts.New
			root := NewRoot(app)
			args := []string{"add", "github:acme/demo@" + strings.Repeat("a", 40) + "//plugin", "--no-color"}
			if answer.explicit {
				args = append(args, "--target", "cursor")
			}
			root.SetArgs(args)
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			done := make(chan error, 1)
			go func() { done <- root.ExecuteContext(ctx) }()
			joined := false
			defer func() {
				cancel()
				if !joined {
					select {
					case <-done:
					case <-time.After(3 * time.Second):
						t.Error("saved add did not join after cancellation")
					}
				}
			}()
			var transcript strings.Builder
			if answer.queued {
				for !strings.Contains(ansi.Strip(transcript.String()), "Choose targets") {
					transcript.WriteString(readCommandProgressOutput(t, master))
					select {
					case err := <-done:
						joined = true
						t.Fatalf("saved target picker stopped: %v\n%s", err, transcript.String())
					case <-ctx.Done():
						t.Fatalf("target picker did not appear: %v", ctx.Err())
					default:
					}
				}
				if _, err := io.WriteString(master, "\r\r"); err != nil {
					t.Fatal(err)
				}
			}
			var commandErr error
		reviewLoop:
			for {
				transcript.WriteString(readCommandProgressOutput(t, master))
				visible := ansi.Strip(transcript.String())
				if !answer.queued && !answer.explicit && strings.Contains(visible, "Apply this plan?") && strings.Contains(visible, "✓ Yes") && strings.Contains(visible, "No") {
					break
				}
				select {
				case err := <-done:
					joined = true
					if answer.queued || answer.explicit {
						commandErr = err
						transcript.WriteString(readCommandProgressOutput(t, master))
						break reviewLoop
					}
					t.Fatalf("saved add stopped before real rich consent: %v\n%s", err, transcript.String())
				case <-ctx.Done():
					t.Fatalf("rich consent did not appear: %v\n%s", ctx.Err(), transcript.String())
				default:
				}
			}
			visible := ansi.Strip(transcript.String())
			for _, want := range []string{"Install plan", "demo 1.0.0", "Cursor", "MCP server"} {
				if index := strings.Index(visible, want); index < 0 || (!answer.explicit && index > strings.Index(visible, "Apply this plan?")) {
					t.Fatalf("preview %q missing before consent:\n%s", want, visible)
				}
			}
			if strings.Contains(visible, "Apply these changes? [y/N]") {
				t.Fatal("saved add used legacy raw prompt")
			}
			if answer.explicit && strings.Contains(visible, "Apply this plan?") {
				t.Fatal("explicit saved add introduced another confirmation")
			}
			if !answer.explicit {
				current, err := fixture.store.Load()
				if err != nil || !reflect.DeepEqual(current, stateBefore) {
					t.Fatalf("state changed before consent: %v", err)
				}
				requireSavedReviewIntentAbsent(t, manifest, lock)
			}
			if !answer.queued && !answer.explicit {
				if _, err := io.WriteString(master, answer.keys); err != nil {
					t.Fatal(err)
				}
			}
		waitCommand:
			for !joined {
				select {
				case commandErr = <-done:
					joined = true
					break waitCommand
				default:
					transcript.WriteString(readCommandProgressOutput(t, master))
				}
				if ctx.Err() != nil {
					t.Fatalf("saved add did not finish after %s: %v\n%s", answer.name, ctx.Err(), transcript.String())
				}
			}
			if answer.cancel {
				if !errors.Is(commandErr, prompt.ErrPromptCanceled) {
					t.Fatalf("Esc did not cancel: %v\n%s", commandErr, transcript.String())
				}
			} else if commandErr != nil {
				t.Fatalf("saved add %s: %v\n%s", answer.name, commandErr, transcript.String())
			}
			after, err := fixture.store.Load()
			if err != nil {
				t.Fatal(err)
			}
			if answer.apply {
				if len(after.Installations) != 1 || len(after.EnvironmentReceipts) != 1 {
					t.Fatalf("default Enter did not publish actual binding/receipt: %+v", after)
				}
				for _, path := range []string{manifest, lock} {
					if body, err := os.ReadFile(path); err != nil || len(body) == 0 {
						t.Fatalf("accepted saved intent %s absent: %v", path, err)
					}
				}
				if len(savedJourneyTree(t, client.ConfigRoot)) == 0 {
					t.Fatal("accepted plan did not write disposable Cursor configuration")
				}
			} else {
				if !reflect.DeepEqual(after, stateBefore) {
					t.Fatal("No/Esc changed installer state")
				}
				requireSavedReviewIntentAbsent(t, manifest, lock)
				for _, selected := range clients {
					if len(savedJourneyTree(t, selected.ConfigRoot)) != 0 {
						t.Fatal("No/Esc/queued input wrote native configuration")
					}
				}
			}
			terminalAfter, err := term.GetState(int(slave.Fd()))
			if err != nil || !reflect.DeepEqual(terminalBefore, terminalAfter) {
				t.Fatalf("saved consent failed to restore terminal modes: %v", err)
			}
		})
	}
}

func requireSavedReviewIntentAbsent(t *testing.T, paths ...string) {
	t.Helper()
	for _, path := range paths {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("unaccepted saved intent exists at %s: %v", path, err)
		}
	}
}
