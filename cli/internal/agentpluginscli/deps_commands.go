package agentpluginscli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/atomicfile"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/environmentstore"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/processlock"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environmentapp"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

func newDepsCommand(app App, opts *options) *cobra.Command {
	command := &cobra.Command{Use: "deps", Short: "Manage the portable dependency environment"}
	var locked, yes bool
	command.AddCommand(newDependencyInitCommand(app, opts), newDependencyLockCommand(app, opts, false), newDependencyLockCommand(app, opts, true), newDependencyStatusCommand(app, opts), newDependencySyncCommand(app, opts, &locked, &yes))
	command.AddCommand(newDependencyTransferCommand(app, opts, "export"), newDependencyTransferCommand(app, opts, "import"), newDependencyTreeCommand(app, opts), newDependencyRecoverCommand(app, opts, &yes))
	command.AddCommand(newDependencyCheckCommand(app, opts), newDependencySBOMCommand(app, opts))
	return command
}

func validateDepsOptions(opts *options) error {
	return validateEnvironmentOptions("deps", opts)
}

func validateEnvironmentOptions(command string, opts *options) error {
	if opts.target != "" {
		return fmt.Errorf("%s uses uap.toml targets only; inherited --target is not allowed", command)
	}
	return validateCommonOptions(opts)
}

type dependencyLockResult struct {
	Manifest environment.Requirements `json:"-"`
	Lock     environment.Lock         `json:"lock"`
	LockPath string                   `json:"-"`
	Changed  bool                     `json:"changed"`
	DryRun   bool                     `json:"dry_run"`
}

func runDependencyLock(ctx context.Context, app App, opts *options, updateAlias string, allowWrite bool) (dependencyLockResult, error) {
	if err := requireDependencyMutationReady(app); err != nil {
		return dependencyLockResult{}, err
	}
	if err := app.preflightProjectDependencyTargets(); err != nil {
		return dependencyLockResult{}, err
	}
	if allowWrite && !opts.dryRun {
		release, lockErr := processlock.Lock{Path: app.EnvironmentLockPath}.Acquire(ctx)
		if lockErr != nil {
			return dependencyLockResult{}, lockErr
		}
		defer func() { _ = release() }()
	}
	if err := requireDependencyLockRecoveryClear(ctx, app); err != nil {
		return dependencyLockResult{}, err
	}
	manifestPath, lockPath := app.dependencyPaths()
	manifestBefore, manifestReadErr := readDependencyDocument(manifestPath, maxDependencyManifestBytes)
	if manifestReadErr != nil {
		return dependencyLockResult{}, manifestReadErr
	}
	lockBefore, lockReadErr := readDependencyDocument(lockPath, maxDependencyLockBytes)
	if os.IsNotExist(lockReadErr) {
		lockBefore = nil
	} else if lockReadErr != nil {
		return dependencyLockResult{}, lockReadErr
	} else if lockBefore == nil {
		lockBefore = []byte{}
	}
	requirements, err := readDependencyManifestBytes(manifestPath, manifestBefore)
	if err != nil {
		return dependencyLockResult{}, err
	}
	if err := validateDependencyTargets(app, requirements); err != nil {
		return dependencyLockResult{}, err
	}
	preview, cleanup, err := dependencyPreviewApp(app, opts)
	if err != nil {
		return dependencyLockResult{}, err
	}
	defer cleanup()
	app = preview
	requirements, previous, locked, err := resolveDependencyLock(ctx, app, opts, requirements, lockBefore, updateAlias)
	if err != nil {
		return dependencyLockResult{}, err
	}
	hadPrevious := previous.LockVersion != 0
	changed := !hadPrevious || !equalDependencyLock(previous, locked)
	if allowWrite && !opts.dryRun {
		if err := publishResolvedDependencyLock(ctx, app, manifestPath, lockPath, manifestBefore, lockBefore, locked, changed); err != nil {
			return dependencyLockResult{}, err
		}
	} else if err := checkDependencyLockInputs(manifestPath, lockPath, manifestBefore, lockBefore); err != nil {
		return dependencyLockResult{}, err
	}
	return dependencyLockResult{Manifest: requirements, Lock: locked, LockPath: lockPath, Changed: changed, DryRun: opts.dryRun}, nil
}

func checkDependencyLockInputs(manifestPath, lockPath string, manifestBefore, lockBefore []byte) error {
	for _, input := range []struct {
		path   string
		before []byte
	}{{manifestPath, manifestBefore}, {lockPath, lockBefore}} {
		intent := environmentapp.Intent{ManifestPath: input.path, LockPath: input.path, ManifestBytes: input.before, LockBytes: input.before}
		if err := intent.Check(dependencyIntentFiles{}); err != nil {
			return fmt.Errorf("%s changed during lock resolution; rerun deps lock: %w", filepath.Base(input.path), err)
		}
	}
	return nil
}

