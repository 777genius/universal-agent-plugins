package agentpluginscli

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/spf13/cobra"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/contentguard"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/environmentstore"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/packagedigest"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

func loadStoredDependencySnapshot(ctx context.Context, app App, snapshot domain.PackageSnapshot, locked environment.LockedPackage, recorded *domain.RecordedDirectoryRelease, operation ...domain.DirectoryOperation) (loadedPackage, error) {
	pkg := environmentstore.Package{Root: snapshot.Root, Metadata: environmentstore.Metadata{TreeDigest: snapshot.TreeDigest, DigestAlgorithm: snapshot.DigestAlgorithm, ExecutableFiles: snapshot.ExecutableFiles}}
	loaded, err := loadStoredDependency(ctx, app, pkg, locked, recorded, operation...)
	if err != nil {
		if cleanupErr := packagedigest.Remove(snapshot); cleanupErr != nil {
			err = errors.Join(err, fmt.Errorf("%w: %w", errDependencySnapshotCleanup, cleanupErr))
		}
		return loadedPackage{}, err
	}
	loaded.cleanup = func() error { return packagedigest.Remove(snapshot) }
	return loaded, nil
}

func loadStoredDependency(ctx context.Context, app App, pkg environmentstore.Package, locked environment.LockedPackage, recorded *domain.RecordedDirectoryRelease, operation ...domain.DirectoryOperation) (loadedPackage, error) {
	// A stored snapshot may predate the content guard, so a cache hit is checked
	// like a fresh acquisition. Removal never reaches this loader.
	if err := contentguard.Check(pkg.Root); err != nil {
		return loadedPackage{}, err
	}
	pkg.Metadata.Source = identityFromLocked(locked)
	input := domain.LoadInput{SnapshotRoot: pkg.Root, TreeDigest: pkg.Metadata.TreeDigest,
		ExecutableFiles: append([]string{}, pkg.Metadata.ExecutableFiles...), Source: pkg.Metadata.Source}
	envelope, err := app.loadStandardEnvelope(ctx, input)
	if err != nil {
		return loadedPackage{}, err
	}
	if _, err := packageDependencyFacts(envelope); err != nil {
		return loadedPackage{}, err
	}
	if err := validateDependencyPinEnvelope(locked, envelope); err != nil {
		return loadedPackage{}, err
	}
	var assessment *domain.SecurityAssessment
	if app.SecurityEvaluator != nil {
		result, securityErr := app.SecurityEvaluator.Evaluate(ctx, domain.SecurityEvaluationInput{
			SnapshotRoot: pkg.Root, TreeDigest: envelope.TreeDigest, ManifestDigest: envelope.ManifestDigest,
			Commands: envelope.Commands, PluginName: envelope.Manifest.Name, FormatID: envelope.FormatID,
		})
		if securityErr != nil {
			return loadedPackage{}, fmt.Errorf("security assessment failed before dependency sync: %w", securityErr)
		}
		assessment = &result
	}
	origin, directory := lockedPackageOrigin(locked)
	return verifyLockedDirectory(ctx, app, loadedPackage{envelope: envelope, security: assessment, origin: origin, directory: directory}, locked, recorded, operation...)
}

func preflightDependencyActions(cmd *cobra.Command, app App, opts *options, actions []dependencyAction, detected map[domain.ClientID]domain.DetectedClient, consent ...map[string]bool) ([]dependencyAction, error) {
	adapter := &dependencyInstaller{app: app, opts: opts, detected: detected, cmd: cmd, trustAliases: explicitAddAliases(cmd, dependencyActionAliases(actions)), removalOnly: cmd != nil && cmd.Name() == "remove", repairOnly: cmd != nil && cmd.Name() == "repair"}
	if err := adapter.preflightProjectVersions(cmd.Context(), actions); err != nil {
		return nil, err
	}
	if len(consent) > 0 {
		adapter.consent = consent[0]
	}
	return preflightDependencyAdapter(cmd.Context(), adapter, actions)
}

