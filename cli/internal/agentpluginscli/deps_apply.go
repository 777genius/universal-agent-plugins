package agentpluginscli

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"slices"

	"github.com/spf13/cobra"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environmentapp"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

type dependencySyncRequest struct {
	requirements      environment.Requirements
	lock              environment.Lock
	intent            environmentapp.Intent
	prepared          []dependencyAction
	detected          map[domain.ClientID]domain.DetectedClient
	consent           map[string]bool
	aliases           []string
	targets           []string
	attestation       *environment.Attestation
	repairOnly        bool
	removalOnly       bool
	policyFingerprint string
	continuation      *installer.PreparedContinuation
}

func dependencyActions(view installer.Inspection, requirements environment.Requirements, lock environment.Lock, environmentIDs ...string) ([]dependencyAction, error) {
	observations, err := environment.ObserveForEnvironment(view, selectedEnvironmentID(environmentIDs))
	if err != nil {
		return nil, err
	}
	prepared, err := (environment.Coordinator{EnvironmentID: selectedEnvironmentID(environmentIDs)}).PrepareSync(requirements, lock, observations)
	return prepared.Bindings, err
}

func runDependencySync(cmd *cobra.Command, app App, opts *options, lockedOnly, yes bool) error {
	return runDependencySyncConverge(cmd, app, opts, lockedOnly, yes, nil)
}

// dependencyConverge runs after the manifest and lock candidate is validated
// but before any planned action is derived, so a fail-closed candidate refusal
// can never race a converge-side repair write.
type dependencyConverge func(app App, recheck func() error) (bool, error)

func runDependencySyncConverge(cmd *cobra.Command, app App, opts *options, lockedOnly, yes bool, converge dependencyConverge) error {
	if err := requireDependencyMutationReady(app); err != nil {
		return err
	}
	if app.Installer == nil {
		return errors.New("typed SDK installer is unavailable")
	}
	if err := requireDependencyRecoveryClear(cmd, app); err != nil {
		return err
	}
	preview, cleanup, previewErr := dependencyPreviewApp(app, opts)
	if previewErr != nil {
		return previewErr
	}
	defer cleanup()
	app = preview
	stop := startCommandActivity(cmd, app, opts, "Resolving and verifying dependencies")
	request, err := prepareDependencySyncCandidate(cmd, app, opts, lockedOnly)
	stop()
	if err != nil {
		return err
	}
	// The opt-in gate runs after complete lock resolution and before
	// convergence repairs or any managed client mutation.
	policyFingerprint, err := evaluateLocalDependencyPolicy(cmd.Context(), app, opts.dependencyPolicyFile, request.lock)
	if err != nil {
		return err
	}
	request.policyFingerprint = policyFingerprint
	if converge != nil {
		recheck := func() error {
			if err := request.checkInputs(); err != nil {
				return err
			}
			return request.recheckDependencyPolicy(cmd.Context(), app, opts.dependencyPolicyFile)
		}
		proceed, convergeErr := converge(app, recheck)
		if convergeErr != nil || !proceed {
			return convergeErr
		}
	}
	state, err := app.Installer.Inspect(cmd.Context())
	if err != nil {
		return err
	}
	actions, err := dependencyActions(state, request.requirements, request.lock, app.environmentID())
	if err != nil {
		if cmd.Name() == "sync" {
			return earlyForeignBinding(app, err)
		}
		return err
	}
	if err := validateDependencyRemovals(opts, actions); err != nil {
		return err
	}
	return runDependencySyncApply(cmd, app, opts, request, actions, yes)
}

// requireDependencyRecoveryClear rejects a pending recovery transaction before
// any sync planning touches the environment.
func requireDependencyRecoveryClear(cmd *cobra.Command, app App) error {
	view, err := app.Installer.Inspect(cmd.Context())
	if err != nil {
		return err
	}
	if view.Recovery.Required {
		return installer.ErrRecoveryRequired
	}
	return nil
}

