package agentpluginscli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/777genius/plugin-kit-ai/cli/internal/agentpluginscli/prompt"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

type dependencyActionDTO struct {
	FromVersion      string                     `json:"from_version,omitempty"`
	ToVersion        string                     `json:"to_version,omitempty"`
	FromRevision     string                     `json:"from_revision,omitempty"`
	FromDigest       string                     `json:"from_digest,omitempty"`
	ComponentSupport []domain.ComponentDecision `json:"component_support,omitempty"`
	Alias            string                     `json:"alias"`
	ClientID         string                     `json:"client_id"`
	InstallationID   string                     `json:"installation_id,omitempty"`
	BindingID        string                     `json:"binding_id,omitempty"`
	Action           string                     `json:"action"`
	Reason           string                     `json:"reason,omitempty"`
	PackageDigest    string                     `json:"package_digest,omitempty"`
	Revision         string                     `json:"revision,omitempty"`
}

func dependencyActionOutput(actions []dependencyAction, support map[string][]domain.ComponentDecision) []dependencyActionDTO {
	out := make([]dependencyActionDTO, 0, len(actions))
	for _, action := range actions {
		item := dependencyActionDTO{FromVersion: action.FromVersion, FromRevision: action.FromRevision, FromDigest: action.FromDigest, ComponentSupport: support[action.Alias+"\x00"+action.ClientID], Alias: action.Alias, ClientID: action.ClientID, InstallationID: action.InstallationID, BindingID: action.BindingID, Action: string(action.Action), Reason: action.Reason}
		if action.Package != nil {
			item.ToVersion = action.Package.Version
			item.PackageDigest = action.Package.TreeDigest
			item.Revision = savedPinIdentity(*action.Package).Revision
		}
		out = append(out, item)
	}
	return out
}

type dependencyResultDTO struct {
	InstallationID  string                    `json:"installation_id,omitempty"`
	ClientID        string                    `json:"client_id,omitempty"`
	Operation       string                    `json:"operation"`
	Outcome         string                    `json:"outcome"`
	Reason          string                    `json:"reason,omitempty"`
	ManualActions   []string                  `json:"manual_actions,omitempty"`
	NextActions     []dependencyNextActionDTO `json:"next_actions,omitempty"`
	bindingStatus   environment.BindingStatus
	bindingFailure  *installFailure
	bindingObserved bool
	bindingAlias    string
	bindingClientID string
	needsReview     bool
	displayStatus   string
	authentication  string
}
type dependencyNextActionDTO struct {
	Kind   string `json:"kind"`
	Reason string `json:"reason,omitempty"`
}

func renderDependencyResults(cmd *cobra.Command, opts *options, actions []dependencyAction, results []installer.Result, applyErr error) error {
	return renderDependencyResultOutput(cmd, opts, actions, dependencyResultOutput(results), applyErr)
}

// Observed bindings retain their authority through human projection, including
// results whose native IDs are absent or identical to another binding's DTO.
func renderDependencyBindingResults(cmd *cobra.Command, opts *options, actions []dependencyAction, outcomes []environment.BindingOutcome, applyErr error) error {
	return renderDependencyResultOutput(cmd, opts, actions, dependencyBindingResultOutput(outcomes), applyErr)
}

func renderDependencyResultOutput(cmd *cobra.Command, opts *options, actions []dependencyAction, out []dependencyResultDTO, applyErr error) error {
	if opts.format == "json" {
		return installOutputError(renderDependencyJSONResults(cmd, opts, actions, out, applyErr))
	}
	if err := renderDependencyHumanResults(cmd, opts, actions, out); err != nil {
		return err
	}
	return renderInstallAttention(cmd, opts)
}