func preflightDependencyAdapter(ctx context.Context, adapter *dependencyInstaller, actions []dependencyAction) ([]dependencyAction, error) {
	if err := checkEnterpriseActionPolicies(ctx, adapter.app, actions, adapter.removalOnly, adapter.repairOnly); err != nil {
		return nil, err
	}
	state, err := adapter.app.StateStore.Load()
	if err != nil {
		return nil, err
	}
	populateDependencyBeforeFacts(state, actions)
	claims := map[string]string{}
	updates := map[string]*installer.PreparedOperation{}
	removalOnly := policyRemovalOnly(actions, adapter.removalOnly)
	defer closeDependencyPreviews(updates)
	for i, action := range actions {
		if action.Action == environment.ActionUnchanged {
			if err := adapter.preflightUnchangedProjection(ctx, action, removalOnly); err != nil {
				return nil, err
			}
			continue
		}
		adapter.previewUpdate = nil
		if action.Action == environment.ActionInstall {
			adapter.previewUpdate = updates[action.Alias]
		}
		prepared, err := adapter.Prepare(ctx, action)
		if err != nil {
			return nil, &dependencyPreflightError{Alias: action.Alias, ClientID: action.ClientID, Cause: err}
		}
		plan := prepared.Plan()
		if adapter.previewExternalUninstalled != nil && action.Action == environment.ActionRemove && plan.RequiresExternalUninstalled {
			adapter.previewExternalUninstalled[action.Alias+"\x00"+action.ClientID] = true
		}
		if adapter.previewPaths != nil {
			adapter.previewPaths[action.Alias+"\x00"+action.ClientID] = plan.TargetPath
		}
		adapter.recordDependencyReview(action, plan)
		actions[i].Reason = adapter.explicitAddReviewReason(action, plan)

		if action.Action == environment.ActionUpdate && updates[action.Alias] == nil {
			updates[action.Alias] = prepared
		} else {
			_ = prepared.Close()
		}
		key := action.ClientID + "\x00" + plan.TargetPath
		if previous := claims[key]; previous != "" && previous != action.Alias {
			return nil, errors.New("conflicting dependency namespace claims")
		}
		claims[key] = action.Alias
	}
	return actions, nil
}

func closeDependencyPreviews(previews map[string]*installer.PreparedOperation) {
	for _, preview := range previews {
		_ = preview.Close()
	}
}

func (adapter *dependencyInstaller) preflightUnchangedProjection(ctx context.Context, action dependencyAction, removalOnly bool) error {
	if removalOnly {
		return nil
	}
	if err := adapter.verifyUnchangedProjection(ctx, action); err != nil {
		return &dependencyPreflightError{Alias: action.Alias, ClientID: action.ClientID, Cause: err}
	}
	return nil
}

func (adapter *dependencyInstaller) verifyUnchangedProjection(ctx context.Context, action dependencyAction) error {
	if continuation := adapter.app.continuationPreview; continuation != nil && continuation.RetainsBinding(action.InstallationID, action.BindingID) {
		return nil // This exact projection was proved by the continuation.
	}
	traits := (domain.SelectedDelivery{}).EffectiveTraitsForScope(domain.ClientID(action.ClientID), adapter.app.scope())
	if !traits.RequiresActiveNativeProjection {
		return nil
	}
	prepared, err := adapter.Prepare(ctx, managementNativeRepair(action))
	if err != nil {
		return err
	}
	defer func() { _ = prepared.Close() }()
	complete, err := adapter.app.verifyDependencyProjection(ctx, prepared)
	if errors.Is(err, domain.ErrProjectionRefreshRequired) && action.Authority != nil {
		return domain.ErrProjectionPinChangeRequired
	}
	if err != nil {
		return err
	}
	if !complete {
		return errors.New("recorded binding has no complete current projection")
	}
	return nil
}

func (adapter *dependencyInstaller) preflightProjectVersions(ctx context.Context, actions []dependencyAction) error {
	if adapter.app.scope() != domain.ScopeProject && adapter.app.scope() != domain.ScopeUser {
		return nil
	}
	var targets []domain.ClientID
	for _, action := range actions {
		if action.Action == environment.ActionUnchanged {
			continue
		}
		id := domain.ClientID(action.ClientID)
		client, ok := adapter.detected[id]
		if !ok || (action.Action != environment.ActionRemove && (client.Status != domain.DetectionDetected || client.DetectionError != nil)) {
			return fmt.Errorf("target %s is not detected; nothing was changed: %w", action.ClientID, installer.ErrTargetFactsUnavailable)
		}
		if action.Action == environment.ActionInstall || action.Action == environment.ActionUpdate || dependencyRepairOperation(action.Action) {
			targets = append(targets, id)
		}
	}
	return ensureSelectedProjectVersions(ctx, adapter.app, adapter.opts, targets, adapter.detected)
}

