package agentpluginscli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/777genius/plugin-kit-ai/cli/internal/agentpluginscli/prompt"
	"github.com/777genius/plugin-kit-ai/cli/internal/installlog"
	"github.com/777genius/plugin-kit-ai/cli/internal/terminaltheme"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/usecase"
)

// agentReport is everything a person needs to know about one agent after an
// installation: whether it worked, why not in plain words, and what to do next.
type agentReport struct {
	ClientID  domain.ClientID
	Label     string
	Succeeded []string
	Problems  []agentProblem
}

// agentProblem groups the items of one agent that share the same explanation.
type agentProblem struct {
	Failure installFailure
	Items   []string
}

func (report agentReport) Failed() bool { return len(report.Problems) > 0 }

// Retryable reports whether trying this agent again can help.
func (report agentReport) Retryable() bool {
	for _, problem := range report.Problems {
		if !problem.Failure.Retryable {
			return false
		}
	}
	return report.Failed()
}

// agentItem is one package on one agent, the neutral input of every report.
type agentItem struct {
	Alias, ClientID, Status string
	installationID          string // presentation-only exact Result/Binding pairing
	failure                 *installFailure
}

func skillsAgentItems(items []SkillsBatchItem) []agentItem {
	out := make([]agentItem, len(items))
	for index, item := range items {
		out[index] = agentItem{Alias: item.Alias, ClientID: item.ClientID, Status: item.Status, failure: item.failure}
	}
	return out
}

func outcomeAgentItems(outcomes []environment.BindingOutcome) []agentItem {
	out := make([]agentItem, len(outcomes))
	for index, outcome := range outcomes {
		status, _ := outcomeStatusReason(outcome)
		out[index] = agentItem{Alias: outcome.Binding.Alias, ClientID: outcome.Binding.ClientID, Status: status, failure: describeBindingFailure(outcome)}
		if outcome.Result != nil {
			out[index].installationID = outcome.Result.InstallationID
		}
	}
	return out
}

// reportByAgent folds per-binding results into one entry per agent, keeping the
// order in which agents first appear.
func reportByAgent(items []agentItem) []agentReport {
	var reports []agentReport
	index := map[string]int{}
	for _, item := range items {
		item = normalizeAgentItem(item)
		position, seen := index[item.ClientID]
		if !seen {
			position = len(reports)
			index[item.ClientID] = position
			id := domain.ClientID(item.ClientID)
			reports = append(reports, agentReport{ClientID: id, Label: reviewClientName(id)})
		}
		report := &reports[position]
		if item.failure == nil {
			report.Succeeded = append(report.Succeeded, item.Alias)
			continue
		}
		report.addProblem(*item.failure, item.Alias)
	}
	return reports
}

func (report *agentReport) addProblem(failure installFailure, item string) {
	for index := range report.Problems {
		previous := report.Problems[index].Failure
		if previous.Kind == failure.Kind && previous.Summary == failure.Summary && previous.Next == failure.Next && previous.Retryable == failure.Retryable {
			if failure.stopsNamespaceRetry {
				report.Problems[index].Failure.stopsNamespaceRetry = true
			}
			report.Problems[index].Items = append(report.Problems[index].Items, item)
			return
		}
	}
	report.Problems = append(report.Problems, agentProblem{Failure: failure, Items: []string{item}})
}

func failedAgents(reports []agentReport) []agentReport {
	var failed []agentReport
	for _, report := range reports {
		if report.Failed() {
			failed = append(failed, report)
		}
	}
	return failed
}

// retryableAgents lists the agents a retry can help, in report order.
func retryableAgents(reports []agentReport) []agentReport {
	var retryable []agentReport
	for _, report := range reports {
		for _, problem := range report.Problems {
			if problem.Failure.stopsNamespaceRetry || problem.Failure.Kind == failureProcessCleanup || problem.Failure.Kind == failureRecovery {
				return nil // The namespace must be safe before any agent retries.
			}
		}
		if report.Retryable() {
			retryable = append(retryable, report)
		}
	}
	return retryable
}