func renderDependencyJSONResults(cmd *cobra.Command, opts *options, actions []dependencyAction, out []dependencyResultDTO, applyErr error) error {
	writer := &planWriter{writer: cmd.OutOrStdout()}
	outcome := "completed"
	status := outputResultSuccess
	if applyErr != nil {
		outcome = "partial"
		status = outputResultFailure
	}
	actionOutput := dependencyActionOutput(actions, opts.dependencyComponents)
	repairs := consumeDeclaredRepairPresentation(opts)
	if repairs != nil {
		actionOutput = append(append([]dependencyActionDTO(nil), repairs.actions...), actionOutput...)
		out = append(append([]dependencyResultDTO(nil), repairs.results...), out...)
	}
	data := map[string]any{"schema_version": outputSchemaVersion, "command": cmd.CommandPath(), "result": status, "outcome": outcome, "actions": actionOutput, "results": out, "scope": opts.scope, "scope_selection_reason": scopeSelectionReason(cmd, opts)}
	var foreign *environment.ForeignBindingError
	if errors.As(applyErr, &foreign) || repairs != nil && applyErr != nil {
		data["error"] = classifyAgentFailure(applyErr)
	}
	if failure, policy := enterprisePolicyAgentFailure(applyErr); policy {
		data["error"] = failure
	}
	if opts.installResult != nil && len(opts.installResult.failedAgents()) > 0 {
		// Per-binding detail is added only when something failed, so a
		// successful result keeps its established shape.
		data["bindings"] = opts.installResult.bindingsJSON()
		if opts.installResult.LogFile != "" {
			data["log_file"] = opts.installResult.LogFile
		}
	}
	if opts.installSelection != nil {
		data["selection"] = opts.installSelection
	}
	if opts.environmentOutput != nil {
		data["environment"] = opts.environmentOutput
		return writeJSONResult(writer, "add", status, data)
	}
	return renderJSON(writer, data)
}

func dependencyBindingResultOutput(outcomes []environment.BindingOutcome) []dependencyResultDTO {
	out := dependencyResultOutput(environment.Results(outcomes))
	index := 0
	for _, binding := range outcomes {
		if binding.Result == nil {
			continue
		}
		out[index].bindingStatus = binding.Status
		out[index].bindingFailure = describeBindingFailure(binding)
		out[index].bindingObserved = true
		out[index].bindingAlias, out[index].bindingClientID = binding.Binding.Alias, binding.Binding.ClientID
		index++
	}
	return out
}

// renderInstallAttention explains agents that did not succeed in plain words.
// Human-readable binding results appear above; technical detail is in the log.
func renderInstallAttention(cmd *cobra.Command, opts *options) error {
	result := opts.installResult
	if result == nil || len(result.failedAgents()) == 0 {
		return nil
	}
	if err := renderAgentAttention(cmd.OutOrStdout(), result.Agents, result.LogFile, retryHintFor(cmd, result.Agents)); err != nil {
		return err
	}
	if result.LogFile == "" {
		return renderInstallDiagnostic(cmd.OutOrStdout(), installDiagnostic{WriteErr: result.logWriteErr}, result.Agents)
	}
	return nil
}

func renderDependencyHumanResults(cmd *cobra.Command, opts *options, actions []dependencyAction, out []dependencyResultDTO) error {
	if err := renderDependencyTransitions(cmd, actions); err != nil {
		return err
	}
	if err := renderDependencyComponents(cmd, opts, actions); err != nil {
		return err
	}
	if err := renderRetainedDependencyActions(cmd, actions); err != nil {
		return err
	}
	compact := opts.dependencyProgressShown && dependencyProgressCoversResults(actions, out)
	singleClient := len(actions) > 0
	for _, action := range actions {
		if action.Alias != actions[0].Alias {
			compact = false
		}
		if action.ClientID != actions[0].ClientID {
			singleClient = false
		}
	}
	for _, result := range out {
		if err := renderDependencyHumanRow(cmd, opts, result, compact, singleClient); err != nil {
			return err
		}
	}
	if compact {
		// The progress board already identifies this package and every target;
		// technical identifiers remain in the saved state and diagnostic log.
		return nil
	}
	seen := map[string]bool{}
	for _, result := range out {
		if result.InstallationID == "" || seen[result.InstallationID] {
			continue
		}
		seen[result.InstallationID] = true
		if _, err := fmt.Fprintln(cmd.OutOrStdout(), "Installation:", prompt.SafeText(result.InstallationID+dependencyInstallationAliasSuffix(opts.installResult, out, result.InstallationID))); err != nil {
			return err
		}
	}
	return nil
}