func publishResolvedDependencyLock(ctx context.Context, app App, manifestPath, lockPath string, manifestBefore, lockBefore []byte, locked environment.Lock, changed bool) error {
	if err := checkDependencyLockInputs(manifestPath, lockPath, manifestBefore, lockBefore); err != nil {
		return err
	}
	// Preflight the complete candidate before hydrating immutable storage.
	// Otherwise an oversized generated lock can fail after durable side effects.
	var candidate []byte
	if changed {
		var err error
		candidate, err = encodeDependencyLockBytes(locked)
		if err != nil {
			return err
		}
	}
	if err := ensureDependencyStore(ctx, app, locked); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := checkDependencyLockInputs(manifestPath, lockPath, manifestBefore, lockBefore); err != nil {
		return err
	}
	if changed {
		return atomicfile.Write(lockPath, candidate, 0o600)
	}
	return nil
}

func requireDependencyLockRecoveryClear(ctx context.Context, app App) error {
	if app.Installer == nil {
		return nil
	}
	view, err := app.Installer.Inspect(ctx)
	if err != nil {
		return err
	}
	if view.Recovery.Required {
		return installer.ErrRecoveryRequired
	}
	return nil
}

func derefLock(lock *environment.Lock) environment.Lock {
	if lock == nil {
		return environment.Lock{}
	}
	return *lock
}

func decodeCompatibleDependencyLockBytes(body []byte, requirements environment.Requirements) (environment.Lock, error) {
	return decodeDependencyLockBytes(body, requirements, true)
}

func equalDependencyLock(left, right environment.Lock) bool {
	leftBody, _ := jsonMarshal(left)
	rightBody, _ := jsonMarshal(right)
	return string(leftBody) == string(rightBody)
}

func jsonMarshal(value any) ([]byte, error) {
	return json.Marshal(value)
}

func dependencyPreviewApp(app App, opts *options) (App, func(), error) {
	noop := func() {}
	closeSnapshots := noop
	if app.dependencySnapshots == nil {
		app.dependencySnapshots = &dependencySnapshotCache{snapshots: map[dependencySnapshotKey]domain.PackageSnapshot{}}
		closeSnapshots = app.dependencySnapshots.close
	}
	if !opts.dryRun {
		return app, closeSnapshots, nil
	}
	root, err := os.MkdirTemp("", "uap-dependency-preview-")
	if err != nil {
		closeSnapshots()
		return app, noop, err
	}
	cleanup := func() {
		closeSnapshots()
		_ = os.RemoveAll(root)
	}
	if app.SecurityEvaluatorForDryRun != nil {
		app.SecurityEvaluator = app.SecurityEvaluatorForDryRun(root)
	}
	if app.DirectoryClientForDryRun != nil {
		app.DirectoryClient, err = app.DirectoryClientForDryRun(root)
		if err != nil {
			cleanup()
			return app, noop, err
		}
	}
	if app.SourceAcquirerForDryRun != nil {
		app.SourceAcquirer = app.SourceAcquirerForDryRun(root)
	}
	if app.Installer != nil {
		app.Installer, err = app.Installer.WithTemporaryRoot(root)
		if err != nil {
			cleanup()
			return app, noop, err
		}
	}
	return app, cleanup, nil
}

