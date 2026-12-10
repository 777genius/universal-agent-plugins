//go:build darwin || linux

package agentpluginscli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

type directApplyProgressFixture struct {
	cli     cliFixture
	clients []domain.DetectedClient
	args    []string
	active  chan struct{}
	release chan struct{}
}

// Reuse the cached package and production installer/profile transaction. Vendor
// execution and source transport are absent; no user profile is opened.
func newDirectApplyProgressFixture(t *testing.T, route string, blocked bool) directApplyProgressFixture {
	t.Helper()
	clients := []domain.DetectedClient{fixtureClient(t, domain.ClientCursor), fixtureClient(t, domain.ClientGemini)}
	armed := false
	active, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	fixture, _ := newDependencyHarness(t, "", clients, installer.Config{Progress: func(event installer.ProgressEvent) {
		if armed && blocked && event.Phase == installer.ProgressStage {
			once.Do(func() { close(active); <-release })
		}
	}})
	pin := seedDependencyTimeoutPackage(t, fixture)
	pin.Targets = []string{"cursor", "gemini"}
	locked := writeDependencyCheckAgreement(t, fixture, []environment.LockedPackage{pin}, "demo")
	manifest, lock := fixture.app.dependencyPaths()
	dependencyWrite(t, manifest, strings.Replace(dependencyRead(t, manifest), "codex =", "cursor =", 1)+"gemini = [\"demo\"]\n")
	requirements, err := readDependencyManifest(manifest)
	if err != nil {
		t.Fatal(err)
	}
	locked.ManifestDigest, err = environment.ManifestDigest(requirements)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeDependencyLock(lock, locked); err != nil {
		t.Fatal(err)
	}
	fixture.app.SourceAcquirer, fixture.app.DirectoryClient = dependencyCheckForbiddenEffects{}, dependencyCheckForbiddenEffects{}
	var args []string
	if route == "import" {
		exchange := t.TempDir()
		transferPair(t, exchange, dependencyRead(t, manifest), dependencyRead(t, lock))
		if err := os.Remove(manifest); err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(lock); err != nil {
			t.Fatal(err)
		}
		args = []string{"deps", "import", exchange, "--install", "--yes"}
	} else {
		if out, stderr, err := fixture.execute(false, "install", "--scope", "user", "--yes", "--format", "json"); err != nil {
			t.Fatalf("initial cached install: %v\n%s\n%s", err, out, stderr)
		}
		state, err := fixture.store.Load()
		if err != nil || len(state.Installations) != 1 {
			t.Fatalf("initial installation: %v %+v", err, state)
		}
		for _, binding := range state.Installations[0].Clients {
			if err := os.RemoveAll(binding.TargetLocator); err != nil {
				t.Fatal(err)
			}
		}
		if route == "repair" {
			args = []string{"repair", state.Installations[0].InstallationID, "--target", "cursor,gemini", "--scope", "user"}
		} else {
			args = []string{"install", "--scope", "user", "--yes"}
		}
	}
	armed = true
	return directApplyProgressFixture{cli: fixture, clients: clients, args: args, active: active, release: release}
}

func TestDirectDependencyApplyRoutesShowLiveAgentProgressPTY(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	for _, route := range []string{"repair", "drift-install", "import"} {
		t.Run(route, func(t *testing.T) {
			fixture := newDirectApplyProgressFixture(t, route, true)
			master, slave := commandActivityPTY(t)
			if err := unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Col: 100, Row: 30}); err != nil {
				t.Fatal(err)
			}
			app := fixture.cli.app
			app.Terminal, app.Input, app.Output, app.ErrorOutput = true, slave, slave, slave
			command := NewRoot(app)
			args := slices.Clone(fixture.args)
			args = append(args, "--no-color")
			command.SetArgs(args)
			leaf, _, err := command.Find(args)
			if err != nil {
				t.Fatal(err)
			}
			outputBefore, diagnosticsBefore := leaf.OutOrStdout(), leaf.ErrOrStderr()
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			transcript := startDirectApplyPTYDrain(t, master)
			done := make(chan error, 1)
			go func() { done <- command.ExecuteContext(ctx) }()
			joined, released := false, false
			defer func() {
				if !released {
					close(fixture.release)
				}
				cancel()
				if !joined {
					select {
					case <-done:
					case <-time.After(2 * time.Second):
						t.Errorf("apply route did not join:\n%s", transcript.snapshot())
					}
				}
			}()
			select {
			case <-fixture.active:
			case err := <-done:
				joined = true
				t.Fatalf("no actual apply stage: %v\n%s", err, transcript.snapshot())
			case <-ctx.Done():
				t.Fatalf("before actual apply stage: %v\n%s", ctx.Err(), transcript.snapshot())
			}
			// Require new live frames while the real SDK stage is blocked, not
			// frames that happened to be emitted during earlier preparation.
			start := len(transcript.snapshot())
			wants := []string{"Cursor", "Gemini CLI", "installing", "queued", "⠋", "⠙"}
			deadline := time.Now().Add(3 * time.Second)
			for time.Now().Before(deadline) && ctx.Err() == nil {
				view := transcript.snapshot()[start:]
				if !slices.ContainsFunc(wants, func(want string) bool { return !strings.Contains(view, want) }) {
					break
				}
				time.Sleep(20 * time.Millisecond)
			}
			view := transcript.snapshot()[start:]
			for _, want := range wants {
				if !strings.Contains(view, want) {
					t.Fatalf("route=%s missing live %q:\n%s", route, want, transcript.snapshot())
				}
			}
			close(fixture.release)
			released = true
			select {
			case err := <-done:
				joined = true
				if err != nil {
					t.Fatalf("apply failed: %v\n%s", err, transcript.snapshot())
				}
			case <-ctx.Done():
				t.Fatalf("after actual apply stage: %v\n%s", ctx.Err(), transcript.snapshot())
			}
			if leaf.OutOrStdout() != outputBefore || leaf.ErrOrStderr() != diagnosticsBefore {
				t.Fatal("apply did not restore exact command streams")
			}

			state, err := fixture.cli.store.Load()
			if err != nil || len(state.EnvironmentReceipts) != 2 {
				t.Fatalf("actual bindings missing: %v %+v", err, state)
			}
			for _, installation := range state.Installations {
				for _, binding := range installation.Clients {
					if _, err := os.Stat(binding.TargetLocator); err != nil {
						t.Fatalf("owned projection not restored: %v", err)
					}
				}
			}
			for _, client := range fixture.clients {
				if len(savedJourneyTree(t, client.ConfigRoot)) == 0 {
					t.Fatalf("native config absent for %s", client.ClientID)
				}
			}
		})
	}
}