// runDependencySyncApply detects clients, preflights the planned actions and
// either renders the dry-run plan or applies the converged sync.
func runDependencySyncApply(cmd *cobra.Command, app App, opts *options, request dependencySyncRequest, actions []dependencyAction, yes bool) error {
	stop := startCommandActivity(cmd, app, opts, "Detecting target agents")
	detected, err := detectDependencyClients(cmd.Context(), app)
	stop()
	if err != nil {
		return err
	}
	consent := map[string]bool{}
	prepared, err := preflightDependencyActions(cmd, app, opts, actions, detected, consent)
	if err != nil {
		return err
	}
	if opts.dryRun {
		return renderDependencySync(cmd, opts, prepared, true)
	}
	request.prepared = prepared
	request.detected = detected
	request.consent = consent
	return applyDependencySync(cmd, app, opts, request, yes)
}

func renderDependencySync(cmd *cobra.Command, opts *options, actions []dependencyAction, dryRun bool) error {
	if opts.format == "json" {
		data := map[string]any{"schema_version": outputSchemaVersion, "command": cmd.CommandPath(), "result": outputResultSuccess, "actions": dependencyActionOutput(actions, opts.dependencyComponents), "dry_run": dryRun, "scope": opts.scope, "scope_selection_reason": scopeSelectionReason(cmd, opts)}
		if opts.installSelection != nil {
			data["selection"] = opts.installSelection
		}
		if opts.environmentOutput != nil {
			data["environment"] = opts.environmentOutput
			return writeJSONResult(cmd.OutOrStdout(), "add", "success", data)
		}
		return renderJSON(cmd.OutOrStdout(), data)
	}
	if err := renderDependencyTransitions(cmd, actions); err != nil {
		return err
	}
	if err := renderDependencySelection(cmd, opts); err != nil {
		return err
	}
	for _, action := range actions {
		if _, err := fmt.Fprintln(cmd.OutOrStdout(), humanDependencyPlanLine(action)); err != nil {
			return err
		}
	}
	return renderDependencyComponents(cmd, opts, actions)
}

func applyDependencySync(cmd *cobra.Command, app App, opts *options, request dependencySyncRequest, yes bool) error {
	opts.dependencyProgressShown = false
	prepared, detected := request.prepared, request.detected
	var actions []dependencyAction
	app, richReview, err := savedAddReviewApp(cmd, app, opts, yes)
	if err != nil {
		return err
	}
	if err := renderDependencyApplyReview(cmd, app, opts, request, richReview); err != nil {
		return err
	}
	if dependencySyncUnchanged(cmd.Context(), app, request) {
		return renderDependencyResults(cmd, opts, prepared, nil, nil)
	}
	confirmed, err := confirmDependencyApply(cmd, app, opts, yes, richReview)
	if err != nil || !confirmed {
		return err
	}
	if !yes && app.Terminal && opts.format == "human" {
		if _, err := fmt.Fprintln(&planWriter{writer: cmd.OutOrStdout()}, "\nChanges confirmed."); err != nil {
			return err
		}
	}
	app, progress, stop := beginDependencyApplyProgress(cmd, app, opts, prepared)
	defer stop()
	adapter := &dependencyInstaller{app: app, opts: opts, detected: detected, cmd: cmd, consent: request.consent, trustAliases: explicitAddAliases(cmd, request.aliases), continuation: request.continuation}
	attachDependencyProgress(adapter, progress)
	checked := func(ctx context.Context) error {
		if err := request.checkInputs(); err != nil {
			return err
		}
		if err := request.recheckDependencyPolicy(ctx, app, opts.dependencyPolicyFile); err != nil {
			return err
		}
		actions, err = request.recheck(cmd, app, opts)
		if err == nil && !reflect.DeepEqual(actions, prepared) {
			return installer.ErrPlanChanged
		}
		return err
	}
	applied, applyErr := applyPreparedDependencies(cmd.Context(), app, &request, adapter, checked)
	finishDependencyProgress(progress, prepared, applied.Outcomes, applyErr)
	if progress != nil {
		opts.dependencyProgressShown = !progress.board.outputFailed
	}
	stop()
	app.finishInstall(opts, cmd.CommandPath(), appliedAgentItems(prepared, applied.Outcomes, applyErr))
	renderErr := renderDependencyAppliedResults(cmd, app, opts, request, applied, applyErr)
	if applyErr != nil {
		cause := fmt.Errorf("dependency sync stopped; inspect binding results and next actions: %w", applyErr)
		return errors.Join(humanInstallApplyError(opts.format, opts.installResult, cause), installOutputError(renderErr))
	}
	return renderErr
}

