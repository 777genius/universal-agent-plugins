package agentpluginscli

import (
	"bytes"
	"testing"

	"github.com/spf13/cobra"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
)

func TestSavedTargetActivityKeepsPlainAndMachineOutputUnchanged(t *testing.T) {
	for _, mode := range []struct {
		name, format    string
		terminal, plain bool
	}{
		{name: "plain", format: "human", terminal: true, plain: true},
		{name: "json", format: "json", terminal: true},
		{name: "nonterminal", format: "human"},
		{name: "redirected", format: "human", terminal: true},
	} {
		t.Run(mode.name, func(t *testing.T) {
			var output bytes.Buffer
			cmd := &cobra.Command{}
			cmd.SetOut(&output)
			cmd.SetErr(&output)
			original := App{Terminal: mode.terminal, Output: &output, ErrorOutput: &output}
			locked := environment.Lock{Packages: []environment.LockedPackage{{Alias: "demo", Targets: []string{"cursor", "codex"}}}}
			selected, stop := continueSavedTargetActivity(cmd, original, &options{format: mode.format, plain: mode.plain}, locked, []string{"demo"}, []string{"cursor"})
			stop()
			if output.Len() != 0 || selected.ErrorOutput != original.ErrorOutput || cmd.OutOrStdout() != &output || cmd.ErrOrStderr() != &output {
				t.Fatalf("continuation changed %s output or writers: %q", mode.name, output.String())
			}
		})
	}
}
