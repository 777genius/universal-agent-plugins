package agentpluginscli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/777genius/plugin-kit-ai/cli/internal/agentpluginscli/prompt"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/usecase"
)

// Detached display facts from the existing preflight; they carry no prepared
// operation, snapshot root, raw configuration, or installation authority.
type savedDependencyReview struct {
	envelope domain.PackageEnvelope
	result   usecase.AddResult
}

func wantsSavedAddReview(cmd *cobra.Command, opts *options) bool {
	return cmd.Name() == "add" && opts.format == "human" && !opts.plain && !opts.yes
}

func (adapter *dependencyInstaller) recordSavedAddEnvelope(action dependencyAction, envelope domain.PackageEnvelope) {
	if adapter.cmd == nil || !wantsSavedAddReview(adapter.cmd, adapter.opts) {
		return
	}
	source := envelope.Source
	source.Skill, source.WebSkill = nil, nil
	view := domain.PackageEnvelope{Manifest: domain.PluginManifest{Name: envelope.Manifest.Name, Version: envelope.Manifest.Version}, Source: source, TreeDigest: envelope.TreeDigest, ManifestDigest: envelope.ManifestDigest}
	view.MCP.Servers = map[string]domain.MCPServer{}
	for name, server := range envelope.MCP.Servers {
		view.MCP.Servers[name] = domain.MCPServer{Name: name, Type: server.Type}
	}
	if adapter.opts.dependencyReviews == nil {
		adapter.opts.dependencyReviews = map[string]savedDependencyReview{}
	}
	adapter.opts.dependencyReviews[action.Alias+"\x00"+action.ClientID] = savedDependencyReview{envelope: view}
}

func recordSavedAddPlan(opts *options, action dependencyAction, plan installer.Plan) {
	key := action.Alias + "\x00" + action.ClientID
	if review, found := opts.dependencyReviews[key]; found {
		review.result = facadePlanAddResult(plan, review.envelope)
		opts.dependencyReviews[key] = review
	}
}

func savedAddReviewApp(cmd *cobra.Command, app App, opts *options, yes bool) (App, bool, error) {
	if (yes && strings.TrimSpace(opts.target) == "") || !app.Terminal || opts.dryRun || !wantsSavedAddReview(cmd, opts) || len(opts.dependencyReviews) == 0 || (app.Prompter == nil && app.PromptFactory == nil) {
		return app, false, nil
	}
	selected, err := withPrompter(cmd, app, opts)
	if err != nil {
		if yes && errors.Is(err, prompt.ErrPromptUnavailable) {
			// Rich review is optional once the caller has established consent.
			return app, false, nil
		}
		return app, false, err
	}
	rich, ok := selected.Prompter.(interface{ RichReview() bool })
	return selected, ok && rich.RichReview(), nil
}

func renderDependencyApplyReview(cmd *cobra.Command, app App, opts *options, request dependencySyncRequest, rich bool) error {
	if !rich {
		return renderDependencyConfirmation(cmd, opts, request.prepared)
	}
	if err := renderDependencyTransitions(cmd, request.prepared); err != nil {
		return err
	}
	if err := renderDependencySelection(cmd, opts); err != nil {
		return err
	}
	writer := &planWriter{writer: reviewWriter(cmd, app)}
	rendered := map[string]bool{}
	for _, action := range request.prepared {
		review, found := opts.dependencyReviews[action.Alias+"\x00"+action.ClientID]
		if !found {
			_, _ = fmt.Fprintln(writer, humanDependencyPlanLine(action))
			continue
		}
		if rendered[action.Alias] {
			continue
		}
		rendered[action.Alias] = true
		var results []usecase.AddResult
		for _, selected := range request.prepared {
			if selected.Alias == action.Alias {
				if peer, ok := opts.dependencyReviews[selected.Alias+"\x00"+selected.ClientID]; ok {
					results = append(results, peer.result)
				}
			}
		}
		if err := renderInstallReview(writer, review.envelope, results); err != nil {
			return err
		}
	}
	return writer.err
}

func confirmDependencyApply(cmd *cobra.Command, app App, opts *options, yes, rich bool) (bool, error) {
	if yes || !rich {
		return confirmDependencySync(cmd, app, opts, yes)
	}
	if err := cmd.Context().Err(); err != nil {
		return false, err
	}
	answer, err := app.Prompter.Confirm(cmd.Context(), prompt.ConfirmationRequest{Title: "Apply this plan?", Default: strings.TrimSpace(opts.target) == ""})
	if err != nil {
		if errors.Is(err, prompt.ErrPromptCanceled) {
			message := "No installation changes made."
			if opts.retryAttempt > 0 {
				message = "No additional installation changes made. Earlier results still apply."
			}
			_, writeErr := fmt.Fprintln(cmd.OutOrStdout(), message)
			return false, errors.Join(err, writeErr)
		}
		return false, err
	}
	if err := cmd.Context().Err(); err != nil {
		return false, err
	}
	if !answer.Accepted {
		_, err := fmt.Fprintln(cmd.OutOrStdout(), "No changes made.")
		return false, declinedInstallResult(opts, err)
	}
	return true, nil
}

func renderDependencySelection(cmd *cobra.Command, opts *options) error {
	selected := opts.installSelection
	if selected == nil {
		return nil
	}
	writer := &planWriter{writer: cmd.OutOrStdout()}
	_, _ = fmt.Fprintf(writer, "Scope: %s\n", selected.Scope)
	if selected.ProjectRoot != "" {
		_, _ = fmt.Fprintf(writer, "Project: %s\n", selected.ProjectRoot)
	}
	_, _ = fmt.Fprintf(writer, "Manifest: %s\nLock: %s\n", selected.ManifestPath, selected.LockPath)
	return writer.err
}
