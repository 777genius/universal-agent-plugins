package agentpluginscli

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"

	"github.com/charmbracelet/x/ansi"
	"golang.org/x/term"

	"github.com/777genius/plugin-kit-ai/cli/internal/agentpluginscli/prompt"
	"github.com/777genius/plugin-kit-ai/cli/internal/terminalprompts"
	"github.com/777genius/plugin-kit-ai/cli/internal/terminaltheme"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/usecase"
)

type groupProgressStep uint8

const (
	progressQueued groupProgressStep = iota
	progressPreparing
	progressConfiguring
	progressInstalling
	progressFinished
)

type groupProgressRow struct {
	id                               domain.ClientID
	label                            string
	step                             groupProgressStep
	final                            string
	prepared, configured             bool
	bindingsTotal, bindingsCompleted int
	bindingState, bindingAlias       string
	reviewLabel                      string
	activityMark                     string
}

// groupProgressBoard owns only terminal presentation. The use case emits
// observed checkpoints and remains independent of terminal control sequences.
type groupProgressBoard struct {
	scope                 domain.InstallScope
	mu                    sync.Mutex
	writer                io.Writer
	theme                 terminaltheme.Theme
	rows                  []groupProgressRow
	lastPlain             []string
	width                 int
	painted               int
	columns, height       int
	live                  bool
	outputFailed          bool
	forcePlain            bool
	suppressPlainProgress bool
	plainNoticeShown      bool
	suspended             bool
	resized               func() bool
	stopResize            func()
}

func startGroupProgressBoard(app App, opts *options, selected []domain.DetectedClient) *groupProgressBoard {
	if opts.format != "human" || !app.Terminal || len(selected) == 0 {
		return nil
	}
	writer := app.errorOutput()
	if terminalprompts.DetectMode(app.input(), app.output(), writer, opts.plain) != terminalprompts.Rich {
		return nil
	}
	return configuredGroupProgressBoard(writer, selected, app.scope(), func(board *groupProgressBoard) {
		board.suppressPlainProgress = true
	})
}

func newGroupProgressBoard(writer io.Writer, selected []domain.DetectedClient, scopes ...domain.InstallScope) *groupProgressBoard {
	return configuredGroupProgressBoard(writer, selected, selectedScope(scopes), nil)
}

func configuredGroupProgressBoard(writer io.Writer, selected []domain.DetectedClient, scope domain.InstallScope, configure func(*groupProgressBoard)) *groupProgressBoard {
	board := &groupProgressBoard{scope: scope, writer: writer, theme: terminaltheme.For(writer)}
	for _, client := range selected {
		label := prompt.SafeText(clientDisplayName(client))
		if width := ansi.StringWidth(label); width > board.width {
			board.width = width
		}
		board.rows = append(board.rows, groupProgressRow{id: client.ClientID, label: label})
	}
	if configure != nil {
		configure(board)
	}
	board.columns, board.height = board.terminalSize()
	board.live = !board.forcePlain && board.fits(board.columns, board.height)
	if board.live {
		board.resized, board.stopResize = watchProgressResize()
	}
	board.redrawLocked()
	return board
}

func (board *groupProgressBoard) observe(event usecase.GroupProgressEvent) {
	board.mu.Lock()
	defer board.mu.Unlock()
	changed := false
	for index := range board.rows {
		row := &board.rows[index]
		if !progressRowMatches(row.id, event.ClientID, board.scope) || row.step == progressFinished {
			continue
		}
		var next groupProgressStep
		switch event.Phase {
		case usecase.GroupProgressPreparing:
			next = progressPreparing
		case usecase.GroupProgressConfiguring:
			row.prepared = true
			next = progressConfiguring
		case usecase.GroupProgressConfigured:
			row.configured = true
			next = progressInstalling
		case usecase.GroupProgressActivated:
			next = progressFinished
			row.final = progressResultLabel(event.Result)
		default:
			continue
		}
		if next > row.step {
			row.step = next
			changed = true
		}
	}
	if changed {
		board.redrawLocked()
	}
}

