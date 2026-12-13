package agentpluginscli

import (
	"io"
	"sync"

	"github.com/spf13/cobra"

	"github.com/777genius/plugin-kit-ai/cli/internal/terminaltheme"
)

func beginDependencyApplyProgress(cmd *cobra.Command, app App, opts *options, actions []dependencyAction) (App, *dependencyProgress, func()) {
	progress, stop := startDependencyProgress(cmd, app, opts, actions)
	if progress == nil {
		return stopPluginActivityOnWrite(app, stop), nil, stop
	}
	app.Output = dependencyProgressWriter{app.output(), progress}
	app.ErrorOutput = dependencyProgressWriter{app.errorOutput(), progress}
	return app, progress, stop
}

type dependencyProgressWriter struct {
	writer   io.Writer
	progress *dependencyProgress
}

func (writer dependencyProgressWriter) UnwrapWriter() io.Writer { return writer.writer }
func (writer dependencyProgressWriter) SemanticTheme() terminaltheme.Theme {
	return terminaltheme.For(writer.writer)
}

// Keep the wrapper throughout this apply. Writes only suspend; only an explicit
// synchronous work checkpoint may resume after a diagnostic or prompt completes.
func (writer dependencyProgressWriter) Write(value []byte) (int, error) {
	progress, board := writer.progress, writer.progress.board
	board.mu.Lock()
	defer board.mu.Unlock()
	if !board.suspended && !progress.closed {
		progress.resumable = board.live
		board.live, board.suspended, board.painted = false, true, 0
	}
	n, err := writer.writer.Write(value)
	if n > 0 {
		progress.lineOpen = value[n-1] != '\n'
	}
	if err != nil || n != len(value) {
		progress.resumable = false
		board.forcePlain, board.outputFailed = true, true
	}
	return n, err
}

func (progress *dependencyProgress) commandOutput(cmd *cobra.Command) func() {
	output, diagnostics := cmd.OutOrStdout(), cmd.ErrOrStderr()
	cmd.SetOut(dependencyProgressWriter{output, progress})
	cmd.SetErr(dependencyProgressWriter{diagnostics, progress})
	var once sync.Once
	return func() {
		once.Do(func() {
			pauseDependencyProgress(progress)
			cmd.SetOut(output)
			cmd.SetErr(diagnostics)
		})
	}
}

func (progress *dependencyProgress) resume() {
	board := progress.board
	board.mu.Lock()
	defer board.mu.Unlock()
	if progress.closed || !board.suspended {
		return
	}
	columns, height := board.terminalSize()
	resized := board.resized != nil && board.resized()
	board.suspended = false
	progress.finishLineLocked()
	board.forcePlain = board.forcePlain || !progress.resumable || resized || columns != board.columns || height != board.height || !board.fits(columns, height)
	board.live = !board.forcePlain
	board.painted = 0
	board.redrawLocked()
}

// The captured board writer predates this apply's wrappers. Never write through
// command/application writers while holding the board lock.
func (progress *dependencyProgress) finishLineLocked() {
	defer func() {
		if recover() != nil {
			progress.board.live, progress.board.forcePlain, progress.board.outputFailed = false, true, true
			progress.resumable, progress.lineOpen = false, false
		}
	}() // Presentation-only line separation cannot change an installer outcome.
	if !progress.lineOpen {
		return
	}
	n, err := io.WriteString(progress.board.writer, "\n")
	if err != nil || n != 1 {
		progress.board.forcePlain, progress.board.outputFailed = true, true
	}
	progress.lineOpen = false
}