func (adapter *dependencyInstaller) recordDependencyReview(action dependencyAction, plan installer.Plan) {
	if adapter.previewWarnings != nil {
		for _, warning := range plan.Delivery.Warnings {
			switch warning {
			case catalogSchemaOnlyWarning, catalogNotTestedWarning, catalogRuntimeNotTestedWarning:
				continue
			}
			message := reviewWarningText(warning)
			if !slices.Contains(*adapter.previewWarnings, message) {
				*adapter.previewWarnings = append(*adapter.previewWarnings, message)
			}
		}
	}
	opts := adapter.opts
	if opts.dependencyComponents == nil {
		opts.dependencyComponents = map[string][]domain.ComponentDecision{}
	}
	components := make([]domain.ComponentDecision, 0, len(plan.Delivery.Components))
	for _, component := range plan.Delivery.Components {
		components = append(components, domain.ComponentDecision{Kind: domain.ComponentKind(component.Kind), Name: component.Name, Support: domain.SupportLevel(component.Support), Reason: component.Reason, Source: component.Source, SourceName: component.SourceName, Detail: component.Detail})
	}
	opts.dependencyComponents[action.Alias+"\x00"+action.ClientID] = components
}

type dependencyInstaller struct {
	removalOnly                bool
	repairOnly                 bool
	previewExternalUninstalled map[string]bool
	previewWarnings            *[]string
	previewPaths               map[string]string
	app                        App
	opts                       *options
	detected                   map[domain.ClientID]domain.DetectedClient
	cmd                        *cobra.Command
	beforeApply                func() error
	consent                    map[string]bool
	trustAliases               []string
	previewUpdate              *installer.PreparedOperation
	operationIDs               map[string]string
	onResult                   func(environment.PreparedBinding, installer.Result)
	onPrepare                  func(environment.PreparedBinding)
	onApply                    func(environment.PreparedBinding)
	currentAction              environment.PreparedBinding
}

// explicitAddAliases limits native project trust consent to the dependency
// closure an explicit saved add installs. Sync, install and update never pass it.
func explicitAddAliases(cmd *cobra.Command, aliases []string) []string {
	if cmd == nil || cmd.Name() != "add" {
		return nil
	}
	return slices.Clone(aliases)
}

func (adapter *dependencyInstaller) Prepare(ctx context.Context, action environment.PreparedBinding) (*installer.PreparedOperation, error) {
	if adapter.onPrepare != nil {
		adapter.onPrepare(action)
	}
	if adapter.beforeApply != nil {
		if err := adapter.beforeApply(); err != nil {
			return nil, environment.Stop(err)
		}
	}
	if action.Authority != nil {
		cloned := *action.Authority
		action.Authority = &cloned
	}
	client, ok := adapter.detected[domain.ClientID(action.ClientID)]
	if !ok || (action.Action != environment.ActionRemove && (client.Status != domain.DetectionDetected || client.DetectionError != nil)) {
		return nil, fmt.Errorf("target %s is not detected; nothing was changed: %w", action.ClientID, installer.ErrTargetFactsUnavailable)
	}
	view, err := adapter.app.inspectDependencyInstaller(ctx)
	if err != nil {
		return nil, err
	}
	if view.Recovery.Required {
		return nil, installer.ErrRecoveryRequired
	}
	// A preceding target may have created the shared installation. Resolve
	// identity only from this alias's live owner receipt, never a package name.
	if err := adapter.resolvePreparedDependencyClient(ctx, view, &action, &client); err != nil {
		return nil, err
	}
	operationID := adapter.operationIDs[action.Alias+"\x00"+action.ClientID]
	if operationID == "" {
		var err error
		operationID, err = domain.NewInstallationID()
		if err != nil {
			return nil, err
		}
	}
	adapter.currentAction = action
	request := installer.Request{Scope: adapter.app.scope(), ProjectRoot: adapter.app.ProjectRoot, OperationID: operationID, Operation: installer.Operation(action.Action), ClientID: action.ClientID, ClientConfigRoot: client.ConfigRoot, ClientSurfaces: slices.Clone(client.Surfaces),
		ClientManagedPolicy:    slices.Clone(client.ManagedPolicy),
		ConfirmPluginEnable:    adapter.opts.confirmPluginEnable && action.Action == "repair",
		ClientNativeConfigRoot: dependencyNativeConfigRoot(adapter.app, client),
		ClientExecutable:       backendExecutable(client, adapter.detected, adapter.app.scope()), ClientVersion: client.Version, InstallationID: action.InstallationID,
		Selector: action.InstallationID, EnvironmentAuthority: action.Authority, ExternalUninstalled: action.Action == environment.ActionRemove && adapter.opts.externalUninstalled, ActivationComplete: action.ActivationComplete, AuthComplete: action.AuthComplete,
		ProjectTrustConsent: adapter.explicitAddTrustConsent(action)}
	if err := adapter.ensureDependencySiblingVersions(ctx, view, action.InstallationID, request.ClientID, request.Operation); err != nil {
		return nil, err
	}
	if err := adapter.populateDependencyTargets(view, action.InstallationID, &request); err != nil {
		return nil, err
	}
	if action.Action == environment.ActionRemove {
		return adapter.app.prepareDependencyInstaller(ctx, request)
	}
	recorded, err := adapter.recordedDependencyRelease(action)
	if err != nil {
		return nil, err
	}
	return adapter.prepareDependencyPackage(ctx, action, request, recorded)
}

