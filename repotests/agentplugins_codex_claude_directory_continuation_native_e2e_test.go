package pluginkitairepo_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
)

// This is the complete A01 transition on the real signed Context7 release.
// Codex and Claude use the actual pinned binaries and scanner. Cursor's User
// lane prepares files only: a disposable editor-presence fixture admits the
// old install, then disappears. No Cursor executable or runtime is supplied.
func TestAgentpluginsCodexClaudeNativeDirectoryContinuationWithRetainedCursor(t *testing.T) {
	if os.Getenv("AGENTPLUGINS_DUAL_CODEX_CLAUDE_NATIVE_E2E") != "1" {
		t.Skip("opt-in real pinned Codex and Claude Directory continuation E2E")
	}
	nativeRequireDisposable(t)
	codexBin := nativeBinary(t, "AGENTPLUGINS_CODEX_BIN")
	claudeBin := claudeNativeBinary(t, "AGENTPLUGINS_CLAUDE_BIN")
	installer := nativeBinary(t, "AGENTPLUGINS_INSTALLER_BIN")
	if want := os.Getenv("AGENTPLUGINS_CODEX_SHA256"); len(want) != 64 || nativeSHA(t, codexBin) != want {
		t.Fatal("Codex binary pin mismatch")
	}
	if want := os.Getenv("AGENTPLUGINS_CLAUDE_SHA256"); len(want) != 64 || claudeSHA256(t, claudeBin) != want {
		t.Fatal("Claude binary pin mismatch")
	}

	f := newNativeFixture(t, true)
	f.ClientBinDir = filepath.Dir(codexBin)
	nativeProvisionScanner(t, f)
	nativeWrite(t, filepath.Join(f.CodexHome, "config.toml"), []byte("cli_auth_credentials_store = \"file\"\nmcp_oauth_credentials_store = \"file\"\n[analytics]\nenabled = false\n[feedback]\nenabled = false\n"), 0600)
	claudeHome := filepath.Join(f.Root, "claude-config")
	if err := os.MkdirAll(claudeHome, 0700); err != nil {
		t.Fatal(err)
	}
	claude := &claudeNativeFixture{Root: f.Root, Home: f.Home, ConfigDir: claudeHome,
		StateHome: filepath.Join(f.Root, "installer-state"), transcriptSHA256: map[string]string{}}
	env := append(f.env(filepath.Dir(codexBin)), "CLAUDE_CONFIG_DIR="+claudeHome,
		"DISABLE_AUTOUPDATER=1", "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1")
	statePath := filepath.Join(f.Root, "installer-state", "state-v2.json")
	manifestPath := filepath.Join(f.Root, "installer-state", "uap.toml")
	lockPath := filepath.Join(f.Root, "installer-state", "uap.lock")
	cursorRoot := filepath.Join(f.Home, ".cursor")
	foreign := filepath.Join(cursorRoot, "foreign.txt")
	nativeWrite(t, foreign, []byte("unrelated Cursor profile data\n"), 0600)

	marker := directoryContinuationCursorPresence(t, f)
	result, err := commandsRunInstaller(t, f.Root, f.Project, env, installer, "three-target-seed",
		"add", directorySitePlugin, "--scope", "user", "--no-save", "--target", "codex,cursor")
	if err != nil {
		t.Fatalf("imperative signed Context7 seed failed: %v %+v", err, result)
	}
	seedState := directorySiteReadContinuationState(t, statePath)
	seed := directoryContinuationInstallation(t, seedState, 2, 0)
	codex := directoryContinuationBinding(t, seed, "codex")
	cursor := directoryContinuationBinding(t, seed, "cursor")
	if codex.Verification != domain.VerificationInstalled || codex.NativeProfileRoot != f.CodexHome {
		t.Fatalf("incorrect genuine Codex seed: %+v", codex)
	}
	if cursor.TargetLocator != filepath.Join(cursorRoot, "plugins", "local", cursor.PhysicalArtifact) ||
		cursor.Activation != domain.ActivationManual || cursor.Verification != domain.VerificationPackageValid {
		t.Fatalf("Cursor seed must remain file-only/manual, not runtime-qualified: %+v", cursor)
	}
	for _, path := range []string{manifestPath, lockPath} {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatalf("imperative seed unexpectedly saved intent %s: %v", path, err)
		}
	}
	directorySiteCodexInventory(t, f, codexBin, codex, true, "three-target-seed")
	codexTree := nativeTreeDigest(t, codex.TargetLocator)
	cursorTree := nativeTreeDigest(t, cursorRoot)
	dataTrees := map[string]string{}
	for id, receipt := range seed.DataReceipts {
		nativeRequireContained(t, f.Root, receipt.Locator)
		nativeWrite(t, filepath.Join(receipt.Locator, "continuation-data-sentinel.txt"), []byte("retained Context7 data\n"), 0600)
		dataTrees[id] = nativeTreeDigest(t, receipt.Locator)
	}
	nativeRequireContained(t, f.Root, marker)
	if err := os.RemoveAll(marker); err != nil {
		t.Fatal(err)
	}

	args := []string{"add", directorySitePlugin, "--scope", "user", "--target", "codex,claude"}
	result, err = commandsRunInstaller(t, f.Root, f.Project, env, installer, "three-target-add", args...)
	if err != nil || result["result"] != "success" {
		t.Fatalf("ordinary Context7 continuation failed: %v %+v", err, result)
	}
	assertDirectoryContinuationUnion(t, statePath, lockPath, seed, codex, cursor, codexTree, cursorRoot, cursorTree, dataTrees)
	current := directoryContinuationInstallation(t, directorySiteReadContinuationState(t, statePath), 3, 3)
	claudeBinding := directoryContinuationBinding(t, current, "claude")
	if claudeBinding.Verification != domain.VerificationInstalled || filepath.Dir(claudeBinding.TargetLocator) != filepath.Join(claudeHome, "skills") {
		t.Fatalf("Claude was not installed in the selected native profile: %+v", claudeBinding)
	}
	directorySiteCodexInventory(t, f, codexBin, codex, true, "three-target-adopted")
	directoryContinuationClaudeInventory(t, claude, claudeBin, claudeBinding)
	manifestSHA, lockSHA := nativeSHA(t, manifestPath), nativeSHA(t, lockPath)

	result, err = commandsRunInstaller(t, f.Root, f.Project, env, installer, "three-target-replay", args...)
	if err != nil || result["result"] != "success" {
		t.Fatalf("ordinary Context7 replay failed: %v %+v", err, result)
	}
	result, err = commandsRunInstaller(t, f.Root, f.Project, env, installer, "three-target-sync",
		"deps", "sync", "--scope", "user", "--locked", "--yes")
	if err != nil {
		t.Fatalf("locked sync lost the retained Cursor target: %v %+v", err, result)
	}
	assertDirectoryContinuationUnion(t, statePath, lockPath, seed, codex, cursor, codexTree, cursorRoot, cursorTree, dataTrees)
	if nativeSHA(t, manifestPath) != manifestSHA || nativeSHA(t, lockPath) != lockSHA {
		t.Fatal("repeat/sync changed accepted portable intent")
	}
	directorySiteCodexInventory(t, f, codexBin, codex, true, "three-target-synced")
	nativeJSON(t, filepath.Join(f.Root, "directory-three-target-continuation.json"), map[string]any{
		"status": "passed", "installation_id": seed.InstallationID, "revision": seed.Source.ResolvedRevision,
		"targets": []string{"claude", "codex", "cursor"}, "tree_digest": seed.Source.TreeDigest,
		"genuine_codex_claude_discovery": true, "cursor_prepared_files_preserved": true,
		"cursor_runtime_provisioned": false, "cursor_runtime_qualified": false,
	})
}

