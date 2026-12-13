package agentpluginscli

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/providers"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/providerstest"
)

// Use the same inert native command runner for saved and imperative paths.
// No manager state, receipt or registration is fabricated by the test.
func newSavedContinuationJourney(t *testing.T, repo string) savedJourney {
	t.Helper()
	j := newSavedJourney(t, repo)
	clients, err := j.cli.app.Detector.Detect(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, client := range clients {
		if client.ClientID == domain.ClientCodex {
			j.runner.codexRegistryRoot = client.ConfigRoot
		}
	}
	if j.runner.codexRegistryRoot == "" {
		t.Fatal("missing isolated Codex profile")
	}
	j.cli.app.Lifecycle.Activator = providerstest.NewActivator(providers.Activator{Runner: j.runner})
	return j
}

func TestSavedAddRefusesMissingCodexRegistration(t *testing.T) {
	repo, revision := savedJourneyRepository(t)
	j := newSavedContinuationJourney(t, repo)
	source := "github:acme/demo@" + revision
	j.run(t, "add", source, "--no-save", "--target", "codex", "--format", "json")
	old := assertContinuationSeed(t, j, "codex")
	before := j.state(t)
	binding := savedJourneyBinding(t, before, "codex")
	if binding.Verification != domain.VerificationInstalled {
		t.Fatalf("fixture did not register Codex: %+v", binding)
	}
	path := filepath.Join(binding.NativeProfileRoot, "config.toml")
	registration, err := os.ReadFile(path)
	if err != nil || len(registration) == 0 {
		t.Fatalf("fixture did not persist registration: %v", err)
	}
	managed := savedJourneyTree(t, binding.TargetLocator)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	calls := j.runner.calls
	_, _, err = j.cli.execute(false, "add", source, "--target", "claude", "--format", "json")
	if err == nil || !strings.Contains(err.Error(), "existing native configuration") {
		t.Fatalf("missing native registration did not refuse continuation: %v", err)
	}
	assertContinuationSeed(t, j, "codex")
	if !reflect.DeepEqual(before, j.state(t)) || !reflect.DeepEqual(managed, savedJourneyTree(t, binding.TargetLocator)) || j.runner.calls != calls {
		t.Fatal("refusal changed owned state or ran a native command")
	}
	if err := os.WriteFile(path, registration, 0600); err != nil {
		t.Fatal(err)
	}
	j.run(t, "add", source, "--target", "claude", "--format", "json")
	assertContinuationAgreement(t, j, old, []string{"claude", "codex"})
}

func TestSavedAddContinuesCodexBindingWhenDetectionRootsAreUnusable(t *testing.T) {
	repo, revision := savedJourneyRepository(t)
	j := newSavedContinuationJourney(t, repo)
	source := "github:acme/demo@" + revision
	j.run(t, "add", source, "--no-save", "--target", "codex", "--format", "json")
	old := assertContinuationSeed(t, j, "codex")
	before := j.state(t)
	codex := savedJourneyBinding(t, before, "codex")
	managed := savedJourneyTree(t, codex.TargetLocator)
	registrationPath := filepath.Join(codex.NativeProfileRoot, "config.toml")
	registration, err := os.ReadFile(registrationPath)
	if err != nil || len(registration) == 0 {
		t.Fatalf("fixture did not persist the retained Codex registration: %v", err)
	}

	detected, err := j.cli.app.Detector.Detect(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for i := range detected {
		if detected[i].ClientID != domain.ClientCodex {
			continue
		}
		detected[i].Status = domain.DetectionNotDetected
		detected[i].ConfigRoot = ""
		detected[i].NativeConfigRoot = ""
		detected[i].DetectionError = errors.New("invalid CODEX_HOME")
		found = true
	}
	if !found {
		t.Fatal("fixture did not expose the retained Codex detection row")
	}
	j.cli.app.Detector = staticDetector{clients: detected}

	j.run(t, "add", source, "--target", "claude", "--format", "json")
	assertContinuationAgreement(t, j, old, []string{"claude", "codex"})
	if !reflect.DeepEqual(codex, savedJourneyBinding(t, j.state(t), "codex")) ||
		!reflect.DeepEqual(managed, savedJourneyTree(t, codex.TargetLocator)) {
		t.Fatal("Claude-only saved add changed the retained Codex binding or package")
	}
	registrationAfter, err := os.ReadFile(registrationPath)
	if err != nil || string(registrationAfter) != string(registration) {
		t.Fatalf("Claude-only saved add changed the retained Codex registration: %v", err)
	}
}

// Real CLI, Git acquisition, local store and installer composition. Vendor
// discovery and assessment are the existing saved-journey fixtures.
// A new target may fail after the existing installation's ownership
// transition has committed. The old binding remains authoritative; retrying
// the same add completes only the failed new target.
func TestSavedAddKeepsOldOwnerAfterNewClientActivationFailure(t *testing.T) {
	repo, revision := savedJourneyRepository(t)
	j := newSavedContinuationJourney(t, repo)
	source := "github:acme/demo@" + revision
	j.run(t, "add", source, "--no-save", "--target", "codex", "--format", "json")
	old := assertContinuationSeed(t, j, "codex")
	codex := savedJourneyBinding(t, j.state(t), "codex")
	managed := savedJourneyTree(t, codex.TargetLocator)
	native := savedJourneyTree(t, codex.NativeProfileRoot)
	registrationPath := filepath.Join(codex.NativeProfileRoot, "config.toml")
	registration, err := os.ReadFile(registrationPath)
	if err != nil || len(registration) == 0 {
		t.Fatalf("imperative Codex seed lacks its native registration: %v", err)
	}

	// Saved add uses the SDK installer's runner, not the imperative lifecycle
	// activator. Fail only an installed Claude listing, after delivery.
	codexAdds := j.runner.codexAdds
	j.runner.failNextInstalledClaudeList = true
	_, _, err = j.cli.execute(false, "add", source, "--target", "claude", "--format", "json")
	if err == nil || !strings.Contains(err.Error(), "injected continuation activation failure") {
		t.Fatalf("expected Claude activation failure after continuation commit: %v", err)
	}
	assertContinuationAgreement(t, j, old, []string{"claude", "codex"})
	partial := j.state(t)
	claude := savedJourneyBinding(t, partial, "claude")
	if claude.Activation != domain.ActivationFailed || claude.Verification != domain.VerificationFailed {
		t.Fatalf("partial new target was not truthfully recorded as failed: %+v", claude)
	}
	if j.runner.failedClaudeLists != 1 || j.runner.failNextInstalledClaudeList || j.runner.codexAdds != codexAdds {
		t.Fatal("continuation did not reach the injected Claude failure or reactivated Codex")
	}
	claudeLists := j.runner.installedClaudeLists
	if !reflect.DeepEqual(codex, savedJourneyBinding(t, partial, "codex")) ||
		!reflect.DeepEqual(managed, savedJourneyTree(t, codex.TargetLocator)) ||
		!reflect.DeepEqual(native, savedJourneyTree(t, codex.NativeProfileRoot)) {
		t.Fatal("partial Claude failure changed the retained Codex binding or native bytes")
	}
	registrationAfter, err := os.ReadFile(registrationPath)
	if err != nil || string(registrationAfter) != string(registration) {
		t.Fatalf("partial Claude failure changed the retained Codex registration: %v", err)
	}

	j.run(t, "add", source, "--target", "claude", "--format", "json")
	assertContinuationAgreement(t, j, old, []string{"claude", "codex"})
	completed := j.state(t)
	claude = savedJourneyBinding(t, completed, "claude")
	if claude.Activation != domain.ActivationActive || claude.Verification != domain.VerificationInstalled {
		t.Fatalf("retry did not complete the failed Claude target: %+v", claude)
	}
	if j.runner.failedClaudeLists != 1 || j.runner.installedClaudeLists <= claudeLists || j.runner.codexAdds != codexAdds {
		t.Fatal("retry did not verify Claude again or reinstalled retained Codex")
	}
	if !reflect.DeepEqual(codex, savedJourneyBinding(t, completed, "codex")) ||
		!reflect.DeepEqual(managed, savedJourneyTree(t, codex.TargetLocator)) ||
		!reflect.DeepEqual(native, savedJourneyTree(t, codex.NativeProfileRoot)) {
		t.Fatal("successful retry changed the retained Codex binding or native bytes")
	}
}

func TestSavedAddContinuesExistingGitInstallation(t *testing.T) {
	repo, revision := savedJourneyRepository(t)
	j := newSavedContinuationJourney(t, repo)
	source := "github:acme/demo@" + revision
	j.run(t, "add", source, "--no-save", "--target", "codex", "--format", "json")
	old := assertContinuationSeed(t, j, "codex")
	codex := savedJourneyBinding(t, j.state(t), "codex")
	managed := savedJourneyTree(t, codex.TargetLocator)

	j.run(t, "add", source, "--target", "claude", "--format", "json")
	assertContinuationAgreement(t, j, old, []string{"claude", "codex"})
	if !reflect.DeepEqual(codex, savedJourneyBinding(t, j.state(t), "codex")) ||
		!reflect.DeepEqual(managed, savedJourneyTree(t, codex.TargetLocator)) {
		t.Fatal("saved add changed the unselected Codex binding or managed files")
	}
	_, lock := j.intent(t)
	if lock.Packages[0].Source.Git == nil || lock.Packages[0].Source.Git.Commit != revision {
		t.Fatal("saved add lost the exact Git commit")
	}
	j.run(t, "deps", "sync", "--locked", "--yes", "--format", "json")
	assertContinuationAgreement(t, j, old, []string{"claude", "codex"})
}

// The same three-target shape as the reported Context7 case, with the
// existing deterministic Directory fixture and native observation fakes.
// This does not claim actual Context7, signature or vendor runtime evidence.
func TestSavedAddContinuesExistingDirectoryInstallation(t *testing.T) {
	targets := []domain.ClientID{domain.ClientCodex, domain.ClientCursor, domain.ClientClaude}
	fixture := newRolloutDirectoryFixture(t, targets, targets)
	repo, _ := savedJourneyRepository(t)
	j := newSavedContinuationJourney(t, repo)
	detected, err := j.cli.app.Detector.Detect(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	cursorClient := fixtureClient(t, domain.ClientCursor)
	withCursor := append(append([]domain.DetectedClient(nil), detected...), cursorClient)
	j.cli.app.Detector = staticDetector{clients: withCursor}
	j.cli.app.DirectoryClient = fixture.directory
	j.cli.app.SourceAcquirer = savedRegistrySource{savedJourneySource: j.source, directory: fixture.acquirer}
	j.run(t, "add", "rollout-demo", "--no-save", "--target", "codex,cursor", "--format", "json")
	old := assertContinuationSeed(t, j, "codex", "cursor")
	before := j.state(t)
	cursor := savedJourneyBinding(t, before, "cursor")
	if cursor.TargetLocator != filepath.Join(cursorClient.ConfigRoot, "plugins", "local", cursor.PhysicalArtifact) ||
		(cursor.NativeProfileRoot != "" && cursor.NativeProfileRoot != cursorClient.ConfigRoot) {
		t.Fatal("fixture lacks recorded Cursor paths")
	}
	cursorTree := savedJourneyTree(t, cursor.TargetLocator)
	nativeTree := savedJourneyTree(t, cursorClient.ConfigRoot)
	if len(cursorTree) == 0 || len(nativeTree) == 0 {
		t.Fatal("fixture lacks Cursor materialization")
	}

	// Cursor is not detected anymore. The recorded local profile and prepared
	// package, not ambient discovery, must authorize retaining this sibling.
	j.cli.app.Detector = staticDetector{clients: detected}

	// A newer eligible release must not replace the installed release solely
	// because a new target is requested.
	fixture.publishV2()
	fixture.directory.bundle.Snapshot.Sequence++
	fixture.acquirer.revisionCalls = map[string]int{}
	j.run(t, "add", "rollout-demo", "--target", "codex,claude", "--format", "json")
	assertContinuationAgreement(t, j, old, []string{"claude", "codex", "cursor"})
	assertContinuationCursor(t, j, cursor, cursorClient.ConfigRoot, cursorTree, nativeTree)
	_, lock := j.intent(t)
	pin := lock.Packages[0]
	if pin.Source.Registry == nil || pin.Source.Registry.ReleaseSequence != 1 ||
		pin.Source.Registry.Commit != fixture.v1.revision || fixture.acquirer.revisionCalls[fixture.v2.revision] != 0 {
		t.Fatal("saved add did not retain the existing Directory release")
	}
	j.cli.app.Detector = staticDetector{clients: withCursor}
	j.run(t, "deps", "sync", "--locked", "--yes", "--format", "json")
	assertContinuationAgreement(t, j, old, []string{"claude", "codex", "cursor"})
	assertContinuationCursor(t, j, cursor, cursorClient.ConfigRoot, cursorTree, nativeTree)

	manifest, _ := j.cli.app.dependencyPaths()
	files := savedJourneyTree(t, filepath.Dir(manifest))
	calls := j.runner.calls
	j.run(t, "add", "rollout-demo", "--target", "codex,claude", "--format", "json")
	if !reflect.DeepEqual(files, savedJourneyTree(t, filepath.Dir(manifest))) || j.runner.calls != calls {
		t.Fatal("completed continuation was not idempotent")
	}

	// A24: export the accepted three-target union and restore it into a clean
	// profile. The old Cursor assignment is file/identity evidence only; no
	// Cursor runtime is launched by this portable ownership check.
	exchange, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	j.run(t, "deps", "export", exchange, "--yes")
	restored := newSavedContinuationJourney(t, repo)
	restoredDetected, err := restored.cli.app.Detector.Detect(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	restoredCursorClient := fixtureClient(t, domain.ClientCursor)
	restored.cli.app.Detector = staticDetector{clients: append(restoredDetected, restoredCursorClient)}
	restored.cli.app.DirectoryClient = fixture.directory
	restored.cli.app.SourceAcquirer = savedRegistrySource{savedJourneySource: restored.source, directory: fixture.acquirer}
	if coldState := restored.state(t); len(coldState.Installations) != 0 || len(coldState.EnvironmentReceipts) != 0 {
		t.Fatalf("portable import fixture is not cold: %+v", coldState)
	}
	restored.run(t, "deps", "import", exchange, "--install", "--yes", "--format", "json")

	adoptedState := j.state(t)
	if len(adoptedState.Installations) != 1 || len(adoptedState.EnvironmentReceipts) != 3 {
		t.Fatalf("source environment did not retain all three assignments: %+v", adoptedState)
	}
	adopted := adoptedState.Installations[0]
	restoredState := restored.state(t)
	if len(restoredState.Installations) != 1 || len(restoredState.EnvironmentReceipts) != 3 ||
		len(restoredState.Installations[0].Clients) != 3 {
		t.Fatalf("cold restore did not reproduce the three-target assignment: %+v", restoredState)
	}
	restoredInstall := restoredState.Installations[0]
	// Cold import uses the canonical saved-source identity from the portable
	// lock. The historical imperative SourceBindingID is local authority, not
	// a portable receipt; the in-place continuation above must preserve it.
	if restoredInstall.Source.SourceBindingID != domain.ComputeSourceBindingID(identityFromLocked(pin)) ||
		restoredInstall.Source.Repository != pin.Source.Registry.Repository ||
		restoredInstall.Source.PackageSubpath != pin.Source.Registry.Path ||
		restoredInstall.Source.TreeDigest != pin.TreeDigest ||
		restoredInstall.Source.ResolvedRevision != fixture.v1.revision ||
		restoredInstall.Directory == nil || adopted.Directory == nil ||
		restoredInstall.Directory.DesiredReleaseSequence != adopted.Directory.DesiredReleaseSequence {
		t.Fatalf("cold restore changed the exact signed Directory source identity or release pin: source=%+v directory=%+v", restoredInstall.Source, restoredInstall.Directory)
	}
	_, restoredLock := restored.intent(t)
	if len(restoredLock.Packages) != 1 || restoredLock.Packages[0].Source.Registry == nil ||
		!reflect.DeepEqual(restoredLock.Packages[0].Targets, pin.Targets) ||
		restoredLock.Packages[0].Source.Registry.ReleaseSequence != 1 ||
		restoredLock.Packages[0].Source.Registry.Commit != fixture.v1.revision ||
		restoredLock.Packages[0].TreeDigest != pin.TreeDigest ||
		fixture.acquirer.revisionCalls[fixture.v2.revision] != 0 {
		t.Fatal("cold restore moved the saved Directory pin to a newer release")
	}
	for _, receipt := range restoredState.EnvironmentReceipts {
		binding, ok := restoredInstall.Clients[receipt.ClientBindingID]
		if !ok || receipt.InstallationID != restoredInstall.InstallationID ||
			binding.ClientID != receipt.ClientID || receipt.EnvironmentID != restored.cli.app.environmentID() ||
			receipt.Phase != "committed" || receipt.PackageDigest != pin.TreeDigest || receipt.SourceKey != pin.SourceKey {
			t.Fatalf("cold restore did not create a local receipt for its restored binding: %+v", receipt)
		}
	}
	for _, client := range []string{"codex", "claude"} {
		binding := savedJourneyBinding(t, restoredState, client)
		if binding.Scope != string(domain.ScopeUser) || binding.Verification != domain.VerificationInstalled {
			t.Fatalf("cold restore lost the %s installed assignment: %+v", client, binding)
		}
	}
	restoredCursor := savedJourneyBinding(t, restoredState, "cursor")
	// Cursor's fixture proves materialized delivery, not native activation.
	if restoredCursor.Scope != string(domain.ScopeUser) ||
		restoredCursor.Materialization != domain.MaterializationMaterialized ||
		restoredCursor.Activation != domain.ActivationManual ||
		restoredCursor.Verification != domain.VerificationPackageValid || restoredCursor.Policy != domain.PolicyAllowed {
		t.Fatalf("cold restore lost Cursor's prepared assignment: %+v", restoredCursor)
	}
	if restoredCursor.TargetLocator != filepath.Join(restoredCursorClient.ConfigRoot, "plugins", "local", restoredCursor.PhysicalArtifact) ||
		(restoredCursor.NativeProfileRoot != "" && restoredCursor.NativeProfileRoot != restoredCursorClient.ConfigRoot) {
		t.Fatalf("cold restore did not rebind Cursor to the new profile: %+v", restoredCursor)
	}
	restoredCursorTree := savedJourneyTree(t, restoredCursor.TargetLocator)
	if len(restoredCursorTree) != len(cursorTree) {
		t.Fatalf("cold Cursor restore file count=%d, want %d", len(restoredCursorTree), len(cursorTree))
	}
	for rel, want := range cursorTree {
		got, ok := restoredCursorTree[rel]
		if !ok || got.Body != want.Body || got.Mode != want.Mode {
			t.Fatalf("cold Cursor restore changed %s: got=%+v want=%+v", rel, got, want)
		}
	}
}

func assertContinuationSeed(t *testing.T, j savedJourney, targets ...string) domain.Installation {
	t.Helper()
	state := j.state(t)
	if len(state.Installations) != 1 || len(state.EnvironmentReceipts) != 0 || len(state.Installations[0].Clients) != len(targets) {
		t.Fatalf("expected one real imperative installation: %+v", state)
	}
	for _, target := range targets {
		savedJourneyBinding(t, state, target)
	}
	manifest, lock := j.cli.app.dependencyPaths()
	for _, path := range []string{manifest, lock} {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatalf("imperative seed unexpectedly saved portable intent: %s: %v", path, err)
		}
	}
	return state.Installations[0]
}

func assertContinuationAgreement(t *testing.T, j savedJourney, old domain.Installation, targets []string) {
	t.Helper()
	requirements, lock := j.intent(t)
	state := j.state(t)
	if len(state.Installations) != 1 || len(state.EnvironmentReceipts) != len(targets) || len(lock.Packages) != 1 {
		t.Fatal("continuation did not produce one installation and all target receipts")
	}
	current, pin := state.Installations[0], lock.Packages[0]
	if current.InstallationID != old.InstallationID || current.Source.SourceBindingID != old.Source.SourceBindingID ||
		current.Source.ResolvedRevision != old.Source.ResolvedRevision || current.Source.TreeDigest != old.Source.TreeDigest ||
		len(current.Clients) != len(targets) || pin.TreeDigest != old.Source.TreeDigest || !reflect.DeepEqual(pin.Targets, targets) {
		t.Fatal("continuation changed identity, pin or target union")
	}
	for _, target := range targets {
		binding := savedJourneyBinding(t, state, target)
		found := false
		for _, receipt := range state.EnvironmentReceipts {
			if receipt.ClientID == target && receipt.InstallationID == old.InstallationID &&
				receipt.ClientBindingID == binding.ClientBindingID && receipt.PackageDigest == pin.TreeDigest &&
				receipt.SourceKey == pin.SourceKey && receipt.EnvironmentID == j.cli.app.environmentID() {
				found = true
			}
		}
		if !found || len(requirements.Targets[target]) != 1 || requirements.Targets[target][0] != pin.Alias {
			t.Fatalf("missing exact portable assignment or local ownership for %s", target)
		}
	}
}

func assertContinuationCursor(t *testing.T, j savedJourney, old domain.ClientBinding, root string, managed, native map[string]savedJourneyFile) {
	t.Helper()
	current := savedJourneyBinding(t, j.state(t), "cursor")
	if !reflect.DeepEqual(old, current) || !reflect.DeepEqual(managed, savedJourneyTree(t, old.TargetLocator)) ||
		!reflect.DeepEqual(native, savedJourneyTree(t, root)) {
		t.Fatal("unselected Cursor was rewritten, removed or changed")
	}
}

// Exercise the real publication path, including an atomic lock replacement
// whose final durability report fails. Both files are then readable but no
// ownership decision was reached. This is fault-injection evidence, not a
// claim of abrupt process-crash qualification.
func TestSavedAddResumesPublishedContinuationIntent(t *testing.T) {
	repo, revision := savedJourneyRepository(t)
	source := "github:acme/demo@" + revision
	j := newSavedContinuationJourney(t, repo)
	j.run(t, "add", source, "--no-save", "--target", "codex", "--format", "json")
	old := assertContinuationSeed(t, j, "codex")
	before := j.state(t)
	oldBinding := savedJourneyBinding(t, before, "codex")
	oldTree := savedJourneyTree(t, oldBinding.TargetLocator)
	_, lock := j.cli.app.dependencyPaths()
	publish := publishEnvironmentFile
	publicationErr := errors.New("injected error after lock publication")
	defer func() { publishEnvironmentFile = publish }()
	publishEnvironmentFile = func(path string, body []byte) error {
		if err := publish(path, body); err != nil {
			return err
		}
		if path == lock {
			return publicationErr
		}
		return nil
	}
	calls := j.runner.calls
	out, _, err := j.cli.execute(false, "add", source, "--target", "codex", "--format", "human")
	if !errors.Is(err, publicationErr) ||
		!strings.Contains(out, "retry the same add command") {
		t.Fatalf("interrupted continuation lost retry guidance: %v\n%s", err, out)
	}
	j.intent(t)
	if !reflect.DeepEqual(before, j.state(t)) || j.runner.calls != calls {
		t.Fatal("publication error reached metadata or native mutation")
	}
	publishEnvironmentFile = publish
	j.run(t, "add", source, "--target", "codex", "--format", "json")
	assertContinuationAgreement(t, j, old, []string{"codex"})
	if !reflect.DeepEqual(oldBinding, savedJourneyBinding(t, j.state(t), "codex")) ||
		!reflect.DeepEqual(oldTree, savedJourneyTree(t, oldBinding.TargetLocator)) ||
		j.runner.calls != calls {
		t.Fatal("metadata-only retry unexpectedly changed native installation")
	}
}

// Recover a manifest-first interruption even if the original Git ref has
// moved. The ordinary lock command must reconstruct the old immutable pin,
// not fetch the current branch as a replacement.
func TestSavedAddReconcilesMissingContinuationLock(t *testing.T) {
	for _, source := range []string{"https://github.com/acme/demo.git#main", "https://github.com/acme/demo.git"} {
		t.Run(source, func(t *testing.T) { testSavedAddReconcilesMissingContinuationLock(t, source) })
	}
}

func testSavedAddReconcilesMissingContinuationLock(t *testing.T, source string) {
	t.Helper()
	repo, revision := savedJourneyRepository(t)
	j := newSavedContinuationJourney(t, repo)
	j.run(t, "add", "https://github.com/acme/demo.git#main", "--no-save", "--target", "codex", "--format", "json")
	old := assertContinuationSeed(t, j, "codex")
	if old.Source.ResolvedRevision != revision {
		t.Fatal("fixture did not install the requested Git revision")
	}
	before := j.state(t)
	manifest, lockPath := j.cli.app.dependencyPaths()
	publish := publishEnvironmentFile
	defer func() { publishEnvironmentFile = publish }()
	publishEnvironmentFile = func(path string, body []byte) error {
		if path == lockPath {
			return errors.New("injected error before lock publication")
		}
		return publish(path, body)
	}
	calls := j.runner.calls
	_, _, err := j.cli.execute(false, "add", source, "--target", "codex", "--format", "json")
	if err == nil || !strings.Contains(err.Error(), "injected error before lock publication") {
		t.Fatalf("expected interrupted manifest-first publication: %v", err)
	}
	if _, err := os.Stat(manifest); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(lockPath); !os.IsNotExist(err) {
		t.Fatalf("lock was unexpectedly published: %v", err)
	}
	if err := os.WriteFile(filepath.Join(repo, "next.txt"), []byte("new revision"), 0600); err != nil {
		t.Fatal(err)
	}
	savedJourneyGit(t, repo, "add", ".")
	savedJourneyGit(t, repo, "commit", "-m", "test: move source after interrupted continuation")
	publishEnvironmentFile = publish
	j.run(t, "deps", "lock", "--format", "json")
	_, locked := j.intent(t)
	if len(locked.Packages) != 1 || locked.Packages[0].Revision() != revision ||
		locked.Packages[0].TreeDigest != old.Source.TreeDigest {
		t.Fatal("lock reconciliation selected a moving revision")
	}
	if !reflect.DeepEqual(before, j.state(t)) || j.runner.calls != calls {
		t.Fatal("lock reconciliation mutated the existing installation")
	}
	j.run(t, "add", source, "--target", "codex", "--format", "json")
	assertContinuationAgreement(t, j, old, []string{"codex"})
	if j.runner.calls != calls {
		t.Fatal("metadata-only recovery ran a native command")
	}
}

// The original Git URL omits a subpackage path. Continue the unique path
// discovered at installation time, not a fresh discovery on the moving ref.
func TestSavedAddContinuesAutoDiscoveredGitInstallation(t *testing.T) {
	repo, _ := savedJourneyRepository(t)
	nested := filepath.Join(repo, "nested", "demo")
	if err := os.MkdirAll(nested, 0700); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(repo)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Name() == ".git" || entry.Name() == "nested" {
			continue
		}
		if err := os.Rename(filepath.Join(repo, entry.Name()), filepath.Join(nested, entry.Name())); err != nil {
			t.Fatal(err)
		}
	}
	savedJourneyGit(t, repo, "add", ".")
	savedJourneyGit(t, repo, "commit", "-m", "test: move plugin into nested package")
	revision := savedJourneyGit(t, repo, "rev-parse", "HEAD")
	j := newSavedContinuationJourney(t, repo)
	source := "https://github.com/acme/demo.git#main"
	j.run(t, "add", source, "--no-save", "--target", "codex", "--format", "json")
	old := assertContinuationSeed(t, j, "codex")
	if old.Source.PackageSubpath != "nested/demo" || old.Source.ResolvedRevision != revision {
		t.Fatal("imperative seed did not discover the nested package")
	}
	binding := savedJourneyBinding(t, j.state(t), "codex")
	tree := savedJourneyTree(t, binding.TargetLocator)
	if err := os.WriteFile(filepath.Join(nested, "next.txt"), []byte("new revision"), 0600); err != nil {
		t.Fatal(err)
	}
	savedJourneyGit(t, repo, "add", ".")
	savedJourneyGit(t, repo, "commit", "-m", "test: advance nested package")
	j.run(t, "add", source, "--target", "claude", "--format", "json")
	assertContinuationAgreement(t, j, old, []string{"claude", "codex"})
	_, lock := j.intent(t)
	if lock.Packages[0].Source.Git == nil || lock.Packages[0].Source.Git.Path != "nested/demo" ||
		lock.Packages[0].Source.Git.Commit != revision || !reflect.DeepEqual(binding, savedJourneyBinding(t, j.state(t), "codex")) ||
		!reflect.DeepEqual(tree, savedJourneyTree(t, binding.TargetLocator)) {
		t.Fatal("continuation changed the auto-discovered pin or native binding")
	}
}

// A signed Directory release can become superseded before the manifest-first
// interruption is reconciled. Recover the exact installed release rather than
// treating its declaration as a fresh install request.
func TestSavedAddReconcilesMissingDirectoryContinuationLock(t *testing.T) {
	for _, name := range []string{"active", "superseded"} {
		t.Run(name, func(t *testing.T) {
			targets := []domain.ClientID{domain.ClientCodex, domain.ClientClaude}
			fixture := newRolloutDirectoryFixture(t, targets, targets)
			repo, _ := savedJourneyRepository(t)
			j := newSavedContinuationJourney(t, repo)
			j.cli.app.DirectoryClient = fixture.directory
			j.cli.app.SourceAcquirer = savedRegistrySource{savedJourneySource: j.source, directory: fixture.acquirer}
			j.run(t, "add", "rollout-demo", "--no-save", "--target", "codex", "--format", "json")
			old := assertContinuationSeed(t, j, "codex")
			before := j.state(t)
			binding := savedJourneyBinding(t, before, "codex")
			tree := savedJourneyTree(t, binding.TargetLocator)
			manifest, lockPath := j.cli.app.dependencyPaths()
			publish := publishEnvironmentFile
			defer func() { publishEnvironmentFile = publish }()
			publishEnvironmentFile = func(path string, body []byte) error {
				if path == lockPath {
					return errors.New("injected Directory lock publication failure")
				}
				return publish(path, body)
			}
			calls := j.runner.calls
			_, _, err := j.cli.execute(false, "add", "rollout-demo", "--target", "codex,claude", "--format", "json")
			if err == nil || !strings.Contains(err.Error(), "injected Directory lock publication failure") {
				t.Fatalf("expected manifest-first interruption: %v", err)
			}
			if _, err := os.Stat(manifest); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(lockPath); !os.IsNotExist(err) {
				t.Fatalf("unexpected lock publication: %v", err)
			}
			publishEnvironmentFile = publish
			if name == "superseded" {
				fixture.publishV2()
				fixture.directory.bundle.Snapshot.Distributions[0].ReleasePolicies[0].Status = domain.ReleaseSuperseded
				fixture.directory.bundle.Snapshot.Sequence++
			}
			fixture.acquirer.revisionCalls = map[string]int{}
			j.run(t, "deps", "lock", "--format", "json")
			_, lock := j.intent(t)
			if len(lock.Packages) != 1 || lock.Packages[0].Source.Registry == nil ||
				lock.Packages[0].Source.Registry.ReleaseSequence != 1 || lock.Packages[0].Revision() != old.Source.ResolvedRevision ||
				lock.Packages[0].TreeDigest != old.Source.TreeDigest || fixture.acquirer.revisionCalls[fixture.v2.revision] != 0 {
				t.Fatal("reconciliation replaced the recorded Directory pin")
			}
			if !reflect.DeepEqual(before, j.state(t)) || j.runner.calls != calls {
				t.Fatal("lock recovery changed native installation or receipts")
			}
			j.run(t, "add", "rollout-demo", "--target", "codex,claude", "--format", "json")
			assertContinuationAgreement(t, j, old, []string{"claude", "codex"})
			if !reflect.DeepEqual(binding, savedJourneyBinding(t, j.state(t), "codex")) ||
				!reflect.DeepEqual(tree, savedJourneyTree(t, binding.TargetLocator)) {
				t.Fatal("retry changed the retained Codex binding")
			}
		})
	}
}

// A successful intent publication is not permission to record ownership
// after the user's native registration changes.
func TestSavedAddRefusesChangedRegistryAfterPublication(t *testing.T) {
	repo, revision := savedJourneyRepository(t)
	source := "github:acme/demo@" + revision
	j := newSavedContinuationJourney(t, repo)
	j.run(t, "add", source, "--no-save", "--target", "codex", "--format", "json")
	old := assertContinuationSeed(t, j, "codex")
	before := j.state(t)
	binding := savedJourneyBinding(t, before, "codex")
	config := filepath.Join(binding.NativeProfileRoot, "config.toml")
	registration, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	tree := savedJourneyTree(t, binding.TargetLocator)
	_, lock := j.cli.app.dependencyPaths()
	publish := publishEnvironmentFile
	defer func() { publishEnvironmentFile = publish }()
	publishEnvironmentFile = func(path string, body []byte) error {
		if err := publish(path, body); err != nil {
			return err
		}
		if path == lock {
			return os.Remove(config)
		}
		return nil
	}
	calls := j.runner.calls
	out, _, err := j.cli.execute(false, "add", source, "--target", "codex", "--format", "human")
	if err == nil || !strings.Contains(out, "retry the same add command") ||
		strings.Contains(out, "ownership decision could not be confirmed") {
		t.Fatalf("precommit refusal lost known-old recovery: %v\n%s", err, out)
	}
	j.intent(t)
	if !reflect.DeepEqual(before, j.state(t)) || !reflect.DeepEqual(tree, savedJourneyTree(t, binding.TargetLocator)) || j.runner.calls != calls {
		t.Fatal("precommit refusal changed ownership, native package or executed a client")
	}
	publishEnvironmentFile = publish
	if err := os.WriteFile(config, registration, 0600); err != nil {
		t.Fatal(err)
	}
	j.run(t, "add", source, "--target", "codex", "--format", "json")
	assertContinuationAgreement(t, j, old, []string{"codex"})
	if j.runner.calls != calls {
		t.Fatal("metadata-only retry executed a client")
	}
}

// A native registration can be removed by another writer while host policy or
// the published manifest/lock is being checked. The SDK must repeat its
// read-only projection proof after those callbacks and refuse the receipt.
func TestContinuationRechecksNativeProjectionAfterInputGuard(t *testing.T) {
	repo, revision := savedJourneyRepository(t)
	source := "github:acme/demo@" + revision
	seed := newSavedContinuationJourney(t, repo)
	seed.run(t, "add", source, "--no-save", "--target", "codex", "--format", "json")
	old := assertContinuationSeed(t, seed, "codex")
	binding := savedJourneyBinding(t, seed.state(t), "codex")
	path := filepath.Join(binding.NativeProfileRoot, "config.toml")
	registration, err := os.ReadFile(path)
	if err != nil || len(registration) == 0 {
		t.Fatalf("missing initial Codex registration: %v", err)
	}
	published := newSavedJourney(t, repo)
	published.run(t, "add", source, "--target", "codex", "--format", "json")
	_, lock := published.intent(t)
	candidate, err := savedContinuationCandidate(t.Context(), seed.cli.app, lock.Packages[0].SourceKey)
	if err != nil || candidate == nil || candidate.InstallationID != old.InstallationID {
		t.Fatalf("missing exact continuation candidate: %v", err)
	}
	cmd := &cobra.Command{Use: "add"}
	cmd.SetContext(t.Context())
	opts := &options{scope: "user", format: "json"}
	prepared, err := prepareSavedContinuation(cmd, seed.cli.app, opts, lock, []string{lock.Packages[0].Alias}, candidate, map[string]bool{})
	if err != nil || prepared == nil {
		t.Fatalf("prepare continuation: %v", err)
	}
	defer func() {
		if err := prepared.Close(); err != nil {
			t.Errorf("close prepared continuation: %v", err)
		}
	}()
	before := seed.state(t)
	if len(before.EnvironmentReceipts) != 0 {
		t.Fatal("imperative seed unexpectedly has environment ownership")
	}
	calls := seed.runner.calls
	mutated := false
	disposition, err := seed.cli.app.Installer.ApplyContinuation(t.Context(), prepared,
		installer.Decision{Confirmed: true}, func() error {
			mutated = true
			// Keep the profile and config file intact, but remove the exact
			// managed marketplace/plugin entries after the first native proof.
			return os.WriteFile(path, []byte("[analytics]\nenabled = false\n"), 0600)
		})
	if !mutated || err == nil || !strings.Contains(err.Error(), "existing native configuration") ||
		disposition != domain.StateDecisionOld {
		t.Fatalf("changed native projection reached ownership commit: disposition=%q err=%v", disposition, err)
	}
	if !reflect.DeepEqual(before, seed.state(t)) || len(seed.state(t).EnvironmentReceipts) != 0 || seed.runner.calls != calls {
		t.Fatal("late native projection refusal changed ownership state or ran a native command")
	}
	if err := os.WriteFile(path, registration, 0600); err != nil {
		t.Fatal(err)
	}
}

// The final published-input guard runs after the read-only native projection
// proof and state recheck. A concurrent manifest edit at that boundary must
// not authorize stale ownership receipts.
func TestContinuationRechecksPublishedIntentAfterProjectionProof(t *testing.T) {
	repo, revision := savedJourneyRepository(t)
	source := "github:acme/demo@" + revision
	seed := newSavedContinuationJourney(t, repo)
	seed.run(t, "add", source, "--no-save", "--target", "codex", "--format", "json")
	old := assertContinuationSeed(t, seed, "codex")
	published := newSavedJourney(t, repo)
	published.run(t, "add", source, "--target", "codex", "--format", "json")
	_, lock := published.intent(t)
	candidate, err := savedContinuationCandidate(t.Context(), seed.cli.app, lock.Packages[0].SourceKey)
	if err != nil || candidate == nil || candidate.InstallationID != old.InstallationID {
		t.Fatalf("missing exact continuation candidate: %v", err)
	}
	cmd := &cobra.Command{Use: "add"}
	cmd.SetContext(t.Context())
	opts := &options{scope: "user", format: "json"}
	prepared, err := prepareSavedContinuation(cmd, seed.cli.app, opts, lock, []string{lock.Packages[0].Alias}, candidate, map[string]bool{})
	if err != nil || prepared == nil {
		t.Fatalf("prepare continuation: %v", err)
	}
	defer func() {
		if err := prepared.Close(); err != nil {
			t.Errorf("close prepared continuation: %v", err)
		}
	}()
	publishedManifestPath, publishedLockPath := published.cli.app.dependencyPaths()
	manifestBefore, err := os.ReadFile(publishedManifestPath)
	if err != nil {
		t.Fatal(err)
	}
	lockBefore, err := os.ReadFile(publishedLockPath)
	if err != nil {
		t.Fatal(err)
	}
	// Mirror the published intent into the imperative seed's environment.
	// ApplyContinuation's guard must observe edits to the same files that the
	// command is about to adopt, not another fixture's paths.
	manifestPath, lockPath := seed.cli.app.dependencyPaths()
	if err := os.WriteFile(manifestPath, manifestBefore, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(lockPath, lockBefore, 0600); err != nil {
		t.Fatal(err)
	}
	before := seed.state(t)
	calls := seed.runner.calls
	checks := 0
	disposition, err := seed.cli.app.Installer.ApplyContinuation(t.Context(), prepared,
		installer.Decision{Confirmed: true}, func() error {
			checks++
			if checks == 2 {
				changed := append(append([]byte(nil), manifestBefore...), byte(' '))
				if err := os.WriteFile(manifestPath, changed, 0600); err != nil {
					return err
				}
			}
			currentManifest, err := os.ReadFile(manifestPath)
			if err != nil {
				return err
			}
			currentLock, err := os.ReadFile(lockPath)
			if err != nil {
				return err
			}
			if string(currentManifest) != string(manifestBefore) || string(currentLock) != string(lockBefore) {
				return installer.ErrPlanChanged
			}
			return nil
		})
	if checks != 2 || !errors.Is(err, installer.ErrPlanChanged) || disposition != domain.StateDecisionOld {
		t.Fatalf("published input drift after projection proof was not refused: checks=%d disposition=%q err=%v", checks, disposition, err)
	}
	if !reflect.DeepEqual(before, seed.state(t)) || len(seed.state(t).EnvironmentReceipts) != 0 || seed.runner.calls != calls {
		t.Fatal("published input refusal changed ownership state or executed a native command")
	}
}
