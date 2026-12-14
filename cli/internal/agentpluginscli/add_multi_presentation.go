package agentpluginscli

import (
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/777genius/plugin-kit-ai/cli/internal/agentpluginscli/prompt"
	"github.com/777genius/plugin-kit-ai/cli/internal/terminaltheme"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/usecase"
)

func renderAddMultiResult(cmd *cobra.Command, opts *options, result addMultiResult, envelope domain.PackageEnvelope) error {
	if opts.format == "json" {
		overall := "success"
		if result.Failed > 0 || batchStatusIndicatesFailure(result.Status) {
			overall = "failure"
		}
		return writeJSONResult(cmd.OutOrStdout(), "add", overall, struct {
			addMultiResult
			Environment map[string]any `json:"environment"`
		}{result, map[string]any{"saved": false, "scope": opts.scope, "scope_selection_reason": scopeSelectionReason(cmd, opts), "reason": opts.environmentReason}})
	}
	if result.Status == "preflight_failed" {
		if _, err := fmt.Fprintln(cmd.OutOrStdout(), noChangeFailureMessage(result)); err != nil {
			return err
		}
		for _, target := range result.Targets {
			if target.Output.Result.Plan.Status == domain.PlanUnsupported {
				if err := renderHumanPlan(cmd.OutOrStdout(), envelope, target.Output.Result); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if result.Status == "preparation_failed" {
		_, err := fmt.Fprintln(cmd.OutOrStdout(), noChangeFailureMessage(result))
		return err
	}
	if result.DryRun {
		if len(result.Targets) == 1 {
			return renderAddResult(cmd.OutOrStdout(), "human", envelope, result.Targets[0].Output.Result, true)
		}
		return renderAddMultiDryRun(cmd.OutOrStdout(), result)
	}
	// Failed single-target applies use the same summary so error detail and retry
	// guidance stay visible instead of the legacy "Add: external_failed" line.
	if len(result.Targets) == 1 && result.Failed == 0 && !batchStatusIndicatesFailure(result.Status) && !opts.groupProgressShown {
		return renderAddResult(cmd.OutOrStdout(), "human", envelope, result.Targets[0].Output.Result, false)
	}
	return renderAddMultiApplySummary(cmd.OutOrStdout(), result, envelope, opts.groupProgressShown)
}

func noChangeFailureMessage(result addMultiResult) string {
	for _, target := range result.Targets {
		if target.Error != nil && target.Error.Stage == "cleanup" {
			summary, next, _ := applyFailureWording(failureProcessCleanup)
			return "No selected client was changed. " + summary + " " + next
		}
	}
	if result.Status == "preflight_failed" {
		return "Nothing was installed: a selected client could not pass the checks before installation. See the error below; there is no new configuration to activate."
	}
	return "No selected client was changed: package preparation failed. See the error below, then retry the same command."
}

func renderAddMultiDryRun(writer io.Writer, result addMultiResult) error {
	if _, err := fmt.Fprintf(writer, "Plugin: %s %s\n", result.Plugin, result.Version); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(writer, "Targets: %s\n", addResultTargets(result.Targets)); err != nil {
		return err
	}
	for _, target := range result.Targets {
		if target.Status == "action_required" {
			if _, err := fmt.Fprintf(writer, "  %s: setup required\n    Next: %s\n", target.Target, target.NextAction); err != nil {
				return err
			}
			continue
		}
		if target.failure != nil {
			if _, err := fmt.Fprintf(writer, "  %s: cannot be installed\n    %s\n", target.Target, prompt.SafeText(target.Error.Message)); err != nil {
				return err
			}
			continue
		}
		if err := renderOpenCodeRuntimeNotice(writer, target.Output.Result); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(writer, "  %s: %s\n", target.Target, target.Status); err != nil {
			return err
		}
		if target.NextAction != "" && !fullyInstalled(target.Output.Result.Activation) {
			if _, err := fmt.Fprintf(writer, "    Next: %s\n", localTargetLifecycleAction(target.Output.Result, target.NextAction)); err != nil {
				return err
			}
		}
	}
	if _, err := fmt.Fprintln(writer, "No changes made (dry run)."); err != nil {
		return err
	}
	return nil
}

func renderBatchResultTable(writer io.Writer, result addMultiResult, theme terminaltheme.Theme) error {
	width := utf8.RuneCountInString("Client")
	for _, target := range result.Targets {
		if name := batchTargetLabel(target); utf8.RuneCountInString(name) > width {
			width = utf8.RuneCountInString(name)
		}
	}
	if _, err := fmt.Fprintf(writer, "%-*s  %s\n", width, "Client", "Result"); err != nil {
		return err
	}
	for _, target := range result.Targets {
		label := batchTargetLabel(target)
		kind := batchDisplayPresentation(target)
		status := string(kind)
		if _, err := fmt.Fprintf(writer, "%-*s  %s\n", width, prompt.SafeText(label), theme.Text(batchResultTone(kind), status)); err != nil {
			return err
		}
	}
	return nil
}

func batchApplyHeadline(result addMultiResult, envelope domain.PackageEnvelope) string {
	name := strings.TrimSpace(envelope.Manifest.Name)
	if name == "" {
		name = result.Plugin
	}
	switch {
	case result.Failed > 0 && result.Succeeded > 0:
		return name + " installation finished with issues"
	case result.Failed > 0:
		return name + " installation failed"
	case result.ActionRequired > 0:
		return name + " installation finished; see next steps"
	default:
		return name + " installation completed"
	}
}

func batchTargetLabel(target addTargetResult) string {
	if strings.TrimSpace(target.displayName) != "" {
		return target.displayName
	}
	if definition, ok := domain.ClientDefinitionFor(domain.ClientID(target.Target)); ok && definition.DisplayName != "" {
		return definition.DisplayName
	}
	return target.Target
}

func classifyBatchPresentation(target addTargetResult) batchPresentationKind {
	if target.Status == "action_required" {
		return batchPresentationSetupRequired
	}
	phase := target.Output.Result.GroupPhase
	switch phase {
	case usecase.GroupTargetManagedRolledBack:
		return batchPresentationRolledBack
	case usecase.GroupTargetPlanned, usecase.GroupTargetManagedCommitted, usecase.GroupTargetExternalNotAttempted:
		return batchPresentationNotCompleted
	case usecase.GroupTargetExternalFailed, usecase.GroupTargetExternalPartial, usecase.GroupTargetManagedUnknown:
		return batchPresentationFailed
	}
	activation := target.Output.Result.Activation
	if target.Error != nil || activation.Activation == domain.ActivationFailed || activation.Authentication == domain.AuthenticationFailed || activation.Verification == domain.VerificationFailed {
		return batchPresentationFailed
	}
	if activation.Authentication == domain.AuthenticationPending {
		return batchPresentationSignInRequired
	}
	if fullyInstalled(activation) {
		if activation.ActivationAttested || activation.AuthenticationAttested {
			return batchPresentationAttested
		}
		return batchPresentationInstalled
	}
	if activation.Authentication == domain.AuthenticationNotChecked {
		return batchPresentationSetupRequired
	}
	if activation.Activation == domain.ActivationPrepared || activation.Activation == domain.ActivationManual || target.Status == string(usecase.GroupTargetExternalCompleted) {
		return batchPresentationSetupRequired
	}
	if phase == usecase.GroupTargetExternalCompleted {
		return batchPresentationSetupRequired
	}
	return batchPresentationNotCompleted
}

// batchDisplayPresentation only affects human output; readiness and exit codes
// continue to use classifyBatchPresentation and its authentication checks.
func batchDisplayPresentation(target addTargetResult) batchPresentationKind {
	kind := classifyBatchPresentation(target)
	if target.Status == "action_required" {
		return kind
	}
	switch kind {
	case batchPresentationFailed, batchPresentationNotCompleted, batchPresentationRolledBack, batchPresentationAttested:
		return kind
	}
	if registrationConfirmed(target.Output.Result.Activation) {
		return batchPresentationInstalled
	}
	result := target.Output.Result
	if result.Mutated || result.GroupPhase == usecase.GroupTargetExternalCompleted || result.Activation.Activation == domain.ActivationPrepared || result.Activation.Activation == domain.ActivationManual {
		return batchPresentationKind("Prepared")
	}
	return kind
}

func batchResultTone(kind batchPresentationKind) terminaltheme.Role {
	switch kind {
	case batchPresentationInstalled:
		return terminaltheme.Success
	case batchPresentationAttested, batchPresentationSetupRequired, batchPresentationSignInRequired, batchPresentationKind("Prepared"):
		return terminaltheme.Warning
	case batchPresentationFailed, batchPresentationNotCompleted, batchPresentationRolledBack:
		return terminaltheme.Error
	default:
		return terminaltheme.Muted
	}
}

func batchAttentionLines(target addTargetResult) []string {
	kind := classifyBatchPresentation(target)
	phase := target.Output.Result.GroupPhase
	switch kind {
	case batchPresentationSignInRequired:
		action := localTargetLifecycleAction(target.Output.Result, target.NextAction)
		if action == "" {
			action = nextLifecycleAction(target.Output.Result)
		}
		if action == "" {
			action = "Sign in to the agent."
		}
		return []string{"Sign-in required.", action}
	case batchPresentationSetupRequired:
		if registrationConfirmed(target.Output.Result.Activation) && target.Output.Result.Activation.Authentication == domain.AuthenticationNotChecked {
			action := localTargetLifecycleAction(target.Output.Result, target.NextAction)
			if action == "" {
				action = nextLifecycleAction(target.Output.Result)
			}
			if action == "" {
				return []string{"Authentication requirements have not been checked."}
			}
			return []string{"Authentication requirements have not been checked.", action}
		}
		action := localTargetLifecycleAction(target.Output.Result, target.NextAction)
		if action == "" {
			action = nextLifecycleAction(target.Output.Result)
		}
		if action == "" {
			action = "Finish setup in the selected client."
		}
		return []string{action}
	case batchPresentationAttested:
		return []string{"Lifecycle was explicitly attested by the user; it was not observed from the client."}
	case batchPresentationRolledBack:
		return []string{"Managed installation was rolled back; no client changes were kept."}
	case batchPresentationFailed, batchPresentationNotCompleted:
		if phase == usecase.GroupTargetManagedUnknown {
			return []string{"Managed commit state is unknown; run npx universal-agent-plugins doctor before retrying."}
		}
		if batchFailureNeedsDoctor(target) {
			return []string{"Installation state could not be saved safely; run npx universal-agent-plugins doctor before retrying."}
		}
		if target.Error != nil && strings.TrimSpace(target.Error.Message) != "" {
			return []string{target.Error.Message}
		}
		if action := localTargetLifecycleAction(target.Output.Result, target.NextAction); action != "" {
			return []string{action}
		}
		if kind == batchPresentationNotCompleted {
			return []string{"Client installation was not attempted."}
		}
		return []string{"Client installation failed."}
	default:
		action := localTargetLifecycleAction(target.Output.Result, target.NextAction)
		if action == "" {
			action = nextLifecycleAction(target.Output.Result)
		}
		if action == "" {
			return []string{"Finish setup in the selected client."}
		}
		return []string{action}
	}
}

func countBatchTarget(result *addMultiResult, target addTargetResult) {
	switch classifyBatchPresentation(target) {
	case batchPresentationInstalled, batchPresentationAttested:
		result.Succeeded++
	case batchPresentationSetupRequired, batchPresentationSignInRequired:
		// Deferred ChatGPT (status action_required, no group phase) is reported
		// separately and must not inflate succeeded beyond prepared peers.
		if target.Output.Result.GroupPhase == usecase.GroupTargetExternalCompleted || fullyInstalled(target.Output.Result.Activation) {
			result.Succeeded++
		}
		result.ActionRequired++
	case batchPresentationFailed, batchPresentationNotCompleted, batchPresentationRolledBack:
		result.Failed++
	default:
		result.Failed++
	}
}

func renderBatchAttention(writer io.Writer, attention []addTargetResult, theme terminaltheme.Theme, dryRun bool) error {
	if len(attention) == 0 {
		return nil
	}
	if _, err := fmt.Fprintln(writer); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(writer, theme.Text(terminaltheme.Warning, "Needs attention")); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(writer); err != nil {
		return err
	}
	for index, target := range attention {
		if index > 0 {
			if _, err := fmt.Fprintln(writer); err != nil {
				return err
			}
		}
		if err := renderBatchTargetAttention(writer, target, dryRun); err != nil {
			return err
		}
	}
	return nil
}

func renderBatchTargetAttention(writer io.Writer, target addTargetResult, dryRun bool) error {
	if _, err := fmt.Fprintln(writer, prompt.SafeText(batchTargetLabel(target))); err != nil {
		return err
	}
	if err := renderOpenCodeRuntimeNotice(writer, target.Output.Result); err != nil {
		return err
	}
	kind := classifyBatchPresentation(target)
	label := ""
	if kind == batchPresentationSetupRequired || kind == batchPresentationSignInRequired {
		label = "Next: "
	}
	if err := renderBatchAttentionGuidance(writer, label, batchAttentionLines(target)); err != nil {
		return err
	}
	if !batchRetryOffered(target, dryRun) {
		return nil
	}
	next := fmt.Sprintf("rerun the original command, replacing its target selection with --target %s; keep every other flag and the same working directory.", publicCLITargetName(domain.ClientID(target.Target)))
	return writeInstallGuidance(writer, "Retry: ", next)
}

func renderBatchAttentionGuidance(writer io.Writer, label string, lines []string) error {
	for _, line := range lines {
		for _, part := range strings.Split(line, "\n") {
			if strings.TrimSpace(part) == "" {
				continue
			}
			if err := writeInstallGuidance(writer, label, part); err != nil {
				return err
			}
		}
	}
	return nil
}