// Use only the existing detector's file/directory presence surfaces. These
// markers are not executable substitutes for Cursor and never assert discovery.
func directoryContinuationCursorPresence(t *testing.T, f *nativeFixture) string {
	t.Helper()
	var marker string
	switch runtime.GOOS {
	case "darwin":
		marker = filepath.Join(f.Home, "Applications", "Cursor.app")
		if err := os.MkdirAll(marker, 0700); err != nil {
			t.Fatal(err)
		}
	case "linux":
		marker = filepath.Join(f.Root, "xdg-data", "applications", "cursor.desktop")
		nativeWrite(t, marker, []byte("[Desktop Entry]\nName=Cursor test presence only\nType=Application\n"), 0600)
	case "windows":
		marker = filepath.Join(f.Home, "AppData", "Local", "Programs", "cursor", "Cursor.exe")
		nativeWrite(t, marker, []byte("non-executable Cursor editor presence fixture\n"), 0600)
	default:
		t.Fatal("unsupported native proof platform")
	}
	return marker
}

func directoryContinuationInstallation(t *testing.T, state domain.StateFileV2, clients, receipts int) domain.Installation {
	t.Helper()
	if len(state.Installations) != 1 || len(state.EnvironmentReceipts) != receipts {
		t.Fatalf("wrong continuation installation/receipt count: %+v", state)
	}
	installation := state.Installations[0]
	if installation.DeclaredName != directorySitePlugin || installation.OriginMode != domain.OriginModeDirectory ||
		installation.Directory == nil || installation.Directory.ProductID != directorySitePlugin ||
		installation.Directory.DistributionID != directorySiteDistribution || installation.Directory.DesiredReleaseSequence == 0 ||
		installation.Source.ResolvedRevision != directorySiteRevision || len(installation.Clients) != clients {
		t.Fatalf("wrong signed Context7 pin or target count: %+v", installation)
	}
	return installation
}