// renderAgentAttention prints the plain-language summary of agents that did not
// succeed. Technical detail is only pointed to, never printed.
func renderAgentAttention(writer io.Writer, reports []agentReport, logPath, retryHint string) error {
	failed := failedAgents(reports)
	if len(failed) == 0 {
		return nil
	}
	writer = &planWriter{writer: writer}
	theme := terminaltheme.For(writer)
	if _, err := fmt.Fprintf(writer, "\n%s\n", theme.Text(terminaltheme.Warning, "Needs attention")); err != nil {
		return err
	}
	for _, report := range failed {
		if _, err := fmt.Fprintf(writer, "\n%s\n", theme.Text(terminaltheme.Label, prompt.SafeText(report.Label))); err != nil {
			return err
		}
		for _, problem := range report.Problems {
			if err := writeInstallGuidance(writer, "", problem.Failure.Summary+itemsSuffix(problem.Items)); err != nil {
				return err
			}
			if err := writeInstallGuidance(writer, "Next: ", problem.Failure.Next); err != nil {
				return err
			}
		}
	}
	if retryHint != "" {
		if _, err := fmt.Fprintf(writer, "\n%s\n", prompt.SafeText(retryHint)); err != nil {
			return err
		}
	}
	if logPath != "" {
		if _, err := fmt.Fprintf(writer, "Technical details: %s\n", prompt.SafeText(logPath)); err != nil {
			return err
		}
	}
	return nil
}

// Keep actionable instructions legible on narrow terminals while preserving
// the existing plain/redirected output contract.
func writeInstallGuidance(writer io.Writer, label, value string) error {
	value = prompt.SafeText(value)
	if !terminaltheme.IsTerminal(unwrapPlanWriters(writer)) {
		_, err := fmt.Fprintf(writer, "  %s%s\n", label, value)
		return err
	}
	width := installReviewWidth(writer)
	if file, ok := terminaltheme.Unwrap(unwrapPlanWriters(writer)).(*os.File); ok {
		if columns, _, err := term.GetSize(int(file.Fd())); err == nil && columns > 1 {
			width = columns - 1
		}
	}
	lines := strings.Split(ansi.Wrap(value, max(8, width-4-len(label)), " "), "\n")
	for index, line := range lines {
		prefix := "    "
		if index == 0 {
			prefix = "  " + label
		}
		if _, err := fmt.Fprintln(writer, prefix+line); err != nil {
			return err
		}
	}
	return nil
}

func itemsSuffix(items []string) string {
	if len(items) == 0 || len(items) > 3 {
		return ""
	}
	return " (" + strings.Join(items, ", ") + ")"
}

// retryTargetHint tells a non-interactive caller how to retry only the agents
// a retry can help; empty when none can be helped.
func retryTargetHint(reports []agentReport) string {
	ids := make([]string, 0, len(reports))
	for _, report := range retryableAgents(reports) {
		if !domain.IsSupportedClient(report.ClientID) {
			return ""
		}
		ids = append(ids, publicCLITargetName(report.ClientID))
	}
	if len(ids) == 0 {
		return ""
	}
	return "To retry only these agents, run the same command with --target " + strings.Join(ids, ",")
}

// retryHintFor words the non-interactive retry advice for the running command:
// `add` can narrow to failed agents, other verbs converge when run again.
func retryHintFor(cmd *cobra.Command, reports []agentReport) string {
	if len(retryableAgents(reports)) == 0 {
		return ""
	}
	if cmd.Name() == "add" || cmd.Name() == "install" && len(cmd.Flags().Args()) == 1 {
		return retryTargetHint(reports)
	}
	if cmd.Name() == "sync" || cmd.Name() == "install" {
		return "Run the same command again to converge the complete saved environment; agents already current are left unchanged."
	}
	return "To retry the agents that failed, run the same command again."
}

// installOutcome is the finished result of one apply, kept on the command's
// options so renderers and the retry step share it.
type installOutcome struct {
	Agents      []agentReport
	Items       []agentItem
	LogFile     string
	logWriteErr error
}

// bindingJSON is the machine-readable per-binding result, so a consumer can tell
// which package failed on which agent without reading the log.
type bindingJSON struct {
	Alias    string `json:"alias"`
	ClientID string `json:"client_id"`
	Status   string `json:"status"`
	Code     string `json:"code,omitempty"`
}

