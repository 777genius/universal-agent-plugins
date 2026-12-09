//go:build darwin || linux

package agentpluginscli

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/sys/unix"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

type savedNoticeBlockingDetector struct {
	entered chan struct{}
	release chan struct{}
	client  domain.DetectedClient
}

func (d savedNoticeBlockingDetector) Detect(ctx context.Context) ([]domain.DetectedClient, error) {
	close(d.entered)
	select {
	case <-d.release:
		return []domain.DetectedClient{d.client}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func TestSavedTargetNoticeContinuesActivityDuringBlockedPreparation(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	for _, finish := range []string{"output", "exit"} {
		t.Run(finish, func(t *testing.T) {
			client := fixtureClient(t, domain.ClientCursor)
			fixture, _ := newDependencyHarness(t, "", []domain.DetectedClient{client}, installer.Config{})
			pin := seedDependencyTimeoutPackage(t, fixture)
			pin.Targets = []string{"codex", "cursor"}
			locked := writeDependencyCheckAgreement(t, fixture, []environment.LockedPackage{pin}, "demo")
			manifestPath, lockPath := fixture.app.dependencyPaths()
			dependencyWrite(t, manifestPath, dependencyRead(t, manifestPath)+"cursor = [\"demo\"]\n")
			requirements, err := readDependencyManifest(manifestPath)
			if err != nil {
				t.Fatal(err)
			}
			locked.ManifestDigest, err = environment.ManifestDigest(requirements)
			if err != nil {
				t.Fatal(err)
			}
			if err := writeDependencyLock(lockPath, locked); err != nil {
				t.Fatal(err)
			}
			master, slave := commandActivityPTY(t)
			if err := unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Col: 100, Row: 30}); err != nil {
				t.Fatal(err)
			}
			app := fixture.app
			app.Terminal, app.Input, app.Output, app.ErrorOutput = true, slave, slave, slave
			blocked := savedNoticeBlockingDetector{entered: make(chan struct{}), release: make(chan struct{}), client: client}
			app.Detector = blocked
			cmd := &cobra.Command{Use: "add"}
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			cmd.SetContext(ctx)
			cmd.SetIn(slave)
			cmd.SetOut(slave)
			cmd.SetErr(slave)
			snapshot, err := snapshotEnvironment(cmd, app)
			if err != nil {
				t.Fatal(err)
			}
			opts := &options{format: "human", scope: "user", dryRun: true}
			done := make(chan error, 1)
			go func() {
				done <- runSavedEnvironment(cmd, app, opts, snapshot, requirements, locked, snapshot.ManifestBytes, []string{"demo"}, nil, []string{"cursor"})
			}()
			joined := false
			defer func() {
				cancel()
				if !joined {
					select {
					case <-done:
					case <-time.After(time.Second):
						t.Error("blocked preparation did not join")
					}
				}
			}()
			select {
			case <-blocked.entered:
			case err := <-done:
				joined = true
				t.Fatalf("prepare stopped before blocked detection: %v", err)
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			notice := savedTargetNotice(locked, []string{"demo"}, []string{"cursor"})
			var view strings.Builder
			deadline := time.Now().Add(2 * time.Second)
			for time.Now().Before(deadline) {
				view.WriteString(readCommandProgressOutput(t, master))
				after := strings.SplitN(view.String(), notice+"\r\n", 2)
				if len(after) == 2 && strings.Contains(after[1], "⠋") && strings.Contains(after[1], "⠙") {
					break
				}
			}
			after := strings.SplitN(view.String(), notice+"\r\n", 2)
			if len(after) != 2 || !strings.Contains(after[1], "⠋") || !strings.Contains(after[1], "⠙") {
				t.Fatalf("notice did not precede continued preparation animation: %q", view.String())
			}
			if finish == "output" {
				if _, err := fmt.Fprintln(cmd.OutOrStdout(), "next visible output"); err != nil {
					t.Fatal(err)
				}
				output := readCommandProgressOutput(t, master)
				if !strings.Contains(output, "\r\x1b[2Knext visible output\r\n") {
					t.Fatalf("next output collided: %q", output)
				}
				time.Sleep(150 * time.Millisecond)
				if extra := readCommandProgressOutput(t, master); extra != "" {
					t.Fatalf("activity repainted after output: %q", extra)
				}
			}
			close(blocked.release)
			select {
			case err := <-done:
				joined = true
				if err != nil && !errors.Is(err, ctx.Err()) {
					t.Fatalf("prepare failed: %v", err)
				}
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			_ = readCommandProgressOutput(t, master)
			time.Sleep(150 * time.Millisecond)
			if extra := readCommandProgressOutput(t, master); extra != "" {
				t.Fatalf("activity continued after exit: %q", extra)
			}
			if cmd.OutOrStdout() != slave || cmd.ErrOrStderr() != slave {
				t.Fatal("continued activity retained command streams")
			}
		})
	}
}
