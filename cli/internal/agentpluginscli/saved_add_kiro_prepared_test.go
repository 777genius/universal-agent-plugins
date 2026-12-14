package agentpluginscli

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

// preparedKiroSavedHarness has a Kiro whose MCP connection the CLI cannot check
// (its runner has no duplex capability), so a saved install can only prepare
// files. Unlike the all-clients matrix, which reaches preparation only through
// the Windows runtime proxy, this fixture exercises it on every host.
func preparedKiroSavedHarness(t *testing.T) (cliFixture, string) {
	t.Helper()
	repo := dependencyRepo(t)
	kiro := fixtureClient(t, domain.ClientKiro)
	kiro.ExecutablePath = filepath.Join(t.TempDir(), "kiro-cli")
	dependencyWrite(t, kiro.ExecutablePath, "fixture executable, never launched")
	f, _ := newDependencyHarness(t, repo, []domain.DetectedClient{kiro}, installer.Config{Runner: &cliRunOnlyRunner{}})
	head := exec.CommandContext(t.Context(), "git", "rev-parse", "HEAD")
	head.Dir = repo
	out, err := head.Output()
	if err != nil {
		t.Fatal(err)
	}
	return f, githubIdentity("acme/demo", strings.TrimSpace(string(out)), "")
}

func TestSavedAddOffersAndPreparesKiroWhenItsConnectionCannotBeChecked(t *testing.T) {
	f, source := preparedKiroSavedHarness(t)
	app := f.app
	app.Terminal = true
	// The picker offers Kiro as prepare-only instead of dropping it with the
	// "cannot check" explanation.
	cmd := &cobra.Command{}
	cmd.SetContext(t.Context())
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	targets, err := savedAddTargets(cmd, app, &options{format: "human", scope: "user"}, source, nil)
	if err != nil || len(targets) != 1 || targets[0] != domain.ClientKiro {
		t.Fatalf("Kiro was not offered for a saved install: targets=%v err=%v", targets, err)
	}
	choice := targetChoiceFor(preparedOnlyClient(t, app, source))
	if choice.Note != preparedOnlyNote || choice.Info != preparedOnlyInfo || strings.Contains(choice.Label, "prepare only") {
		t.Fatalf("prepare-only marker was not moved into the annotation fields: %+v", choice)
	}

	// Add, repeat and remove through the public commands keep the file-only
	// intent, never claim runtime verification and keep the saved agreement.
	out, stderr, err := f.executeInput(true, "y\n", "add", source)
	if err != nil {
		t.Fatalf("saved add: %v\n%s\n%s", err, out, stderr)
	}
	state, err := f.store.Load()
	if err != nil || len(state.Installations) != 1 || len(state.EnvironmentReceipts) != 1 {
		t.Fatalf("saved add left no single owned installation: %+v %v", state, err)
	}
	var binding domain.ClientBinding
	for _, saved := range state.Installations[0].Clients {
		binding = saved
	}
	if binding.ClientID != string(domain.ClientKiro) || binding.InstallIntent != domain.InstallIntentPrepare ||
		binding.Activation != domain.ActivationPrepared || binding.Verification != domain.VerificationPackageValid {
		t.Fatalf("Kiro binding is not an honest prepared binding: %+v", binding)
	}
	if choice := targetChoiceFor(preparedOnlyClient(t, app, source)); choice.Note != preparedOnlyNote {
		t.Fatalf("existing preparation was not restored in the picker: %+v", choice)
	}
	before, err := os.ReadFile(f.store.Path)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.executeInput(true, "y\n", "add", source, "--target", "kiro"); err != nil {
		t.Fatalf("repeat add: %v", err)
	}
	after, err := os.ReadFile(f.store.Path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("repeat add changed state (err=%v)", err)
	}
	if out, stderr, err := f.execute(false, "remove", state.Installations[0].InstallationID, "--target", "kiro", "--yes"); err != nil {
		t.Fatalf("remove: %v\n%s\n%s", err, out, stderr)
	}
	state, err = f.store.Load()
	if err != nil || len(state.EnvironmentReceipts) != 0 {
		t.Fatalf("removal kept the owner receipt: %+v %v", state.EnvironmentReceipts, err)
	}
}