func (outcome *installOutcome) bindingsJSON() []bindingJSON {
	out := make([]bindingJSON, 0, len(outcome.Items))
	for _, item := range outcome.Items {
		item = normalizeAgentItem(item)
		entry := bindingJSON{Alias: item.Alias, ClientID: item.ClientID, Status: item.Status}
		if item.failure != nil {
			entry.Code = string(item.failure.Kind)
		}
		out = append(out, entry)
	}
	return out
}

func (outcome *installOutcome) failedAgents() []agentReport {
	if outcome == nil {
		return nil
	}
	return failedAgents(outcome.Agents)
}

// finishInstall folds binding outcomes into per-agent reports and records the
// technical log when anything did not succeed.
func (app App) finishInstall(opts *options, command string, items []agentItem) *installOutcome {
	outcome := &installOutcome{Agents: reportByAgent(items), Items: items}
	diagnostic := app.recordInstallRun(command, 1+opts.retryAttempt, agentLogEntries(items))
	outcome.LogFile, outcome.logWriteErr = diagnostic.Path, diagnostic.WriteErr
	opts.installResult = outcome
	return outcome
}

func agentLogEntries(items []agentItem) []installlog.Entry {
	entries := make([]installlog.Entry, 0, len(items))
	for _, item := range items {
		item = normalizeAgentItem(item)
		entry := installlog.Entry{Alias: item.Alias, Client: item.ClientID, Status: item.Status}
		if item.failure != nil {
			entry.Code, entry.Summary, entry.Detail = string(item.failure.Kind), item.failure.Summary, item.failure.Detail
		}
		entries = append(entries, entry)
	}
	return entries
}

// groupAgentItems turns a plugin group's per-agent results into report items.
// Presentation kinds that a retry cannot fix (setup or sign-in required,
// user-attested) are successes of the installation itself.
func groupAgentItems(alias string, targets []addTargetResult) []agentItem {
	items := make([]agentItem, 0, len(targets))
	for _, target := range targets {
		item := agentItem{Alias: alias, ClientID: target.Target, Status: "completed"}
		switch classifyBatchPresentation(target) {
		case batchPresentationFailed, batchPresentationRolledBack:
			item.Status = "failed"
			item.failure = groupFailure(target, failureUnknown)
		case batchPresentationNotCompleted:
			item.Status = "not_attempted"
			item.failure = groupFailure(target, failureSkipped)
		}
		items = append(items, item)
	}
	return items
}

func groupFailure(target addTargetResult, kind failureKind) *installFailure {
	if target.failure != nil {
		return target.failure
	}
	failure := installFailure{Kind: kind}
	if target.Error != nil {
		failure.Detail = target.Error.Stage + ": " + target.Error.Message
		// A state-save failure needs recovery; retrying blindly could compound it.
		if batchFailureNeedsDoctor(target) {
			failure.Kind = failureRecovery
		}
		if target.Error.Stage == "cleanup" {
			failure.Kind = failureProcessCleanup
		}
	}
	failure.Summary, failure.Next, failure.Retryable = applyFailureWording(failure.Kind)
	return &failure
}

// recordGroupOutcome stores a plugin group's per-agent result for the retry
// step and the technical log. The group's own table stays the visible summary.
func (app App) recordGroupOutcome(cmd *cobra.Command, opts *options, combined *addMultiResult, cause error) error {
	items := groupAgentItems(combined.Plugin, combined.Targets)
	unclosed := domain.IsUnclosedClientProbe(cause)
	if unclosed {
		// An unconfirmed process stops retries for this whole failed group.
		// Preserve the original detail for the log before making the public
		// per-target messages safe; successful targets remain unchanged.
		for index := range items {
			item := &items[index]
			if item.failure == nil {
				continue
			}
			status := environment.BindingFailed
			if item.Status == "not_attempted" {
				status = environment.BindingNotAttempted
			}
			detail := item.failure.Detail
			item.failure = describeBindingFailure(environment.BindingOutcome{Status: status, Err: cause})
			if detail != "" {
				item.failure.Detail = detail + "\n" + item.failure.Detail
			}
			target := &combined.Targets[index]
			target.Error = &usecase.GroupTargetFailure{Stage: "cleanup", Message: item.failure.Summary + " " + item.failure.Next}
			target.Output.Result.Failure = target.Error
			target.RetryCommand = ""
			target.NextAction = item.failure.Next
			target.Output.NextAction = item.failure.Next
		}
		cause = installFailureWithCause{summary: describeSyncFailure(cause).Summary, cause: cause}
	}
	// A group refused before any client was touched has nothing to retry: the
	// same preflight would refuse again, and the person is told why already.
	switch combined.Status {
	case string(usecase.GroupPhasePlanned), string(usecase.GroupPhasePreparationFailed):
		if unclosed || combined.Status != string(usecase.GroupPhasePreparationFailed) || opts.format != "human" {
			return cause
		}
		return app.explainRefusedGroup(cmd, opts, items, cause)
	}
	outcome := app.finishInstall(opts, "add", items)
	if opts.format == "human" {
		if outcome.LogFile == "" {
			protectUnrecordedGroupDetails(combined, items)
		}
		return errors.Join(humanInstallApplyError(opts.format, outcome, cause), installOutputError(renderInstallRecord(cmd.ErrOrStderr(), outcome)))
	}
	return cause
}

