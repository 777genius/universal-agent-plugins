package agentpluginscli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/777genius/plugin-kit-ai/cli/internal/terminaltheme"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environmentapp"
)

func renderDependencyAppliedResults(cmd *cobra.Command, app App, opts *options, request dependencySyncRequest, applied environmentapp.Result, applyErr error) error {
	if request.continuation != nil {
		if opts.environmentOutput != nil {
			opts.environmentOutput["continuation_applied"] = applied.Continuation == domain.StateDecisionDesired
			if applied.Continuation != "" {
				opts.environmentOutput["continuation_state"] = applied.Continuation
			}
		}
		if opts.format == "human" && applied.Continuation == domain.StateDecisionDesired {
			if _, err := fmt.Fprintln(cmd.OutOrStdout(), "Existing agent bindings saved without reinstalling their retained package."); err != nil {
				return err
			}
		}
	}
	if err := renderDependencyBindingResults(cmd, opts, request.prepared, applied.Outcomes, applyErr); err != nil {
		return err
	}
	if applyErr == nil || opts.format != "human" {
		return nil
	}
	message := dependencyApplyRecoveryMessage(opts, request, applied)
	if message == "" {
		return nil
	}
	writer := &planWriter{writer: cmd.OutOrStdout()}
	if opts.dependencyProgressShown && app.scope() == domain.ScopeUser && len(applied.Outcomes) > 0 && opts.environmentOutput != nil && applied.Continuation == "" {
		return writeInstallGuidance(writer, "", "The saved target list includes requested agents, even if their installation failed.")
	}
	if terminaltheme.IsTerminal(unwrapPlanWriters(writer)) {
		_ = writeInstallGuidance(writer, "", message)
	} else {
		_, _ = fmt.Fprintln(writer, message)
	}
	_, _ = fmt.Fprintf(writer, "Scope: %s\n", app.scope())
	if app.scope() == domain.ScopeProject && app.ProjectRoot != "" {
		_, _ = fmt.Fprintf(writer, "Project root: %s\n", app.ProjectRoot)
	}
	_, _ = fmt.Fprintf(writer, "Manifest: %s\nLock: %s\n", request.intent.ManifestPath, request.intent.LockPath)
	return writer.err
}

// Keep publication recovery decisions separate from result rendering.
func dependencyApplyRecoveryMessage(opts *options, request dependencySyncRequest, applied environmentapp.Result) string {
	message := ""
	switch {
	case applied.Continuation == domain.StateDecisionOld:
		message = "The existing installation was not saved into the environment. If the manifest and lock agree, retry the same add command; otherwise reconcile the intent first. Existing bindings were retained."
	case applied.Continuation == domain.StateDecisionUnknown:
		message = "The existing installation ownership decision could not be confirmed. Inspect the manifest, lock and installation state before retrying the same add command. Do not run dependency sync until the ownership is confirmed."
	case len(applied.Outcomes) > 0 && opts.environmentOutput != nil:
		message = "The dependency list records requested targets, not successful installations. Check the per-agent results and resolve their next actions before further changes."
	case applied.Published && request.continuation != nil && applied.Continuation == "" && len(applied.Outcomes) == 0:
		message = "Environment intent may have changed before ownership was recorded. Inspect the manifest and lock. If they agree, retry the same add command; otherwise run deps lock to reconcile the lock without changing the existing installed pin. Do not run deps sync until continuation succeeds."
	case applied.Published && len(applied.Outcomes) == 0:
		message = "Environment intent may have changed; publication could not be confirmed. Inspect the manifest and lock below before retrying. If they disagree, deps lock reconciles the lock. A deps sync checks the complete saved environment; review its dry-run before applying. Use the scope below and, for project scope, the exact project root shown below."
	}
	return message
}
