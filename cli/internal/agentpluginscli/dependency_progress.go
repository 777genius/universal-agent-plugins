package agentpluginscli

import (
	"fmt"
	"sync"
	"time"

	"github.com/spf13/cobra"

	"github.com/777genius/plugin-kit-ai/cli/internal/terminalprompts"
	"github.com/777genius/plugin-kit-ai/cli/internal/terminaltheme"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

type dependencyProgress struct {
	*skillsProgressBoard
	stop                        chan struct{}
	done                        chan struct{}
	once                        sync.Once
	closed, resumable, lineOpen bool
}

// Saved dependencies share the existing binding board and outcome mapping.
// Plain and machine output retain their existing command activity behavior.
func startDependencyProgress(cmd *cobra.Command, app App, opts *options, actions []dependencyAction) (*dependencyProgress, func()) {
	app.Input, app.Output, app.ErrorOutput = cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr()
	if opts.format != "human" || !app.Terminal || terminalprompts.DetectMode(app.input(), app.output(), app.errorOutput(), opts.plain) != terminalprompts.Rich {
		return nil, startCommandActivity(cmd, app, opts, "Applying changes")
	}
	var headingErr error
	if len(actions) != 0 {
		_, headingErr = fmt.Fprintln(&planWriter{writer: app.errorOutput()}, "\n"+terminaltheme.For(app.errorOutput()).Text(terminaltheme.Label, "Installation progress"))
	}
	board := startBindingProgressBoard(app, opts, dependencyProgressActions(actions), "plugin", true)
	if board == nil {
		return nil, func() {}
	}
	if headingErr != nil {
		board.board.outputFailed = true
	}
	progress := newDependencyProgress(board)
	stop := progress.commandOutput(cmd)
	return progress, stop
}

func dependencyProgressActions(actions []dependencyAction) []SkillsAction {
	result := make([]SkillsAction, 0, len(actions))
	for _, action := range actions {
		result = append(result, SkillsAction{Alias: action.Alias, ClientID: action.ClientID, Action: string(action.Action)})
	}
	return result
}

func attachDependencyProgress(adapter *dependencyInstaller, progress *dependencyProgress) {
	if progress == nil {
		return
	}
	observe := func(action environment.PreparedBinding, phase string, result installer.Result) {
		emitSkillsProgress(progress.observe, SkillsProgress{Alias: action.Alias, ClientID: action.ClientID, Action: string(action.Action), Phase: phase, Result: result})
	}
	adapter.onPrepare = func(action environment.PreparedBinding) {
		progress.resume()
		observe(action, "preparing", installer.Result{})
	}
	adapter.onPreparationWork = progress.resume
	adapter.onPrepareFailure = progress.prepareFailed
	adapter.onApply = func(action environment.PreparedBinding) {
		progress.resume()
		observe(action, "installing", installer.Result{})
	}
	adapter.onResult = func(action environment.PreparedBinding, result installer.Result) { observe(action, "finished", result) }
}

// Final cleanup joins the renderer and permanently releases cursor ownership.
func pauseDependencyProgress(progress *dependencyProgress) {
	progress.join()
	board := progress.board
	board.mu.Lock()
	defer board.mu.Unlock()
	progress.closed = true
	board.suspended = false
	board.live, board.forcePlain, board.painted = false, true, 0
	if board.stopResize != nil {
		stop := board.stopResize
		board.stopResize = nil
		stop()
	}
}

func finishDependencyProgress(progress *dependencyProgress, actions []dependencyAction, outcomes []environment.BindingOutcome, cause error) {
	if progress == nil {
		return
	}
	progress.join()
	progress.board.mu.Lock()
	progress.closed = true
	progress.finishLineLocked()
	progress.board.suspended = false
	progress.board.mu.Unlock()
	items, _ := skillsBatchItems(dependencyProgressActions(actions), outcomes, cause)
	progress.finish(SkillsBatchResult{Items: items})
}

func newDependencyProgress(board *skillsProgressBoard) *dependencyProgress {
	progress := &dependencyProgress{skillsProgressBoard: board, stop: make(chan struct{}), done: make(chan struct{})}
	go func() {
		defer close(progress.done)
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		frame := 0
		for {
			select {
			case <-progress.stop:
				return
			case <-ticker.C:
				progress.tick(frame)
				frame++
			}
		}
	}()
	return progress
}

func (progress *dependencyProgress) join() {
	progress.once.Do(func() { close(progress.stop) })
	<-progress.done
}

func (progress *dependencyProgress) tick(frame int) {
	board := progress.board
	board.mu.Lock()
	defer board.mu.Unlock()
	if !board.live {
		return
	}
	frames := []rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")
	active := false
	for i := range board.rows {
		row := &board.rows[i]
		if row.bindingState == "preparing" || row.bindingState == "installing" {
			row.activityMark = string(frames[frame%len(frames)])
			active = true
		}
	}
	if active {
		board.redrawLocked()
	}
}

// Preparation failure has no installer result. Record its actual binding outcome
// immediately so another agent cannot leave this row looking active.
func (progress *dependencyProgress) prepareFailed(action environment.PreparedBinding, cause error) {
	defer func() { _ = recover() }() // Presentation cannot change the prepare error.
	items, _ := skillsBatchItems(dependencyProgressActions([]dependencyAction{action}), []environment.BindingOutcome{{Binding: action, Status: environment.BindingFailed, Err: cause}}, cause)
	board := progress.board
	board.mu.Lock()
	defer board.mu.Unlock()
	key := skillsBindingKey(action.Alias, action.ClientID, string(action.Action))
	if _, known := progress.items[key]; !known {
		return
	}
	progress.items[key] = items[0]
	for i := range board.rows {
		if string(board.rows[i].id) == action.ClientID {
			progress.reconcileRow(&board.rows[i], false)
		}
	}
	board.redrawLocked()
}
