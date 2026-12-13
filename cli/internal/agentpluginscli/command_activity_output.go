package agentpluginscli

import (
	"sync"

	"github.com/spf13/cobra"
)

// A terminal shares stdout and stderr. Any ordinary output must take the cursor
// back from activity before writing; clearing it afterwards would erase text.
func stopCommandActivityOnWrite(cmd *cobra.Command, stop func()) func() {
	output, diagnostics := cmd.OutOrStdout(), cmd.ErrOrStderr()
	var once sync.Once
	finish := func() {
		once.Do(func() {
			stop()
			cmd.SetOut(output)
			cmd.SetErr(diagnostics)
		})
	}
	cmd.SetOut(pluginActivityWriter{Writer: output, stop: finish})
	cmd.SetErr(pluginActivityWriter{Writer: diagnostics, stop: finish})
	return finish
}