// repairOwnedDependencies repairs one owned installation and, in an interactive
// terminal, offers to run the repair again when some agents failed. Each run
// plans from current state, so a retry never replays stale actions.
func repairOwnedDependencies(cmd *cobra.Command, app App, opts *options, selector string, targets []domain.ClientID) (bool, error) {
	var handled bool
	var run func() error
	run = func() error {
		opts.installResult = nil
		attemptHandled, err := repairOwnedDependenciesOnce(cmd, app, opts, selector, targets)
		if handled && !attemptHandled && err == nil {
			return installer.ErrPlanChanged
		}
		handled = handled || attemptHandled
		return retryConverge(cmd, app, opts, err, run)
	}
	err := run()
	return handled, err
}

// runSavedLifecycleRetryable runs a saved update or removal and, in an
// interactive terminal, offers to run it again when some agents failed. Each run
// plans from current state, so a retry never replays stale actions.
func runSavedLifecycleRetryable(cmd *cobra.Command, app App, opts *options, selector, verb string) (bool, error) {
	var handled bool
	var run func() error
	run = func() error {
		opts.installResult = nil
		attemptHandled, err := runSavedLifecycle(cmd, app, opts, selector, verb)
		if handled && !attemptHandled && err == nil {
			return installer.ErrPlanChanged
		}
		handled = handled || attemptHandled
		return retryConverge(cmd, app, opts, err, run)
	}
	err := run()
	return handled, err
}

// runUpdateAllRetryable runs `update --all` and, in an interactive terminal,
// offers to run it again when some saved agents failed. Each run plans from
// current state, so a retry only touches what is still outdated or missing.
func runUpdateAllRetryable(cmd *cobra.Command, app App, opts *options) error {
	var run func() error
	run = func() error {
		opts.installResult = nil
		err := runUpdateAll(cmd.Context(), cmd, app, opts)
		return retryConverge(cmd, app, opts, err, run)
	}
	return run()
}

// explainRefusedGroup handles a group whose preparation failed before any
// client changed. For an ordinary machine problem the person can fix
// (permission, full disk, network, missing program) it keeps the technical
// chain in the install log and puts only the plain cause in the public error.
// Retrying is not offered automatically: nothing was applied, and the same
// command is the retry. Every other refusal keeps its own error and writes no
// log. When logging is disabled or fails, the same fixed machine explanation
// remains safe to show. Machine-readable output keeps the full error.
func (app App) explainRefusedGroup(cmd *cobra.Command, opts *options, items []agentItem, cause error) error {
	failure := describeSyncFailure(cause)
	switch failure.Kind {
	case failurePermission, failureReadOnly, failureDiskFull, failureNetwork, failureAgentMissing:
	default:
		return cause
	}
	for index := range items {
		items[index].failure = failure
	}
	diagnostic := app.recordInstallRun("add", 1+opts.retryAttempt, agentLogEntries(items))
	outcome := &installOutcome{Agents: reportByAgent(items), Items: items, LogFile: diagnostic.Path, logWriteErr: diagnostic.WriteErr}
	safe := installFailureWithCause{summary: strings.TrimSuffix(failure.Summary, "."), cause: cause}
	return errors.Join(safe, installOutputError(renderInstallRecord(cmd.ErrOrStderr(), outcome)))
}