func directoryContinuationBinding(t *testing.T, installation domain.Installation, client string) domain.ClientBinding {
	t.Helper()
	var out domain.ClientBinding
	for _, binding := range installation.Clients {
		if binding.ClientID != client {
			continue
		}
		if out.ClientBindingID != "" {
			t.Fatalf("duplicate %s binding", client)
		}
		out = binding
	}
	if out.ClientBindingID == "" || out.Scope != "user" || out.TargetLocator == "" || out.PhysicalArtifact == "" {
		t.Fatalf("missing or invalid %s binding: %+v", client, out)
	}
	return out
}

func assertDirectoryContinuationUnion(t *testing.T, statePath, lockPath string, seed domain.Installation, codex, cursor domain.ClientBinding, codexTree, cursorRoot, cursorTree string, dataTrees map[string]string) {
	t.Helper()
	state := directorySiteReadContinuationState(t, statePath)
	current := directoryContinuationInstallation(t, state, 3, 3)
	if current.InstallationID != seed.InstallationID || current.Source.SourceBindingID != seed.Source.SourceBindingID ||
		current.Source.TreeDigest != seed.Source.TreeDigest || current.Directory.FeedID != seed.Directory.FeedID ||
		current.Directory.DesiredReleaseSequence != seed.Directory.DesiredReleaseSequence {
		t.Fatal("continuation changed the original UUID or signed release identity")
	}
	gotCodex := directoryContinuationBinding(t, current, "codex")
	gotCursor := directoryContinuationBinding(t, current, "cursor")
	if !reflect.DeepEqual(gotCodex, codex) || !reflect.DeepEqual(gotCursor, cursor) ||
		nativeTreeDigest(t, codex.TargetLocator) != codexTree || nativeTreeDigest(t, cursorRoot) != cursorTree {
		t.Fatal("continuation changed old bindings, lifecycle facts or prepared bytes")
	}
	for id, digest := range dataTrees {
		previous := seed.DataReceipts[id]
		retained, ok := current.DataReceipts[id]
		if !ok || retained.DataReceiptID != previous.DataReceiptID || retained.Locator != previous.Locator ||
			retained.OwnershipDigest != previous.OwnershipDigest || nativeTreeDigest(t, retained.Locator) != digest {
			t.Fatalf("old owned plugin data changed: %s", id)
		}
	}
	body, err := os.ReadFile(lockPath)
	if err != nil {
		t.Fatal(err)
	}
	var lock environment.Lock
	if err := json.Unmarshal(body, &lock); err != nil || len(lock.Packages) != 1 {
		t.Fatalf("invalid three-target portable lock: %v %+v", err, lock)
	}
	pin := lock.Packages[0]
	if !reflect.DeepEqual(pin.Targets, []string{"claude", "codex", "cursor"}) || pin.Source.Registry == nil ||
		pin.TreeDigest != seed.Source.TreeDigest || pin.Source.Registry.Commit != seed.Source.ResolvedRevision ||
		pin.ManifestDigest != seed.Package.ManifestDigest || pin.Source.Registry.FeedID != seed.Directory.FeedID ||
		pin.Source.Registry.DistributionID != seed.Directory.DistributionID ||
		pin.Source.Registry.ReleaseSequence != seed.Directory.DesiredReleaseSequence {
		t.Fatalf("portable lock lost target union or exact pin: %+v", pin)
	}
	seen := map[string]bool{}
	for _, receipt := range state.EnvironmentReceipts {
		binding := directoryContinuationBinding(t, current, receipt.ClientID)
		if seen[receipt.ClientID] || receipt.InstallationID != seed.InstallationID ||
			receipt.ClientBindingID != binding.ClientBindingID || receipt.PackageDigest != pin.TreeDigest ||
			receipt.SourceKey != pin.SourceKey || receipt.Alias != pin.Alias ||
			receipt.EnvironmentID != environment.EnvironmentUserDefault || receipt.Phase != "committed" {
			t.Fatalf("invalid local ownership receipt: %+v", receipt)
		}
		seen[receipt.ClientID] = true
	}
	for _, target := range pin.Targets {
		if !seen[target] {
			t.Fatalf("missing receipt for %s", target)
		}
	}
}

func directoryContinuationClaudeInventory(t *testing.T, f *claudeNativeFixture, binary string, binding domain.ClientBinding) {
	t.Helper()
	count := 0
	for _, entry := range claudePluginList(t, f, binary, "three-target-claude") {
		if entry.ID != directorySitePlugin+"@skills-dir" {
			continue
		}
		if !entry.Enabled || entry.InstallPath != binding.TargetLocator || entry.Scope != "user" {
			t.Fatalf("Claude native Context7 entry mismatches the new binding: %+v", entry)
		}
		count++
	}
	if count != 1 {
		t.Fatalf("Claude native Context7 entry count=%d", count)
	}
	details := claudePluginDetails(t, f, binary, directorySitePlugin+"@skills-dir", "three-target-claude-details")
	if !strings.Contains(details, directorySiteSkill) || !strings.Contains(details, "Skills (1)") ||
		!strings.Contains(details, "MCP servers (1)") {
		t.Fatalf("Claude did not discover Context7 Skill and MCP: %s", details)
	}
}