func detectDependencyClients(ctx context.Context, app App) (map[domain.ClientID]domain.DetectedClient, error) {
	clients, err := app.Detector.Detect(ctx)
	if err != nil {
		return nil, err
	}
	detected := map[domain.ClientID]domain.DetectedClient{}
	for _, client := range clients {
		client.Surfaces = slices.Clone(client.Surfaces)
		detected[client.ClientID] = client
	}
	return detected, nil
}

func (app App) canonicalizeDependencySyncRequirements(ctx context.Context, requirements environment.Requirements, lockPath string, lockedOnly bool) (environment.Requirements, error) {
	readLock := readCompatibleDependencyLock
	if lockedOnly {
		readLock = readDependencyLock
	}
	lock, err := readLock(lockPath, requirements)
	if err == nil {
		if err := canonicalizeRequirementsFromLock(&requirements, lock); err != nil {
			return environment.Requirements{}, err
		}
	} else if lockedOnly || !os.IsNotExist(err) {
		return environment.Requirements{}, fmt.Errorf("read dependency lock: %w", err)
	}
	return app.canonicalizeDependencyRequirements(ctx, requirements)
}

func requireDependencyMutationReady(app App) error {
	if err := app.checkProjectNamespace(); err != nil {
		return err
	}
	if guard, ok := app.StateStore.(interface{ RequireMutationReady() error }); ok {
		return guard.RequireMutationReady()
	}
	return nil
}

func dependencySyncUnchanged(ctx context.Context, app App, request dependencySyncRequest) bool {
	if request.continuation != nil {
		return false
	}
	for _, action := range request.prepared {
		if action.Action != environment.ActionUnchanged {
			return false
		}
		if action.Package != nil {
			if _, err := app.dependencyStore().Get(ctx, action.Package.DigestAlgorithm, action.Package.TreeDigest); err != nil {
				return false
			}
		}
	}
	return !request.intent.Pending()
}

func validateDependencyRemovals(opts *options, actions []dependencyAction) error {
	if !opts.externalUninstalled {
		return nil
	}
	for _, action := range actions {
		if action.Action == environment.ActionRemove {
			return nil
		}
	}
	return errors.New("--external-uninstalled requires at least one removal")
}

func renderDependencyConfirmation(cmd *cobra.Command, opts *options, prepared []dependencyAction) error {
	if opts.format == "human" {
		if err := renderDependencySync(cmd, opts, prepared, false); err != nil {
			return err
		}
	}
	if opts.externalUninstalled {
		removals := 0
		for _, action := range prepared {
			if action.Action == environment.ActionRemove {
				removals++
				if opts.format == "human" {
					_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Attest external uninstall: %s/%s\n", action.Alias, action.ClientID)
				}
			}
		}
		if removals == 0 {
			return errors.New("--external-uninstalled requires at least one removal")
		}
	}
	return nil
}

func (request dependencySyncRequest) checkInputs() error {
	return request.intent.Check(dependencyIntentFiles{})
}

func prepareDependencySyncCandidate(cmd *cobra.Command, app App, opts *options, lockedOnly bool) (dependencySyncRequest, error) {
	return prepareDependencySyncCandidateContext(cmd.Context(), app, opts, lockedOnly)
}