func dependencyNativeConfigRoot(app App, client domain.DetectedClient) string {
	if _, opted := clients.As[clients.UserNativeRegistryLayout](app.ClientRegistry, client.ClientID); opted {
		return client.NativeConfigRoot
	}
	return ""
}

func (adapter *dependencyInstaller) Apply(ctx context.Context, prepared *installer.PreparedOperation) (installer.Result, error) {
	if adapter.beforeApply != nil {
		if err := adapter.beforeApply(); err != nil {
			return installer.Result{}, environment.Stop(err)
		}
	}
	if adapter.onApply != nil {
		adapter.onApply(adapter.currentAction)
	}
	result, err := adapter.app.Installer.Apply(ctx, prepared, installer.Decision{Confirmed: true})
	if adapter.onResult != nil {
		adapter.onResult(adapter.currentAction, result)
	}
	return result, err
}

// requireLockedDirectoryFeed checks the trusted signing lineage before any
// locked dependency may consult a local package cache or acquire source bytes.
// A legacy lock has no feed ID and is valid only for the legacy client.
func requireLockedDirectoryFeed(app App, locked environment.LockedPackage) error {
	source := locked.Source.Registry
	if source == nil {
		return nil
	}
	if app.DirectoryClient == nil {
		return errors.New("signed Directory is unavailable")
	}
	if source.FeedID != directoryFeedForClient(app.DirectoryClient) {
		return errors.New("signed Directory feed differs from locked source; explicit source switch required")
	}
	return nil
}

