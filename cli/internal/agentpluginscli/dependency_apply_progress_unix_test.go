//go:build darwin || linux

package agentpluginscli

import (
	"context"
	"encoding/json"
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
						t.Error("apply route did not join")
					}
				}
			}()
			select {
			case <-fixture.active:
			case err := <-done:
				joined = true
				t.Fatalf("no actual apply stage: %v\n%s", err, readCommandProgressOutput(t, master))
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			var transcript strings.Builder
			deadline := time.Now().Add(3 * time.Second)
			for time.Now().Before(deadline) {
				transcript.WriteString(readCommandProgressOutput(t, master))
				view := transcript.String()
				if strings.Contains(view, "⠋") && strings.Contains(view, "⠙") {
					break
				}
			}
			for _, want := range []string{"Cursor", "Gemini CLI", "installing", "queued", "⠋", "⠙"} {
				if !strings.Contains(transcript.String(), want) {
					t.Fatalf("route=%s missing live %q:\n%s", route, want, transcript.String())
				}
			}
			close(fixture.release)
			released = true
		waitApply:
			for {
				select {
				case err := <-done:
					joined = true
					if err != nil {
						t.Fatalf("apply failed: %v\n%s", err, transcript.String())
					}
					break waitApply
				default:
					transcript.WriteString(readCommandProgressOutput(t, master))
				}
				if ctx.Err() != nil {
					t.Fatal(ctx.Err())
				}
			}
			transcript.WriteString(readCommandProgressOutput(t, master))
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