func (board *groupProgressBoard) finish(results []usecase.AddResult) {
	if board == nil {
		return
	}
	board.mu.Lock()
	defer board.mu.Unlock()
	for index := range board.rows {
		row := &board.rows[index]
		if index < len(results) {
			row.final = progressResultLabel(results[index])
		} else if row.step != progressFinished {
			row.final = "not completed"
		}
		row.step = progressFinished
	}
	board.suppressPlainProgress = false
	board.finishLocked()
}

func (board *groupProgressBoard) finishLocked() {
	defer func() {
		if recover() != nil {
			board.outputFailed = true // Presentation must not change an installer result.
		}
	}()
	board.redrawLocked()
	board.painted = 0
	if board.stopResize != nil {
		stop := board.stopResize
		board.stopResize = nil
		stop()
	}
	if n, err := fmt.Fprintln(board.writer); err != nil || n != 1 {
		board.outputFailed = true
	}
}

func progressResultLabel(result usecase.AddResult) string {
	kind := batchDisplayPresentation(addTargetResult{
		Status: string(result.GroupPhase), Error: result.Failure,
		Output: addResultData{Result: result},
	})
	if kind == batchPresentationSetupRequired {
		return "setup required"
	}
	return strings.ToLower(string(kind))
}

func (board *groupProgressBoard) terminalSize() (int, int) {
	if f, ok := terminaltheme.Unwrap(board.writer).(*os.File); ok {
		if width, height, err := term.GetSize(int(f.Fd())); err == nil {
			return width, height
		}
	}
	return 0, 0
}

func (board *groupProgressBoard) fits(columns, height int) bool {
	if len(board.rows) > 0 && board.rows[0].bindingsTotal > 0 {
		widest := 0
		for _, row := range board.rows {
			row.bindingsCompleted = row.bindingsTotal
			for _, state := range []string{"setup required", "sign-in required", "not completed", "not attempted", "user-attested", "rolled back"} {
				row.bindingState = state
				widest = max(widest, ansi.StringWidth(bindingProgressPipeline(terminaltheme.Theme{}, row)))
			}
		}
		return columns > 4+board.width+widest && height > len(board.rows)
	}
	// Reserve the final column to avoid autowrap, and a row for the cursor.
	// Account for the widest possible final status before the first paint.
	widest := 0
	for _, step := range []groupProgressStep{progressQueued, progressPreparing, progressConfiguring, progressInstalling} {
		row := groupProgressRow{step: step}
		widest = max(widest, ansi.StringWidth(progressPipeline(terminaltheme.Theme{}, row)))
	}
	for _, final := range []string{"installed", "prepared", "setup required", "sign-in required", "user-attested", "not completed", "rolled back", "failed"} {
		row := groupProgressRow{step: progressFinished, final: final}
		widest = max(widest, ansi.StringWidth(progressPipeline(terminaltheme.Theme{}, row)))
	}
	return columns > 4+board.width+widest && height > len(board.rows)
}

func (board *groupProgressBoard) redrawLocked() {
	if board.suspended {
		return
	}
	defer func() {
		if recover() != nil {
			board.outputFailed = true
			board.live, board.painted = false, 0
			board.lastPlain = nil
		}
	}()
	columns, height := board.terminalSize()
	resized := board.resized != nil && board.resized()
	if board.live && (resized || columns != board.columns || height != board.height || !board.fits(columns, height)) {
		// A terminal can reflow old rows on resize. Their physical positions are
		// no longer knowable; append plain progress for the rest of this board.
		board.live, board.painted = false, 0
		if n, err := io.WriteString(board.writer, "\r\n"); err != nil || n != 2 {
			board.outputFailed = true
		}
	}
	if !board.live && board.suppressPlainProgress {
		board.announcePlainProgress()
		return
	}
	frame := board.progressFrame(columns)
	if n, err := io.WriteString(board.writer, frame.String()); err != nil || n != frame.Len() {
		board.outputFailed = true
		board.live, board.painted = false, 0
		board.lastPlain = nil
		return
	}
	if board.live {
		board.painted = len(board.rows)
	}
}