func TestSavedKiroDoesNotOfferFreshPreparationForExistingAutomaticInstallation(t *testing.T) {
	f, source := preparedKiroSavedHarness(t)
	dependencyRun(t, f, "add", source, "--target", "kiro", "--yes", "--format", "json")
	state, err := f.store.Load()
	if err != nil {
		t.Fatal(err)
	}
	// Model a previously automatic installation whose host can no longer verify
	// MCP. The installer must not silently change its recorded intent.
	for key, binding := range state.Installations[0].Clients {
		binding.InstallIntent = domain.InstallIntentAutomatic
		state.Installations[0].Clients[key] = binding
	}
	state.Installations[0].InstallPreferences = nil
	if err := f.store.Save(state); err != nil {
		t.Fatal(err)
	}
	clients, err := f.app.Detector.Detect(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	compatible, skipped, _, err := compatibleSavedAddTargets(t.Context(), f.app, &options{}, source, clients)
	if err != nil || len(compatible) != 0 || len(skipped) != 1 {
		t.Fatalf("existing automatic installation offered as fresh preparation: compatible=%v skipped=%v err=%v", compatible, skipped, err)
	}
}

func preparedOnlyClient(t *testing.T, app App, source string) domain.DetectedClient {
	t.Helper()
	clients, err := app.Detector.Detect(t.Context())
	if err != nil || len(clients) != 1 {
		t.Fatalf("%v %v", clients, err)
	}
	compatible, skipped, _, err := compatibleSavedAddTargets(t.Context(), app, &options{}, source, clients)
	if err != nil || len(compatible) != 1 || len(skipped) != 0 {
		t.Fatalf("compatible=%v skipped=%v err=%v", compatible, skipped, err)
	}
	return compatible[0]
}

func TestSavedKiroDoesNotOfferPreparationWhenPreparationPreflightFails(t *testing.T) {
	f, source := preparedKiroSavedHarness(t)
	f.app.Lifecycle.Activator = deniedEligibilityActivator{}
	clients, err := f.app.Detector.Detect(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	compatible, skipped, _, err := compatibleSavedAddTargets(t.Context(), f.app, &options{}, source, clients)
	if err != nil || len(compatible) != 0 || len(skipped) != 1 {
		t.Fatalf("failed preparation was offered: compatible=%v skipped=%v err=%v", compatible, skipped, err)
	}
}

type multiKiroUnavailableRunner struct{ *dependencyFixtureRunner }

func (*multiKiroUnavailableRunner) DuplexCapability() error {
	return fmt.Errorf("fixture containment unavailable")
}

func savedMultiKiroHarness(t *testing.T) (cliFixture, string, *multiKiroUnavailableRunner) {
	t.Helper()
	repo := dependencyRepo(t)
	codex, kiro := fixtureClient(t, domain.ClientCodex), fixtureClient(t, domain.ClientKiro)
	codex.ExecutablePath = filepath.Join(t.TempDir(), "codex")
	kiro.ExecutablePath = filepath.Join(t.TempDir(), "kiro-cli")
	dependencyWrite(t, codex.ExecutablePath, "fixture")
	dependencyWrite(t, kiro.ExecutablePath, "fixture")
	runner := &multiKiroUnavailableRunner{&dependencyFixtureRunner{id: domain.ClientCodex, claude: dependencyClaudeListing{root: codex.ConfigRoot}}}
	f, _ := newDependencyHarness(t, repo, []domain.DetectedClient{codex, kiro}, installer.Config{Runner: runner, EnableNativeObserver: true})
	head := exec.CommandContext(t.Context(), "git", "rev-parse", "HEAD")
	head.Dir = repo
	out, err := head.Output()
	if err != nil {
		t.Fatal(err)
	}
	return f, githubIdentity("acme/demo", strings.TrimSpace(string(out)), ""), runner
}

// These cases use real saved CLI commands, Git acquisition, managed files and
// receipts. The unavailable duplex capability and Codex native listing are
// fixtures, not evidence of a loaded Kiro session or authenticated MCP.
func TestSavedMultiTargetPreparesKiroAfterCodex(t *testing.T) {
	f, source, runner := savedMultiKiroHarness(t)
	dependencyRun(t, f, "add", source, "--target", "codex,kiro", "--yes", "--format", "json")
	assertSavedCodexKiro(t, f, runner)
}

func TestSavedSeparateTargetPreparesKiroAfterCodex(t *testing.T) {
	f, source, runner := savedMultiKiroHarness(t)
	dependencyRun(t, f, "add", source, "--target", "codex", "--yes", "--format", "json")
	seed := loadSavedKiroState(t, f)
	if len(seed.Installations) != 1 || len(seed.EnvironmentReceipts) != 1 {
		t.Fatalf("Codex seed lacks exactly one saved installation and receipt: %+v", seed)
	}
	codex := savedJourneyBinding(t, seed, "codex")
	native := savedJourneyTree(t, codex.NativeProfileRoot)
	managed := savedJourneyTree(t, codex.TargetLocator)
	mutations := runner.mutations
	dependencyRun(t, f, "add", source, "--target", "kiro", "--yes", "--format", "json")
	shared := assertSavedCodexKiro(t, f, runner)
	if shared.Installations[0].InstallationID != seed.Installations[0].InstallationID ||
		shared.Installations[0].Source != seed.Installations[0].Source ||
		!reflect.DeepEqual(codex, savedJourneyBinding(t, shared, "codex")) ||
		!reflect.DeepEqual(native, savedJourneyTree(t, codex.NativeProfileRoot)) ||
		!reflect.DeepEqual(managed, savedJourneyTree(t, codex.TargetLocator)) ||
		runner.mutations != mutations {
		t.Fatal("Kiro-only add replaced the existing Codex installation, binding, files or native registration")
	}
	if !containsSavedKiroReceipt(shared, seed.EnvironmentReceipts[0]) {
		t.Fatal("Kiro-only add replaced the original Codex owner receipt")
	}
	mp, lp := f.app.dependencyPaths()
	stateBefore, manifestBefore, lockBefore := dependencyRead(t, f.store.Path), dependencyRead(t, mp), dependencyRead(t, lp)
	dependencyRun(t, f, "add", source, "--target", "kiro", "--yes", "--format", "json")
	if stateBefore != dependencyRead(t, f.store.Path) || manifestBefore != dependencyRead(t, mp) ||
		lockBefore != dependencyRead(t, lp) || runner.mutations != mutations || runner.duplex != 0 {
		t.Fatal("repeat Kiro add changed saved agreement or performed native activation")
	}

	dependencyRun(t, f, "remove", shared.Installations[0].InstallationID, "--target", "kiro", "--yes", "--format", "json")
	remaining := loadSavedKiroState(t, f)
	if len(remaining.Installations) != 1 || len(remaining.Installations[0].Clients) != 1 ||
		len(remaining.EnvironmentReceipts) != 1 || remaining.Installations[0].InstallationID != seed.Installations[0].InstallationID ||
		!containsSavedKiroReceipt(remaining, seed.EnvironmentReceipts[0]) ||
		!reflect.DeepEqual(codex, savedJourneyBinding(t, remaining, "codex")) ||
		!reflect.DeepEqual(native, savedJourneyTree(t, codex.NativeProfileRoot)) ||
		!reflect.DeepEqual(managed, savedJourneyTree(t, codex.TargetLocator)) || runner.mutations != mutations || runner.duplex != 0 {
		t.Fatal("targeted Kiro removal changed the remaining Codex installation or owner")
	}
}

func loadSavedKiroState(t *testing.T, f cliFixture) domain.StateFileV2 {
	t.Helper()
	state, err := f.store.Load()
	if err != nil {
		t.Fatal(err)
	}
	return state
}

func containsSavedKiroReceipt(state domain.StateFileV2, expected domain.EnvironmentReceipt) bool {
	for _, receipt := range state.EnvironmentReceipts {
		if reflect.DeepEqual(expected, receipt) {
			return true
		}
	}
	return false
}

func assertSavedCodexKiro(t *testing.T, f cliFixture, runner *multiKiroUnavailableRunner) domain.StateFileV2 {
	t.Helper()
	state := loadSavedKiroState(t, f)
	if len(state.Installations) != 1 || len(state.Installations[0].Clients) != 2 || len(state.EnvironmentReceipts) != 2 {
		t.Fatalf("expected one shared installation, two bindings and two owner receipts: %+v", state)
	}
	installation := state.Installations[0]
	codex, kiro := savedJourneyBinding(t, state, "codex"), savedJourneyBinding(t, state, "kiro")
	if codex.Activation != domain.ActivationActive || codex.Verification != domain.VerificationInstalled {
		t.Fatalf("Codex fixture registration was not verified: %+v", codex)
	}
	if kiro.Scope != string(domain.ScopeUser) || kiro.InstallIntent != domain.InstallIntentPrepare ||
		kiro.Materialization != domain.MaterializationMaterialized || kiro.Activation != domain.ActivationPrepared ||
		kiro.Verification != domain.VerificationPackageValid || kiro.Authentication != domain.AuthenticationNotChecked ||
		kiro.PendingNativeIntent != nil || kiro.NativeActivationAttempt != "" || runner.duplex != 0 {
		t.Fatalf("Kiro lost its file-only contract or attempted ACP: %+v, calls=%d", kiro, runner.duplex)
	}
	seen := map[string]bool{}
	for _, receipt := range state.EnvironmentReceipts {
		binding, ok := installation.Clients[receipt.ClientBindingID]
		if !ok || receipt.InstallationID != installation.InstallationID || receipt.ClientID != binding.ClientID ||
			receipt.EnvironmentID == "" || receipt.Alias == "" || receipt.SourceKey == "" || seen[receipt.ClientID] {
			t.Fatalf("invalid shared owner receipt: %+v", receipt)
		}
		seen[receipt.ClientID] = true
	}
	a, b := state.EnvironmentReceipts[0], state.EnvironmentReceipts[1]
	if a.EnvironmentID != b.EnvironmentID || a.Alias != b.Alias || a.SourceKey != b.SourceKey || a.PackageDigest != b.PackageDigest {
		t.Fatal("saved targets disagree on environment, alias or package pin")
	}
	for _, binding := range []domain.ClientBinding{codex, kiro} {
		if len(savedJourneyTree(t, binding.TargetLocator)) == 0 {
			t.Fatalf("missing materialized package for %s", binding.ClientID)
		}
	}
	return state
}

func TestSavedSeparateTargetRetainsPreparedKiroWhenAddingCodex(t *testing.T) {
	f, source, runner := savedMultiKiroHarness(t)
	dependencyRun(t, f, "add", source, "--target", "kiro", "--yes", "--format", "json")
	seed := loadSavedKiroState(t, f)
	if len(seed.Installations) != 1 || len(seed.EnvironmentReceipts) != 1 {
		t.Fatalf("Kiro seed lacks exactly one installation and receipt: %+v", seed)
	}
	kiro := savedJourneyBinding(t, seed, "kiro")
	if kiro.InstallIntent != domain.InstallIntentPrepare || kiro.Activation != domain.ActivationPrepared ||
		kiro.Verification != domain.VerificationPackageValid || runner.duplex != 0 {
		t.Fatalf("Kiro seed was not prepared: %+v", kiro)
	}
	managed := savedJourneyTree(t, kiro.TargetLocator)
	dependencyRun(t, f, "add", source, "--target", "codex", "--yes", "--format", "json")
	shared := assertSavedCodexKiro(t, f, runner)
	if shared.Installations[0].InstallationID != seed.Installations[0].InstallationID ||
		!reflect.DeepEqual(kiro, savedJourneyBinding(t, shared, "kiro")) ||
		!reflect.DeepEqual(managed, savedJourneyTree(t, kiro.TargetLocator)) ||
		!containsSavedKiroReceipt(shared, seed.EnvironmentReceipts[0]) {
		t.Fatal("Codex-only add changed the prepared Kiro binding, package or owner")
	}
	mutations := runner.mutations
	mp, lp := f.app.dependencyPaths()
	stateBefore, manifestBefore, lockBefore := dependencyRead(t, f.store.Path), dependencyRead(t, mp), dependencyRead(t, lp)
	dependencyRun(t, f, "add", source, "--target", "kiro,codex", "--yes", "--format", "json")
	if stateBefore != dependencyRead(t, f.store.Path) || manifestBefore != dependencyRead(t, mp) ||
		lockBefore != dependencyRead(t, lp) || runner.mutations != mutations || runner.duplex != 0 {
		t.Fatal("reordered repeated saved add changed agreement or attempted native activation")
	}
}