// The master must be read even before the installer reaches ProgressStage:
// terminal diagnostics and frames can fill a PTY buffer and block the slave.
// Keep one reader alive through release, cancellation and command join.
type directApplyPTYTranscript struct {
	mu   sync.Mutex
	view strings.Builder
}

func (transcript *directApplyPTYTranscript) snapshot() string {
	transcript.mu.Lock()
	defer transcript.mu.Unlock()
	return strings.Clone(transcript.view.String())
}

func startDirectApplyPTYDrain(t *testing.T, master *os.File) *directApplyPTYTranscript {
	t.Helper()
	transcript := &directApplyPTYTranscript{}
	stop := make(chan struct{})
	done := make(chan error, 1)
	fd := int(master.Fd())
	go func() { done <- transcript.drain(fd, stop) }()
	t.Cleanup(func() {
		close(stop)
		if err := <-done; err != nil {
			t.Errorf("read apply PTY: %v", err)
		}
	})
	return transcript
}

func (transcript *directApplyPTYTranscript) drain(fd int, stop <-chan struct{}) error {
	fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
	var buffer [4096]byte
	for {
		select {
		case <-stop:
			return nil
		default:
		}
		n, err := unix.Poll(fds, 20)
		if errors.Is(err, unix.EINTR) {
			continue
		}
		if err != nil {
			return err
		}
		if n == 0 {
			continue
		}
		if fds[0].Revents&unix.POLLIN == 0 {
			return fmt.Errorf("unexpected PTY poll events: %d", fds[0].Revents)
		}
		n, err = unix.Read(fd, buffer[:])
		if errors.Is(err, unix.EINTR) || errors.Is(err, unix.EAGAIN) {
			continue
		}
		if err != nil {
			return err
		}
		if n == 0 {
			return errors.New("unexpected PTY EOF")
		}
		transcript.mu.Lock()
		_, _ = transcript.view.Write(buffer[:n])
		transcript.mu.Unlock()
	}
}

func TestDirectApplyPTYDrainsBeforeWorkStage(t *testing.T) {
	master, slave := commandActivityPTY(t)
	transcript := startDirectApplyPTYDrain(t, master)
	// Far more than a normal PTY buffer. No stage may be reached until the
	// synchronous diagnostic write finishes; assert every byte was captured.
	line := "fixture pre-stage diagnostic"
	output := strings.Repeat(line+"\n", 4096)
	want := strings.Repeat(line+"\r\n", 4096)
	done := make(chan error, 1)
	go func() {
		_, err := slave.WriteString(output)
		done <- err
	}()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal("pre-stage diagnostic writer blocked")
	}
	for ctx.Err() == nil {
		if transcript.snapshot() == want {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("incomplete pre-stage transcript: %d bytes", len(transcript.snapshot()))
}

func TestDirectDependencyApplyRoutesKeepJSONAndPlainOutput(t *testing.T) {
	for _, route := range []string{"repair", "drift-install", "import"} {
		for _, format := range []string{"json", "human"} {
			t.Run(route+"/"+format, func(t *testing.T) {
				fixture := newDirectApplyProgressFixture(t, route, false)
				args := append(append([]string{}, fixture.args...), "--format", format, "--plain")
				out, stderr, err := fixture.cli.execute(false, args...)
				if err != nil {
					t.Fatalf("route: %v\n%s\n%s", err, out, stderr)
				}
				if strings.Contains(out+stderr, "\x1b[") {
					t.Fatal("machine/plain output gained terminal controls")
				}
				if format == "json" && !json.Valid([]byte(out)) {
					t.Fatalf("JSON contract changed: %s", out)
				}
			})
		}
	}
}