// Recheck the exact signed publication for lock restoration. Superseded releases
// may be restored, while installed-state exceptions still require live proof.
func verifyLockedDirectory(ctx context.Context, app App, loaded loadedPackage, locked environment.LockedPackage, recorded *domain.RecordedDirectoryRelease, operation ...domain.DirectoryOperation) (loadedPackage, error) {
	source := locked.Source.Registry
	if source == nil {
		return loaded, nil
	}
	if err := requireLockedDirectoryFeed(app, locked); err != nil {
		return loadedPackage{}, err
	}
	bundle, err := app.loadAuthorizedDirectory(ctx)
	if err != nil {
		return loadedPackage{}, err
	}
	var targets []domain.ClientID
	for _, target := range locked.Targets {
		targets = append(targets, domain.ClientID(target))
	}
	evidenceEnv := directoryEnvironment(nil)
	evidenceEnv.InstallerVersion = app.Version
	evidenceEnv.DependencyIdentity = deterministicDependencyIdentity(loaded.envelope, targets)
	request := domain.DirectoryResolveRequest{Selector: source.DistributionID, DesiredReleaseSequence: source.ReleaseSequence,
		Operation: domain.DirectoryInstall, Scope: app.scope(), Targets: targets, SchemaVersion: "1.0.0", InstallerVersion: app.Version,
		OS: evidenceEnv.OS, Architecture: evidenceEnv.Architecture, DependencyIdentity: evidenceEnv.DependencyIdentity}
	if recorded == nil {
		request.Purpose = domain.DirectoryResolveLockedRestore
	}
	if recorded != nil {
		request.DesiredReleaseSequence = 0
		request.Recorded = recorded
		request.Operation = domain.DirectoryRepair
		if len(operation) > 0 {
			request.Operation = operation[0]
		}
	}
	selection, err := selectDirectorySourceForPlacement(bundle.Snapshot, request)
	if err != nil {
		return loadedPackage{}, err
	}
	if selection.ProductID != source.ProductID || selection.DistributionID != source.DistributionID || selection.ReleaseSequence != source.ReleaseSequence || selection.Source.Repository != source.Repository || selection.Source.Path != source.Path || selection.Source.Revision != source.Commit || selection.TreeDigest != locked.TreeDigest || selection.ManifestDigest != locked.ManifestDigest {
		return loadedPackage{}, errors.New("signed Directory publication differs from exact lock")
	}
	_, _, _, policy := directoryRecords(bundle.Snapshot, selection)
	if policy == nil {
		return loadedPackage{}, errors.New("directory policy missing")
	}
	if err := validateDirectoryCompatibilityPolicy(*policy); err != nil {
		return loadedPackage{}, err
	}
	loaded.directory = &domain.DirectoryOrigin{ProductID: selection.ProductID, DistributionID: selection.DistributionID, DistributionKind: selection.DistributionKind, DesiredReleaseSequence: selection.ReleaseSequence, FeedID: directoryFeedForClient(app.DirectoryClient), SnapshotSchema: bundle.Snapshot.SnapshotSchemaVersion, SnapshotSequence: selection.SnapshotSequence, SnapshotDigest: bundle.Digest}
	loaded.directorySelection = &selection
	if err := applyDirectoryCompatibility(&loaded, bundle, selection, *policy, evidenceEnv, app.scope()); err != nil {
		return loadedPackage{}, err
	}
	return loaded, nil
}

// repairOwnedDependenciesOnce retains the ordinary repair command and confirmation
// policy, but uses the recorded per-binding pin through the public SDK.
func repairOwnedDependenciesOnce(cmd *cobra.Command, app App, opts *options, selector string, targets []domain.ClientID) (bool, error) {
	state, err := app.StateStore.Load()
	if err != nil {
		return false, err
	}
	installation, found := locallyMatchedInstallation(state, selector)
	if !found {
		return false, nil
	}
	owned := false
	for _, receipt := range state.EnvironmentReceipts {
		if receipt.InstallationID == installation.InstallationID {
			owned = true
		}
	}
	if !owned {
		return false, nil
	}
	if opts.scope != "" && opts.scope != "user" && opts.scope != "project" {
		return true, errors.New("environment repair supports user or project scope")
	}
	if app.Installer == nil {
		return true, errors.New("typed SDK installer is unavailable")
	}
	preview, cleanup, err := dependencyPreviewApp(app, opts)
	if err != nil {
		return true, err
	}
	defer cleanup()
	app = preview
	clients, err := app.Detector.Detect(cmd.Context())
	if err != nil {
		return true, err
	}
	detected := map[domain.ClientID]domain.DetectedClient{}
	for _, client := range clients {
		detected[client.ClientID] = client
	}
	actions, err := buildDependencyRepairs(cmd.Context(), app, state, installation, targets)
	if err != nil {
		return true, err
	}
	return true, applyDependencyRepairs(cmd, app, opts, actions, detected)
}