func prepareDependencySyncCandidateContext(ctx context.Context, app App, opts *options, lockedOnly bool) (dependencySyncRequest, error) {
	manifestPath, lockPath := app.dependencyPaths()
	manifestBytes, err := readDependencyDocument(manifestPath, maxDependencyManifestBytes)
	if err != nil {
		return dependencySyncRequest{}, err
	}
	requirements, err := readDependencyManifestBytes(manifestPath, manifestBytes)
	if err != nil {
		return dependencySyncRequest{}, err
	}
	if err := validateDependencyTargets(app, requirements); err != nil {
		return dependencySyncRequest{}, err
	}
	lockBytes, err := readDependencyDocument(lockPath, maxDependencyLockBytes)
	if err != nil && !os.IsNotExist(err) {
		return dependencySyncRequest{}, err
	}
	if os.IsNotExist(err) {
		lockBytes = nil
	}
	var previous environment.Lock
	if len(lockBytes) > 0 {
		previous, err = decodeDependencyLockBytes(lockBytes, requirements, !lockedOnly)
		if err != nil {
			return dependencySyncRequest{}, err
		}
		if err := canonicalizeRequirementsFromLock(&requirements, previous); err != nil {
			return dependencySyncRequest{}, err
		}
	}
	requirements, lock, err := resolveDependencySyncCandidate(ctx, app, opts, requirements, previous, lockedOnly)
	if err != nil {
		return dependencySyncRequest{}, err
	}
	candidateLock, err := json.MarshalIndent(lock, "", "  ")
	if err != nil {
		return dependencySyncRequest{}, err
	}
	candidateLock = append(candidateLock, '\n')
	if equalDependencyLock(previous, lock) {
		candidateLock = lockBytes
	}

	return dependencySyncRequest{requirements: requirements, lock: lock, intent: environmentapp.Intent{ManifestPath: manifestPath, LockPath: lockPath, ManifestBytes: manifestBytes, LockBytes: lockBytes, CandidateLock: candidateLock}}, nil

}

func (request dependencySyncRequest) recheck(cmd *cobra.Command, app App, opts *options) ([]dependencyAction, error) {
	var actions []dependencyAction
	requirements, lock, detected := request.requirements, request.lock, request.detected
	if request.continuation != nil {
		if err := request.continuation.Recheck(cmd.Context()); err != nil {
			return nil, err
		}
		app.continuationPreview = request.continuation
	}
	state, err := app.inspectDependencyInstaller(cmd.Context())
	if err != nil {
		return nil, err
	}
	if len(request.aliases) > 0 {
		var observed []environment.BindingObservation
		observed, err = environment.ObserveForEnvironment(state, app.environmentID())
		if err == nil {
			var selected environment.PreparedSync
			selected, err = (environment.Coordinator{EnvironmentID: app.environmentID()}).PrepareSyncForTargets(requirements, lock, observed, request.aliases, request.attestation, request.targets)
			actions = selected.Bindings
		}
	} else {
		actions, err = dependencyActions(state, requirements, lock, app.environmentID())
	}
	if err != nil {
		return nil, err
	}
	actions, err = reviewedSavedAddActions(cmd, app, opts, request.targets, reviewedSavedUpdateProjections(cmd, app, state, actions))
	if err != nil {
		return nil, err
	}
	actions, err = preflightDependencyActions(cmd, app, opts, actions, detected, request.consent)
	if err != nil {
		return nil, fmt.Errorf("dependency sync changed after preflight: %w", err)
	}
	return actions, nil
}

func (request dependencySyncRequest) selectedLock() environment.Lock {
	return environmentapp.SelectedLock(request.lock, request.aliases)
}

func confirmDependencySync(cmd *cobra.Command, app App, opts *options, yes bool) (bool, error) {
	if !yes && app.Terminal && opts.format == "human" {
		reader := bufio.NewReader(cmd.InOrStdin())
		confirmed, promptErr := promptYesNo(cmd.Context(), reader, cmd.OutOrStdout(), cmd.ErrOrStderr(), "Apply these changes? [y/N]")
		if promptErr != nil {
			return false, promptErr
		}
		if !confirmed {
			_, err := fmt.Fprintln(cmd.OutOrStdout(), "No changes made.")
			return false, declinedInstallResult(opts, err)
		}
		yes = confirmed
	}
	if !yes {
		return false, errors.New("dependency sync requires --yes or explicit interactive confirmation")
	}

	return true, nil
}