func (board *groupProgressBoard) progressFrame(columns int) strings.Builder {
	var frame strings.Builder
	if board.live && board.painted > 0 {
		fmt.Fprintf(&frame, "\r\033[%dA", board.painted)
	}
	for index, row := range board.rows {
		if board.live {
			frame.WriteString("\r\033[2K")
		}
		line := board.progressRowLine(row, columns)
		if !board.live {
			if len(board.lastPlain) != len(board.rows) {
				board.lastPlain = make([]string, len(board.rows))
			}
			if board.lastPlain[index] == line {
				continue
			}
			board.lastPlain[index] = line
		}
		fmt.Fprintln(&frame, line)
	}
	if board.columns > 0 {
		frame.WriteString("\r")
	}
	return frame
}

func (board *groupProgressBoard) progressRowLine(row groupProgressRow, columns int) string {
	padding := strings.Repeat(" ", board.width-ansi.StringWidth(row.label))
	pipeline := progressPipeline(board.theme, row)
	if board.live && row.bindingsTotal > 0 && columns > 0 {
		pipeline = ansi.Truncate(pipeline, max(1, columns-5-board.width), "…")
	}
	line := fmt.Sprintf("  %s%s  %s", row.label, padding, pipeline)
	if !board.live && columns > 1 {
		parts := strings.Split(ansi.Wrap(strings.TrimPrefix(line, "  "), max(8, columns-5), " "), "\n")
		line = "  " + strings.Join(parts, "\n    ")
	}
	return line
}

func (board *groupProgressBoard) announcePlainProgress() {
	if board.plainNoticeShown {
		return
	}
	board.plainNoticeShown = true
	if _, err := fmt.Fprintln(board.writer, "  Installing selected agents…"); err != nil {
		board.outputFailed = true
	}
}

func progressPipeline(theme terminaltheme.Theme, row groupProgressRow) string {
	if row.bindingsTotal > 0 {
		return bindingProgressPipeline(theme, row)
	}
	if row.step == progressFinished {
		role, mark := terminaltheme.Warning, "! "
		switch row.final {
		case "installed":
			role, mark = terminaltheme.Success, "✓ "
		case "failed":
			role, mark = terminaltheme.Error, "× "
		}
		return theme.Text(role, mark+row.final)
	}
	labels := [3]string{"preparing", "configuring", "installing"}
	roles := [3]terminaltheme.Role{terminaltheme.Muted, terminaltheme.Muted, terminaltheme.Muted}
	switch row.step {
	case progressPreparing:
		roles[0] = terminaltheme.Label
	case progressConfiguring:
		roles[1] = terminaltheme.Label
	case progressInstalling:
		roles[2] = terminaltheme.Label
	}
	if row.prepared {
		roles[0] = terminaltheme.Success
	}
	if row.configured {
		roles[1] = terminaltheme.Success
	}
	arrow := theme.Text(terminaltheme.Muted, " → ")
	parts := make([]string, len(labels))
	for index := range labels {
		mark := "· "
		switch roles[index] {
		case terminaltheme.Label:
			mark = "● "
		case terminaltheme.Success:
			mark = "✓ "
		case terminaltheme.Warning:
			mark = "! "
		case terminaltheme.Error:
			mark = "× "
		}
		parts[index] = theme.Text(roles[index], mark+labels[index])
	}
	return strings.Join(parts, arrow)
}

func progressRowMatches(row, event domain.ClientID, scopes ...domain.InstallScope) bool {
	if row == event {
		return true
	}
	return domain.SameClientBackendForScope(row, event, selectedScope(scopes))
}
