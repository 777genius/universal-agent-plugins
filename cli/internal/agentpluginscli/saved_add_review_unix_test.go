//go:build darwin || linux

package agentpluginscli

import (
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/sys/unix"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
)

func TestSavedTargetNoticeTakesTerminalFromPreparationActivity(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	master, slave := commandActivityPTY(t)
	if err := unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Col: 100, Row: 30}); err != nil {
		t.Fatal(err)
	}
	cmd := &cobra.Command{}
	cmd.SetIn(slave)
	cmd.SetOut(slave)
	cmd.SetErr(slave)
	opts := &options{format: "human"}
	stop := startCommandActivity(cmd, App{Terminal: true}, opts, "Preparing saved dependency review")
	t.Cleanup(stop)
	_ = readCommandProgressOutput(t, master)
	locked := environment.Lock{Packages: []environment.LockedPackage{{Alias: "playwright", Targets: []string{"codex", "opencode"}}}}
	if err := renderSavedTargetNotice(cmd, opts, locked, []string{"playwright"}, []string{"codex"}); err != nil {
		t.Fatal(err)
	}
	stop()
	view := readCommandProgressOutput(t, master)
	notice := savedTargetNotice(locked, []string{"playwright"}, []string{"codex"})
	if !strings.Contains(view, "\r\x1b[2K"+notice+"\r\n") {
		t.Fatalf("notice collided with spinner: %q", view)
	}
	time.Sleep(150 * time.Millisecond)
	if after := readCommandProgressOutput(t, master); after != "" {
		t.Fatalf("preparation repainted notice: %q", after)
	}
	if cmd.OutOrStdout() != slave || cmd.ErrOrStderr() != slave {
		t.Fatal("notice did not restore command streams")
	}
}