func (adapter *dependencyInstaller) recordedDependencyRelease(action environment.PreparedBinding) (*domain.RecordedDirectoryRelease, error) {
	var recorded *domain.RecordedDirectoryRelease
	if action.Package.Source.Registry != nil && (dependencyRepairOperation(action.Action) || action.Action == environment.ActionInstall && action.InstallationID != "") {
		state, err := adapter.app.StateStore.Load()
		if err != nil {
			return nil, err
		}
		installation, found := locallyMatchedInstallation(state, action.InstallationID)
		if unboundDependencyInstall(action) && (!found || len(installation.Clients) == 0) {
			// A reserved identity, including one retained after last-binding
			// removal, grants no installed-release exception without a live binding.
			return nil, nil
		}
		if !found || installation.Directory == nil {
			return nil, installer.ErrPlanChanged
		}
		if action.Action == environment.ActionInstall {
			// A live owned installation, rather than the copied lock, is the authority
			// for the signed NewTarget exception. A changing pin still needs fresh
			// install eligibility during preflight until the preceding update commits.
			if installation.Source.TreeDigest != action.Package.TreeDigest || installation.Directory.DesiredReleaseSequence != action.Package.Source.Registry.ReleaseSequence {
				return nil, nil
			}
			return recordedDirectoryRelease(installation, action.Package.Source.Registry.ReleaseSequence, action.Package.Source.Registry.Commit), nil
		}
		binding, found := installation.Clients[action.BindingID]
		if !found || binding.PackageRevision == nil || binding.PackageRevision.TreeDigest != action.Package.TreeDigest {
			return nil, installer.ErrPlanChanged
		}
		revision := binding.PackageRevision
		recorded = recordedDirectoryRelease(installation, revision.ReleaseSequence, revision.ResolvedRevision)
	}
	return recorded, nil
}

func (adapter *dependencyInstaller) prepareDependencyPackage(ctx context.Context, action environment.PreparedBinding, request installer.Request, recorded *domain.RecordedDirectoryRelease) (*installer.PreparedOperation, error) {
	policy := lockedPolicyRequest(*action.Package, adapter.app.scope())
	request.GitPinned, request.ArchivePinned = policy.GitPinned, policy.ArchivePinned
	operation := domain.DirectoryRepair
	if action.Action == environment.ActionInstall {
		operation = domain.DirectoryNewTarget
	}
	if dependencyRepairOperation(action.Action) && action.Package.ExecutableFiles == nil {
		pin, err := hydrateRecordedDependencyInventory(ctx, adapter.app, *action.Package)
		if err != nil {
			return nil, err
		}
		*action.Package = pin
	}
	loaded, err := materializeLockedPackage(ctx, adapter.app, *action.Package, false, recorded, operation)
	if err != nil {
		return nil, err
	}
	if loaded.cleanup != nil {
		defer func() { _ = loaded.cleanup() }()
	}
	if loaded.security == nil {
		return nil, errors.New("scanner unavailable: dependency sync requires a digest-bound assessment")
	}
	if adapter.consent[loaded.envelope.TreeDigest] {
		loaded.securityAuthorized = true
	}
	if err := adapter.authorize(ctx, &loaded); err != nil {
		return nil, err
	}
	if adapter.consent != nil {
		adapter.consent[loaded.envelope.TreeDigest] = loaded.securityAuthorized
	}
	request.PackageRoot = loaded.envelope.SnapshotRoot
	request.ExecutableFiles = canonicalDependencyExecutables(action.Package.ExecutableFiles)
	request.AcquiredSnapshot = &domain.AcquiredSnapshot{Source: loaded.envelope.Source, TreeDigest: action.Package.TreeDigest,
		DigestAlgorithm: action.Package.DigestAlgorithm, ExecutableFiles: canonicalDependencyExecutables(action.Package.ExecutableFiles),
		OriginMode: loaded.origin, Directory: loaded.directory, Compatibility: loaded.hints}
	request.Assessment = &installer.Assessment{TreeDigest: action.Package.TreeDigest, Outcome: installer.AssessmentAllow, Reason: "authorized by CLI security policy for exact pinned bytes"}
	request.RequiredComponents = requiredFacadeComponents(loaded.envelope)
	request.ProjectTrustConsent = completeEnvelopeTrustConsent(request, action, loaded.envelope)
	if adapter.previewUpdate != nil {
		if continuation := adapter.app.continuationPreview; continuation != nil {
			return continuation.PreviewInstallAfterUpdate(ctx, request, adapter.previewUpdate)
		}
		return adapter.app.Installer.PreviewInstallAfterUpdate(ctx, request, adapter.previewUpdate)
	}
	return adapter.app.prepareDependencyInstaller(ctx, request)
}

func dependencyRepairOperation(action environment.DesiredAction) bool {
	return action == environment.DesiredAction(installer.OpRepair) || action == environment.DesiredAction(installer.OpRefreshProjection)
}