func renderDependencyHumanRow(cmd *cobra.Command, opts *options, result dependencyResultDTO, compact, singleClient bool) error {
	result = dependencyHumanResult(opts, result)
	if result.displayStatus == "" {
		result.displayStatus = result.Outcome
	}
	missingGuidance := result.needsReview && (result.Outcome == string(installer.OutcomeCompleted) || result.Outcome == string(installer.OutcomeUnchanged)) && len(result.NextActions) == 0 && len(result.ManualActions) == 0
	if compact {
		if len(result.NextActions) == 0 && len(result.ManualActions) == 0 && !missingGuidance && !(result.displayStatus == "installed" && result.authentication == string(domain.AuthenticationNotChecked)) {
			return nil
		}
		if !singleClient {
			if _, err := fmt.Fprintf(cmd.OutOrStdout(), "\n%s\n", prompt.SafeText(dependencyResultClient(result))); err != nil {
				return err
			}
		}
	} else if _, err := fmt.Fprintf(cmd.OutOrStdout(), "%s %s for %s: %s %s\n", humanDependencyVerb(result.Operation),
		prompt.SafeText(dependencyResultAlias(opts.installResult, result)), prompt.SafeText(dependencyResultClient(result)), result.displayStatus, result.Reason); err != nil {
		return err
	}
	return renderDependencyResultGuidance(cmd, result, compact, missingGuidance)
}

func renderDependencyResultGuidance(cmd *cobra.Command, result dependencyResultDTO, compact, missingGuidance bool) error {
	if result.displayStatus == "installed" && result.authentication == string(domain.AuthenticationNotChecked) {
		if _, err := fmt.Fprintln(cmd.OutOrStdout(), "  Authentication requirements have not been checked."); err != nil {
			return err
		}
	}
	if missingGuidance {
		if err := writeInstallGuidance(cmd.OutOrStdout(), "Next: ", dependencyReviewGuidance(result)); err != nil {
			return err
		}
	}
	for _, next := range result.NextActions {
		if next.Kind == "attest_authentication" {
			if err := writeInstallGuidance(cmd.OutOrStdout(), "Next: ", "Sign in to the agent, then verify the plugin connection."); err != nil {
				return err
			}
			continue
		}
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "  Next: %s %s\n", next.Kind, next.Reason); err != nil {
			return err
		}
	}
	for _, manual := range result.ManualActions {
		label := "Manual: "
		if compact {
			label = "Next: "
		}
		if err := writeInstallGuidance(cmd.OutOrStdout(), label, manual); err != nil {
			return err
		}
	}
	return nil
}

// An animation cannot stand in for a result outside its original target set.
// Missing or duplicate native identities retain the authoritative text table.
func dependencyProgressCoversResults(actions []dependencyAction, results []dependencyResultDTO) bool {
	if len(actions) == 0 {
		return false
	}
	remaining := make(map[string]int, len(actions))
	for _, action := range actions {
		if action.Alias != actions[0].Alias || action.ClientID == "" {
			return false
		}
		remaining[action.ClientID]++
	}
	for _, result := range results {
		client := result.ClientID
		if result.bindingObserved {
			if result.bindingAlias != actions[0].Alias {
				return false
			}
			client = result.bindingClientID
		}
		if remaining[client] != 1 {
			return false
		}
		delete(remaining, client)
	}
	return true
}

func dependencyReviewGuidance(result dependencyResultDTO) string {
	client := dependencyResultClient(result)
	if client == "" {
		return "Open or restart the agent and verify the plugin is visible and working."
	}
	return "Start a new " + client + " session, then verify the plugin and its tools."
}

