package agentpluginscli

import (
	"fmt"
	"io"
	"strings"

	"github.com/777genius/plugin-kit-ai/cli/internal/agentpluginscli/prompt"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

// projectionEdited is the inspection verdict for a managed package directory
// whose bytes no longer match the recorded digest: files the installer owns
// were changed outside it. A missing projection has no edits to lose, so the
// install verb keeps restoring it from the recorded pin.
const projectionEdited = "projection_mismatch"

// editedProjection is one environment-owned binding with edited managed files
// and the exact command that discards the edits.
type editedProjection struct {
	Alias, ClientID, InstallationID, TargetPath, RepairCommand string
}

// editedProjectionsError refuses to replace edited managed files. The install
// verb never overwrites them on its own: the person decides, either with the
// repair command or by confirming the replacement in an interactive terminal.
type editedProjectionsError struct {
	edits []editedProjection
	// declined is set when the person already answered no in a terminal.
	declined bool
}

func (err *editedProjectionsError) Error() string {
	lines := []string{"Install stopped because managed files were edited outside agentplugins. Nothing was changed and the edits are kept."}
	for _, edit := range err.edits {
		lines = append(lines,
			fmt.Sprintf("%s for %s: %s", prompt.SafeText(edit.Alias), reviewClientName(domain.ClientID(edit.ClientID)), prompt.SafeText(edit.TargetPath)),
			"  To discard the edits and restore the locked version, run: "+edit.RepairCommand)
	}
	if !err.declined {
		lines = append(lines, "To review and confirm the replacement instead, run install in an interactive terminal without --yes.")
	}
	return strings.Join(lines, "\n")
}

func (err *editedProjectionsError) agentFailure() AgentFailure {
	actions := make([]AgentAction, 0, len(err.edits))
	for _, edit := range err.edits {
		actions = append(actions, AgentAction{Code: "repair_edited_files", Actor: "user", Message: fmt.Sprintf(
			"Review the edited files of %s for %s at %s. To discard the edits and restore the locked version, run: %s",
			edit.Alias, reviewClientName(domain.ClientID(edit.ClientID)), edit.TargetPath, edit.RepairCommand)})
	}
	return AgentFailure{Code: "MANAGED_FILES_EDITED", Message: "Managed files were edited outside agentplugins. Install kept the edits and changed nothing.", NextActions: actions}
}

// editedEnvironmentProjections lists the environment-owned bindings whose
// managed files were edited, in inspection order.
func editedEnvironmentProjections(app App, view installer.Inspection) []editedProjection {
	var edits []editedProjection
	for _, installation := range view.Installations {
		for _, binding := range installation.Bindings {
			if binding.Owner == nil || binding.ProjectionStatus != projectionEdited {
				continue
			}
			edits = append(edits, editedProjection{
				Alias: binding.Owner.Alias, ClientID: binding.ClientID, InstallationID: installation.InstallationID,
				TargetPath: binding.TargetPath, RepairCommand: editedRepairCommand(app, installation.InstallationID, binding.ClientID),
			})
		}
	}
	return edits
}

// editedRepairCommand is the exact repair invocation for the selected
// environment, including the project root the install run selected.
func editedRepairCommand(app App, installationID, clientID string) string {
	args := []string{"agentplugins", "repair", quoteResumeArgument(installationID), "--target", quoteResumeArgument(publicCLITargetName(domain.ClientID(clientID)))}
	if app.scope() == domain.ScopeProject {
		args = append(args, "--scope", "project", "--project-root", quoteResumeArgument(app.ProjectRoot))
	}
	return strings.Join(args, " ")
}

// editedReplacementConfirmable reports whether the person can be asked to
// replace edited files: only an interactive human run that is not a preview
// and has not pre-confirmed the plan with --yes.
func editedReplacementConfirmable(app App, opts *options, yes bool) bool {
	return !yes && !opts.dryRun && app.Terminal && opts.format == "human"
}

// warnEditedProjections tells the person, right before the confirmation, which
// edited files the repair will replace.
func warnEditedProjections(writer io.Writer, edits []editedProjection) error {
	for _, edit := range edits {
		if _, err := fmt.Fprintf(writer, "Edited managed files: %s for %s at %s. Repair replaces them with the locked version and the edits are lost.\n",
			prompt.SafeText(edit.Alias), reviewClientName(domain.ClientID(edit.ClientID)), prompt.SafeText(edit.TargetPath)); err != nil {
			return err
		}
	}
	return nil
}
