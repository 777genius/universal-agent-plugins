package agentpluginscli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environmentapp"
)

func renderDependencyAppliedResults(cmd *cobra.Command, app App, opts *options, request dependencySyncRequest, applied environmentapp.Result, applyErr error) error {
	if err := renderDependencyBindingResults(cmd, opts, request.prepared, applied.Outcomes, applyErr); err != nil {
		return err
	}
	if applyErr == nil || opts.format != "human" {
		return nil
	}
	message := ""
	switch {
	case len(applied.Outcomes) > 0 && opts.environmentOutput != nil:
		message = "The dependency list records requested targets, not successful installations. Check the per-agent results and resolve their next actions before further changes."
	case applied.Published && len(applied.Outcomes) == 0:
		message = "Environment intent may have changed; publication could not be confirmed. Inspect the manifest and lock below before retrying. If they disagree, deps lock reconciles the lock. A deps sync checks the complete saved environment; review its dry-run before applying. Use the scope below and, for project scope, the exact project root shown below."
	}
	if message == "" {
		return nil
	}
	writer := &planWriter{writer: cmd.OutOrStdout()}
	_, _ = fmt.Fprintf(writer, "%s\nScope: %s\n", message, app.scope())
	if app.scope() == domain.ScopeProject && app.ProjectRoot != "" {
		_, _ = fmt.Fprintf(writer, "Project root: %s\n", app.ProjectRoot)
	}
	_, _ = fmt.Fprintf(writer, "Manifest: %s\nLock: %s\n", request.intent.ManifestPath, request.intent.LockPath)
	return writer.err
}