// The preview and the result both pass through here; each omission prints once.
func renderDependencyComponents(cmd *cobra.Command, opts *options, actions []dependencyAction) error {
	for _, action := range actions {
		for _, component := range opts.dependencyComponents[action.Alias+"\x00"+action.ClientID] {
			if component.Support != domain.SupportUnsupported {
				continue
			}
			line := skippedComponentLine(component, domain.ClientID(action.ClientID), "")
			if opts.dependencySkipsShown[action.Alias+"\x00"+line] {
				continue
			}
			if opts.dependencySkipsShown == nil {
				opts.dependencySkipsShown = map[string]bool{}
			}
			opts.dependencySkipsShown[action.Alias+"\x00"+line] = true
			if _, err := fmt.Fprintln(cmd.OutOrStdout(), line); err != nil {
				return err
			}
		}
	}
	return nil
}

func renderRetainedDependencyActions(cmd *cobra.Command, actions []dependencyAction) error {
	for _, action := range actions {
		if action.Action != environment.ActionUnchanged || action.Package == nil || len(action.Package.RequiredBy) == 0 {
			continue
		}
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "retained %s/%s: %s\n", action.Alias, action.ClientID, action.Reason); err != nil {
			return err
		}
	}
	return nil
}

func dependencyResultOutput(results []installer.Result) []dependencyResultDTO {
	out := make([]dependencyResultDTO, 0, len(results))
	for _, result := range results {
		item := dependencyResultDTO{InstallationID: result.InstallationID, ClientID: result.Client.ClientID, Operation: string(result.Operation), Outcome: string(result.Outcome), Reason: result.Reason, ManualActions: result.ManualActions}
		item.needsReview = skillsItemPresentation(SkillsBatchItem{Status: string(result.Outcome), Action: string(result.Operation), Client: result.Client}) == "setup required"
		item.authentication = result.Client.Authentication
		item.displayStatus = skillsItemDisplayPresentation(SkillsBatchItem{Status: string(result.Outcome), Action: string(result.Operation), Client: result.Client})
		fact := dependencyStatusFact{ClientID: result.Client.ClientID}
		switch result.Client.Authentication {
		case "auth_pending":
			fact.Facts = []string{"auth_pending"}
		case "failed":
			fact.Facts = []string{"auth_failed"}
		}
		item.NextActions = dependencyNextActions(fact, result.NextActions...)
		out = append(out, item)
	}
	return out
}

func populateDependencyBeforeFacts(state domain.StateFileV2, actions []dependencyAction) {
	for i := range actions {
		action := &actions[i]
		for _, installation := range state.Installations {
			if installation.InstallationID != action.InstallationID {
				continue
			}
			for _, binding := range installation.Clients {
				if binding.ClientID != action.ClientID {
					continue
				}
				action.FromVersion, action.FromRevision, action.FromDigest = installation.Package.Version, installation.Source.ResolvedRevision, installation.Source.TreeDigest
				if binding.PackageRevision != nil {
					action.FromVersion, action.FromRevision, action.FromDigest = binding.PackageRevision.Version, binding.PackageRevision.ResolvedRevision, binding.PackageRevision.TreeDigest
				}
			}
		}
	}
}
func renderDependencyTransitions(cmd *cobra.Command, actions []dependencyAction) error {
	for _, action := range dependencyActionOutput(actions, nil) {
		if action.Action != string(environment.ActionUpdate) {
			continue
		}
		from, to := dependencyTransition(action)
		if from == to {
			continue
		}
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "%s/%s: %s → %s\n", action.Alias, action.ClientID, from, to); err != nil {
			return err
		}
	}
	return nil
}

func dependencyTransition(action dependencyActionDTO) (from, to string) {
	from, to = action.FromVersion, action.ToVersion
	if from == "" || to == "" || from == to {
		from, to = action.FromRevision, action.Revision
	}
	if from == "" || to == "" || from == to {
		from, to = action.FromDigest, action.PackageDigest
	}
	return from, to
}
