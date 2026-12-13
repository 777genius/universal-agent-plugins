//go:build darwin || linux

package agentpluginscli

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"golang.org/x/sys/unix"
)

func TestInstallGuidanceWrapsAtTerminalWidth(t *testing.T) {
	for _, width := range []uint16{32, 48, 72, 100} {
		master, slave := commandActivityPTY(t)
		if err := unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Col: width, Row: 30}); err != nil {
			t.Fatal(err)
		}
		text := "Inspect the existing plugin in the agent. Keep using it, or remove it through its owner before retrying this installation."
		if err := writeInstallGuidance(slave, "Next: ", text); err != nil {
			t.Fatal(err)
		}
		got := strings.ReplaceAll(readCommandProgressOutput(t, master), "\r", "")
		for _, line := range strings.Split(strings.TrimSuffix(got, "\n"), "\n") {
			if ansi.StringWidth(line) >= int(width) {
				t.Fatalf("width %d: overflowing line %q", width, line)
			}
		}
		if !strings.Contains(got, "Next: Inspect") || strings.Contains(got, "exist\ning") || !strings.Contains(got, "installation.") {
			t.Fatalf("width %d: missing or broken guidance: %q", width, got)
		}
	}
}