func renderJSON(writer io.Writer, value any) error {
	encoder := json.NewEncoder(writer)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

func ensureDependencyStore(ctx context.Context, app App, lock environment.Lock) error {
	store := app.dependencyStore()
	for _, pkg := range lock.Packages {
		if _, err := store.Get(ctx, pkg.DigestAlgorithm, pkg.TreeDigest); err == nil {
			continue
		} else if !errors.Is(err, environmentstore.ErrMissing) {
			return err
		}
		loaded, err := materializeLockedPackage(ctx, app, pkg, true, nil)
		if err != nil {
			return err
		}
		if loaded.cleanup != nil {
			_ = loaded.cleanup()
		}
	}
	return nil
}

func renderDependencyLock(cmd *cobra.Command, opts *options, result dependencyLockResult) error {
	if opts.format == "json" {
		return renderJSON(cmd.OutOrStdout(), result)
	}
	state := "unchanged"
	if result.Changed {
		state = "updated"
	}
	_, err := fmt.Fprintf(cmd.OutOrStdout(), "Dependency lock %s: %d packages, manifest %s\n", state, len(result.Lock.Packages), result.Lock.ManifestDigest)
	return err
}

type dependencyAction = environment.PreparedBinding

func initializeDependencies(cmd *cobra.Command, app App, opts *options) error {
	manifest, _ := app.dependencyPaths()
	if _, err := os.Lstat(manifest); err == nil {
		return fmt.Errorf("%s already exists; init never rewrites it", manifest)
	} else if !os.IsNotExist(err) {
		return err
	}
	if opts.dryRun {
		return renderJSON(cmd.OutOrStdout(), map[string]any{"dry_run": true, "action": "create_manifest"})
	}
	if err := os.MkdirAll(filepath.Dir(manifest), 0o700); err != nil {
		return err
	}
	if err := writeInitialDependencyManifest(manifest); err != nil {
		return err
	}
	if opts.format == "json" {
		return renderJSON(cmd.OutOrStdout(), map[string]any{"created": true, "manifest_path": manifest})
	}
	_, err := fmt.Fprintf(cmd.OutOrStdout(), "Created %s\nNext: edit dependencies and targets, then run deps lock.\n", manifest)
	return err
}

func validateDependencyTargets(app App, requirements environment.Requirements) error {
	if err := validateDependencyTargetScopes(app, requirements); err != nil {
		return err
	}
	for target := range requirements.Targets {
		if !supportsDependencyTarget(app, target) {
			return fmt.Errorf("unsupported dependency target %q; supported targets: %v", target, supportedDependencyTargets(app))
		}
	}
	return nil
}

// Scope qualification is registry policy, independent of installer availability.
// Read-only integrity inspection needs this policy without installation services.
func validateDependencyTargetScopes(app App, requirements environment.Requirements) error {
	for target := range requirements.Targets {
		supported := installer.ClientScopeSupported(app.ClientRegistry, target, app.scope())
		if app.scope() == domain.ScopeProject && !supported {
			return fmt.Errorf("%s does not support project scope", target)
		}
		if definition, ok := domain.ClientDefinitionFor(domain.ClientID(target)); ok && (definition.PlansWithoutHostPresence || definition.Traits.RequiresPersonalMappingForPrepare) {
			return fmt.Errorf("%s is prepared manually and cannot be a saved dependency target; use agentplugins add <source> --target %s (not saved)", definition.DisplayName, publicCLITargetName(domain.ClientID(target)))
		}
		if !supported {
			return fmt.Errorf("unsupported dependency target %q in %s scope", target, app.scope())
		}
	}
	return nil
}

func resolveDependencyLock(ctx context.Context, app App, opts *options, requirements environment.Requirements, lockBefore []byte, updateAlias string) (environment.Requirements, environment.Lock, environment.Lock, error) {
	var err error
	var previous environment.Lock
	if lockBefore != nil {
		previous, err = decodeCompatibleDependencyLockBytes(lockBefore, requirements)
		if err != nil {
			return requirements, environment.Lock{}, environment.Lock{}, err
		}
	}
	if err := canonicalizeRequirementsFromLock(&requirements, previous); err != nil {
		return requirements, environment.Lock{}, environment.Lock{}, err
	}
	requirements, err = app.canonicalizeDependencyRequirements(ctx, requirements)
	if err != nil {
		return requirements, environment.Lock{}, environment.Lock{}, err
	}
	seed := previous
	if updateAlias == "" {
		seed, err = seedMissingContinuationPins(ctx, app, requirements, previous)
		if err != nil {
			return requirements, environment.Lock{}, environment.Lock{}, err
		}
	}
	locked, err := (dependencyResolver{app: app, dryRun: opts.dryRun, requirements: requirements}).resolveLock(ctx, seed, updateAlias)
	if err != nil {
		return requirements, environment.Lock{}, environment.Lock{}, err
	}
	if err := verifyRecoveredContinuationPins(seed.Packages[len(previous.Packages):], locked); err != nil {
		return requirements, environment.Lock{}, environment.Lock{}, err
	}
	return requirements, previous, locked, nil
}

func newDependencyRecoverCommand(app App, opts *options, yes *bool) *cobra.Command {
	recovery := &cobra.Command{
		Use: "recover", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
			app, scopeErr := app.forOptions(opts)
			if scopeErr != nil {
				return scopeErr
			}
			if err := validateDepsOptions(opts); err != nil {
				return err
			}
			return runDependencyRecover(cmd, app, opts, *yes)
		},
	}
	recovery.Flags().BoolVar(yes, "yes", false, "confirm the complete preflighted recovery without an interactive prompt")
	return recovery
}

func supportedDependencyTargets(app App) []string {
	out := []string{}
	for _, target := range domain.SupportedClientIDs() {
		if supportsDependencyTarget(app, string(target)) {
			out = append(out, string(target))
		}
	}
	return out
}

// Saved qualification is narrower than SDK adapter registration. The SDK keeps
// all explicitly registered legacy capabilities; this flow admits only the
// owner's qualified dependency targets.
func supportsDependencyTarget(app App, target string) bool {
	return app.Installer != nil && installer.ClientScopeSupported(app.ClientRegistry, target, app.scope())
}
