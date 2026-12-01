package pluginkitairepo_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

// This is an additional project case. The required user/global browser
// lifecycle remains separate and keeps its original source and assertions.
func TestAgentpluginsCodexClaudeNativeBrowserProjectSkillsLifecycle(t *testing.T) {
	if os.Getenv("AGENTPLUGINS_NATIVE_BROWSER_LIVE") != "1" {
		t.Skip("opt-in genuine project browser proof in the Linux Codex lane")
	}
	if runtime.GOOS != "linux" || os.Getenv("AGENTPLUGINS_DUAL_CODEX_CLAUDE_NATIVE_E2E") != "1" {
		t.Fatal("project browser proof requires both qualified native clients on Linux")
	}
	nativeRequireDisposable(t)
	for _, surface := range []struct {
		name    string
		install func(*testing.T, *browserProjectFixture)
	}{
		{"browser", func(t *testing.T, f *browserProjectFixture) {
			nativeBrowserSkillsScenario(t, f.codex.base, f.codex.installer, f.env, "project-anthropic", nativeAnthropicSource)
		}},
		{"terminal", nativeTerminalProjectSkillsInstall},
	} {
		t.Run(surface.name, func(t *testing.T) {
			nativeProjectSkillsLifecycle(t, surface.name, surface.install)
		})
	}
}

func nativeProjectSkillsLifecycle(t *testing.T, surface string, install func(*testing.T, *browserProjectFixture)) {
	t.Helper()
	f := newBrowserProjectFixture(t)
	base := f.codex.base
	evidence := map[string]any{"source": nativeAnthropicSource, "scope": "project", "surface": surface, "model_request": false,
		"source_identity": nativeBrowserProjectIdentity(t), "installer_sha256": nativeSHA(t, f.codex.installer),
		"codex_sha256": nativeSHA(t, f.codex.client), "claude_sha256": nativeSHA(t, f.claude.client),
		"codex_version": os.Getenv("AGENTPLUGINS_CODEX_VERSION"), "claude_version": os.Getenv("AGENTPLUGINS_CLAUDE_VERSION"),
		"status": "failed"}
	defer func() { nativeJSON(t, filepath.Join(base.Root, "native-project-example-evidence.json"), evidence) }()
	f.trust(t, false)
	f.codexInventory(t, "example-before", map[string]bool{})
	install(t, f)
	wanted := map[string]bool{"docx/codex": true, "docx/claude": true, "frontend-design/codex": true, "frontend-design/claude": true}
	original := f.state(t, wanted)
	f.trust(t, true)
	f.codexInventory(t, "example-installed", wanted)
	f.claudeInventory(t, "example-installed", original, true)
	evidence["installed_bindings"] = 4

	before := nativeSHA(t, filepath.Join(base.Project, ".uap", "state-v2.json"))
	owned := browserProjectTrees(t, original)
	result, err := commandsRunInstaller(t, base.Root, base.Project, f.env, f.codex.installer, "example-repeat",
		"skills", "add", nativeAnthropicSource, "--skill", "docx", "--skill", "frontend-design", "--target", "codex,claude",
		"--scope", "project", "--project-root", base.Project, "--no-ui", "--yes")
	browserProjectReadyResult(t, result, err)
	repeated := f.state(t, wanted)
	if nativeSHA(t, filepath.Join(base.Project, ".uap", "state-v2.json")) != before ||
		!reflect.DeepEqual(original, repeated) || !maps.Equal(owned, browserProjectTrees(t, repeated)) {
		t.Fatal("unchanged four-binding replay altered saved ownership or full native payloads")
	}
	f.trust(t, true)
	f.codexInventory(t, "example-repeated", wanted)
	f.claudeInventory(t, "example-repeated", original, true)
	evidence["repeat_readiness"] = "ready"

	// Remove just one target of one Skill first. The other three exact bindings
	// and the selected Claude trust must survive this ordinary public command.
	f.remove(t, "example-selective-remove", original["docx/codex"])
	delete(wanted, "docx/codex")
	remaining := f.state(t, wanted)
	for key, item := range remaining {
		if !reflect.DeepEqual(item, original[key]) {
			t.Fatalf("selective removal changed sibling %s", key)
		}
	}
	for path, digest := range browserProjectTrees(t, remaining) {
		if owned[path] != digest {
			t.Fatal("selective removal changed a remaining owned tree")
		}
	}
	f.codexInventory(t, "example-selective-removed", wanted)
	f.claudeInventory(t, "example-selective-removed", original, true)
	evidence["selective_remaining_bindings"] = 3
	for _, key := range []string{"frontend-design/codex", "docx/claude", "frontend-design/claude"} {
		f.remove(t, "example-final-remove-"+strings.ReplaceAll(key, "/", "-"), original[key])
	}
	f.state(t, map[string]bool{})
	f.codexInventory(t, "example-removed", map[string]bool{})
	f.claudeInventory(t, "example-removed", original, false)
	f.trust(t, true)
	evidence["status"], evidence["final_bindings"], evidence["foreign_preserved"] = "passed", 0, true
}

// An independently authored Codex Skill collides with one requested name.
// Both official client binaries are present, other targets must be absent from
// the selector, and only Claude receives a fresh UAP-owned binding.
func TestAgentpluginsCodexClaudeNativeMixedProjectSkillsLifecycle(t *testing.T) {
	if os.Getenv("AGENTPLUGINS_CODEX_PROJECT_NATIVE_E2E") != "1" {
		t.Skip("opt-in genuine dual-client mixed-state project proof")
	}
	if os.Getenv("AGENTPLUGINS_DUAL_CODEX_CLAUDE_NATIVE_E2E") != "1" {
		t.Fatal("mixed-state project proof requires both qualified native clients")
	}
	nativeRequireDisposable(t)
	surface := "terminal-mixed-foreign"
	if runtime.GOOS == "windows" {
		surface = "terminal-plain-mixed-foreign"
	} else if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Fatal("mixed native keyboard proof requires a supported host")
	}
	f := newBrowserProjectFixture(t)
	base := f.codex.base
	foreignRoot := filepath.Join(base.Project, ".agents", "skills")
	foreign := filepath.Join(foreignRoot, "docx", "SKILL.md")
	f.codex.foreign(t, foreign, "---\nname: docx\ndescription: Independently installed inert Skill\n---\nPreserve this external Skill.\n")
	before := nativeTreeDigest(t, foreignRoot)
	foreignWanted := map[string]bool{"docx/codex": true}
	absentPaths := mixedAbsentOpenCodePaths(base, f.codex.otherProject)
	requireAbsent := func() {
		t.Helper()
		if err := requireMixedAbsentPaths(absentPaths); err != nil {
			t.Fatal("unexpected effect on uninstalled OpenCode", err)
		}
	}
	requireAbsent()
	evidence := map[string]any{
		"status": "failed", "scope": "project", "surface": surface, "os": runtime.GOOS, "arch": runtime.GOARCH,
		"source_identity": nativeBrowserProjectIdentity(t), "source": nativeAnthropicSource,
		"installer_sha256": nativeSHA(t, f.codex.installer), "codex_sha256": nativeSHA(t, f.codex.client),
		"claude_sha256": nativeSHA(t, f.claude.client), "codex_version": os.Getenv("AGENTPLUGINS_CODEX_VERSION"),
		"claude_version": os.Getenv("AGENTPLUGINS_CLAUDE_VERSION"), "model_request": false,
	}
	defer func() { nativeJSON(t, filepath.Join(base.Root, "native-project-example-evidence.json"), evidence) }()
	f.trust(t, false)
	f.codexInventory(t, "mixed-foreign-before", foreignWanted)
	evidence["external_native_discovery"] = true
	f.claudeInventory(t, "mixed-foreign-before", nil, false)
	f.trust(t, false)
	evidence["external_plugin_native_discovery"] = true
	custody := writeMixedCustodyBaseline(t, f, absentPaths)
	custodySHA := nativeSHA(t, custody)

	// First prove that UAP refuses the requested collision rather than adopting
	// or rewriting the independently installed Skill.
	result, err := commandsRunInstaller(t, base.Root, base.Project, f.env, f.codex.installer, "mixed-collision-refusal",
		"skills", "add", nativeAnthropicSource, "--skill", "docx", "--target", "codex",
		"--scope", "project", "--project-root", base.Project, "--no-ui", "--yes")
	var exit *exec.ExitError
	message, _ := result["message"].(string)
	if !errors.As(err, &exit) || exit.ExitCode() != 1 || result["code"] != "FOREIGN_DESTINATION" ||
		!strings.Contains(message, ".agents/skills/docx/SKILL.md") ||
		strings.Contains(message, base.Project) || strings.Contains(message, base.Home) {
		t.Fatalf("expected typed, project-relative collision refusal, got %v %+v", err, result)
	}
	for _, relative := range []string{"uap.toml", "uap.lock", filepath.Join(".uap", "state-v2.json")} {
		if _, err := os.Lstat(filepath.Join(base.Project, relative)); !os.IsNotExist(err) {
			t.Fatalf("collision created managed state at %s: %v", relative, err)
		}
	}
	requireForeign := func() {
		t.Helper()
		if nativeTreeDigest(t, foreignRoot) != before {
			t.Fatal("unselected external Codex Skill tree changed")
		}
		requireAbsent()
		f.codex.requireForeign(t)
		f.claude.requireForeign(t)
	}
	requireForeign()
	evidence["typed_collision_refusal"] = true

	nativeTerminalProjectSkillsInstallMode(t, f, true)
	if nativeSHA(t, custody) != custodySHA {
		t.Fatal("terminal journey changed its original custody baseline")
	}
	wanted := map[string]bool{"docx/claude": true, "frontend-design/claude": true}
	original := f.state(t, wanted)
	if runtime.GOOS == "windows" {
		// Bind each displayed physical destination to the actual owned receipt,
		// rather than assuming a logical Skill name is its directory name.
		var review struct {
			Bindings map[string]string `json:"review_bindings"`
		}
		body, err := os.ReadFile(filepath.Join(base.Root, "native-terminal-skills.json"))
		if err != nil || len(body) > 1<<20 || json.Unmarshal(body, &review) != nil || len(review.Bindings) != len(original) {
			t.Fatal("missing accepted Windows review bindings")
		}
		for _, skill := range []string{"docx", "frontend-design"} {
			if review.Bindings[skill] != filepath.ToSlash(original[skill+"/claude"].binding.TargetLocator) {
				t.Fatalf("accepted Windows review destination differs from receipt for %s", skill)
			}
		}
	}
	f.trust(t, true)
	f.codexInventory(t, "mixed-installed", foreignWanted)
	f.claudeInventory(t, "mixed-installed", original, true)
	requireForeign()
	evidence["installed_bindings"] = len(original)

	stateBefore := nativeSHA(t, filepath.Join(base.Project, ".uap", "state-v2.json"))
	owned := browserProjectTrees(t, original)
	result, err = commandsRunInstaller(t, base.Root, base.Project, f.env, f.codex.installer, "mixed-repeat",
		"skills", "add", nativeAnthropicSource, "--skill", "docx", "--skill", "frontend-design", "--target", "claude",
		"--scope", "project", "--project-root", base.Project, "--no-ui", "--yes")
	browserProjectReadyResultFor(t, result, err, wanted)
	repeated := f.state(t, wanted)
	if nativeSHA(t, filepath.Join(base.Project, ".uap", "state-v2.json")) != stateBefore ||
		!reflect.DeepEqual(original, repeated) || !maps.Equal(owned, browserProjectTrees(t, repeated)) {
		t.Fatal("mixed replay changed saved receipts or owned Skill payloads")
	}
	requireForeign()
	f.codexInventory(t, "mixed-repeated", foreignWanted)
	f.claudeInventory(t, "mixed-repeated", original, true)
	evidence["repeat_readiness"] = "ready"

	// Reproduce a partial installation on an already mixed host: one exact
	// owned package is missing, its sibling is intact, and the two independently
	// installed native components must remain outside UAP's repair authority.
	restored := repairMixedProjectSkill(t, f, original, wanted, owned)
	requireForeign()
	f.trust(t, true)
	f.codexInventory(t, "mixed-repaired", foreignWanted)
	f.claudeInventory(t, "mixed-repaired", restored, true)
	evidence["partial_owned_repair_verified"] = true

	for _, key := range []string{"docx/claude", "frontend-design/claude"} {
		f.remove(t, "mixed-remove-"+strings.ReplaceAll(key, "/", "-"), restored[key])
		requireForeign()
	}
	f.state(t, map[string]bool{})
	f.codexInventory(t, "mixed-removed", foreignWanted)
	f.claudeInventory(t, "mixed-removed", restored, false)
	f.trust(t, true)
	requireAbsent()
	evidence["absent_opencode_unchanged"] = true
	evidence["external_plugin_native_preserved"] = true
	evidence["status"], evidence["final_bindings"], evidence["foreign_preserved"] = "passed", 0, true
}

// writeMixedCustodyBaseline carries the already observed native authorities
// across both terminal sessions. Never rebaseline after a refused operation.
func writeMixedCustodyBaseline(t *testing.T, f *browserProjectFixture, absent []string) string {
	t.Helper()
	root := f.codex.base.Root
	relative := func(path string) string {
		t.Helper()
		rel, err := filepath.Rel(root, path)
		if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			t.Fatalf("mixed custody escapes disposable fixture: %s: %v", path, err)
		}
		return filepath.ToSlash(rel)
	}
	foreign := maps.Clone(f.codex.unchanged)
	maps.Copy(foreign, f.claude.foreign)
	// Native registration itself matters, not just the cache payload and
	// enabled preference. Neither review nor decline may mutate these files.
	for _, name := range []string{"installed_plugins.json", "known_marketplaces.json"} {
		path := filepath.Join(f.claude.base.ConfigDir, "plugins", name)
		nativeRequireContained(t, root, path)
		foreign[path] = nativeSHA(t, path)
	}
	files := map[string]string{}
	for path, digest := range foreign {
		nativeRequireContained(t, root, path)
		if nativeSHA(t, path) != digest {
			t.Fatal("original foreign custody changed before terminal proof")
		}
		files[relative(path)] = digest
	}
	missing := make([]string, 0, len(absent))
	for _, path := range absent {
		missing = append(missing, relative(path))
	}
	receipt := filepath.Join(root, "native-project-mixed-custody.json")
	nativeJSON(t, receipt, map[string]any{"foreign_files": files, "absent_paths": missing})
	return receipt
}

// mixedAbsentOpenCodePaths names only disposable fixture paths: OpenCode has
// no binary or configuration in this mixed host's admitted selector. Check
// both its native layout and possible installer-owned project surfaces.
func mixedAbsentOpenCodePaths(base *nativeFixture, otherProject string) []string {
	paths := []string{
		filepath.Join(base.Root, "xdg-config", "opencode"),
		filepath.Join(base.Root, "xdg-data", "opencode"),
		filepath.Join(base.Root, "xdg-cache", "opencode"),
		filepath.Join(base.Root, "xdg-state", "opencode"),
		filepath.Join(base.Home, ".config", "opencode"),
		filepath.Join(base.Home, ".opencode"),
		filepath.Join(base.Home, "AppData", "Roaming", "opencode"),
		filepath.Join(base.Home, "AppData", "Local", "opencode"),
	}
	for _, project := range []string{base.Project, otherProject} {
		for _, relative := range []string{".opencode", "opencode.json", "opencode.jsonc",
			filepath.Join(".uap", "managed", "clients", "opencode"), filepath.Join(".uap", "clients", "opencode")} {
			paths = append(paths, filepath.Join(project, relative))
		}
	}
	return paths
}

func requireMixedAbsentPaths(paths []string) error {
	for _, path := range paths {
		if _, err := os.Lstat(path); err == nil {
			return fmt.Errorf("absent client path %s is present", path)
		} else if !os.IsNotExist(err) {
			return fmt.Errorf("absent client path %s cannot be inspected: %w", path, err)
		}
	}
	return nil
}

func TestMixedProjectAbsentOpenCodePathsRejectUnexpectedWrites(t *testing.T) {
	root := t.TempDir()
	base := &nativeFixture{Root: root, Home: filepath.Join(root, "home"), Project: filepath.Join(root, "project")}
	paths := mixedAbsentOpenCodePaths(base, filepath.Join(root, "project-B"))
	if err := requireMixedAbsentPaths(paths); err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		if err := os.MkdirAll(path, 0700); err != nil {
			t.Fatal(err)
		}
		if err := requireMixedAbsentPaths(paths); err == nil {
			t.Fatalf("accepted unexpected directory for absent client: %s", path)
		}
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		nativeWrite(t, path, []byte("unexpected absent-client fixture"), 0600)
		if err := requireMixedAbsentPaths(paths); err == nil {
			t.Fatalf("accepted unexpected file for absent client: %s", path)
		}
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	if err := requireMixedAbsentPaths(paths); err != nil {
		t.Fatal(err)
	}
}

// repairMixedProjectSkill deliberately removes only one receipt-owned directory
// in the disposable project. The public saved repair must restore its identity
// and pinned payload, not adopt the foreign Skill or restage an intact sibling.
func repairMixedProjectSkill(t *testing.T, f *browserProjectFixture, original map[string]browserProjectBinding, wanted map[string]bool, owned map[string]string) map[string]browserProjectBinding {
	t.Helper()
	base := f.codex.base
	const selected = "docx/claude"
	const sibling = "frontend-design/claude"
	item := original[selected]
	// The exact selected path was already verified against its ownership
	// receipt and immutable package digest by f.state.
	locator := item.binding.TargetLocator
	if item.alias != "docx" || item.binding.ClientID != "claude" ||
		filepath.Dir(locator) != filepath.Join(base.Project, ".claude", "skills") ||
		locator == original[sibling].binding.TargetLocator {
		t.Fatal("missing distinct selected Claude repair authority")
	}
	nativeRequireContained(t, base.Project, locator)
	if err := os.RemoveAll(locator); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(locator); !os.IsNotExist(err) {
		t.Fatalf("owned repair fixture was not removed: %v", err)
	}
	siblingTrees := map[string]browserProjectBinding{sibling: original[sibling]}
	for path, digest := range browserProjectTrees(t, siblingTrees) {
		if owned[path] != digest {
			t.Fatal("partial fixture changed an intact sibling")
		}
	}
	result, err := commandsRunInstaller(t, base.Root, base.Project, f.env, f.codex.installer, "mixed-repair-docx",
		"repair", item.alias, "--target", "claude", "--scope", "project", "--project-root", base.Project)
	nativeRawUserSavedLifecycleResult(t, "claude", "repair", result, err)
	after := f.state(t, wanted)
	repaired := after[selected]
	if repaired.installation != item.installation || repaired.alias != item.alias || repaired.declared != item.declared ||
		repaired.binding.ClientBindingID != item.binding.ClientBindingID ||
		repaired.binding.PhysicalArtifact != item.binding.PhysicalArtifact ||
		repaired.binding.TargetLocator != locator || repaired.payload != item.payload || repaired.cache != item.cache {
		t.Fatal("partial repair changed selected installation or binding identity")
	}
	if !reflect.DeepEqual(after[sibling], original[sibling]) ||
		!maps.Equal(owned, browserProjectTrees(t, after)) {
		t.Fatal("partial repair changed the sibling receipt or original native payloads")
	}
	return after
}

const nativeTerminalDriverLogLimit = 1 << 20

type nativeTerminalDriverOutput struct {
	body     [nativeTerminalDriverLogLimit]byte
	size     int
	overflow bool
}

func (output *nativeTerminalDriverOutput) Write(body []byte) (int, error) {
	n := copy(output.body[output.size:], body)
	output.size += n
	output.overflow = output.overflow || n < len(body)
	// Keep draining both pipes even after the retained diagnostic is full.
	return len(body), nil
}

func (output *nativeTerminalDriverOutput) Bytes() []byte {
	return output.body[:output.size]
}

func nativeTerminalDriverCommand(ctx context.Context, executable string, args ...string) *exec.Cmd {
	command := exec.CommandContext(ctx, executable, args...)
	// The Python handler closes its Session and preserves failure evidence.
	// WaitDelay still kills an unresponsive driver; its control-socket EOF
	// leaves cleanup of owned PTY jobs to the existing persistent owner.
	if runtime.GOOS != "windows" {
		command.Cancel = func() error { return command.Process.Signal(os.Interrupt) }
	}
	// Windows uses a private kill-on-close Job Object in the existing ConPTY
	// owner; Windows does not support signaling os.Interrupt through this API.
	command.WaitDelay = 5 * time.Second
	return command
}

func nativeTerminalProjectSkillsInstall(t *testing.T, f *browserProjectFixture) {
	t.Helper()
	nativeTerminalProjectSkillsInstallMode(t, f, false)
}

func nativeTerminalProjectSkillsInstallMode(t *testing.T, f *browserProjectFixture, mixed bool) {
	t.Helper()
	pythonKey, sourceKey := "AGENTPLUGINS_NATIVE_BROWSER_PYTHON", "AGENTPLUGINS_NATIVE_BROWSER_SOURCE"
	if mixed {
		pythonKey, sourceKey = "AGENTPLUGINS_NATIVE_PROJECT_PYTHON", "AGENTPLUGINS_NATIVE_PROJECT_SOURCE"
	}
	python := nativeBinary(t, pythonKey)
	source := os.Getenv(sourceKey)
	driverName := "native_skills.py"
	if runtime.GOOS == "windows" && mixed {
		driverName = "native_skills_windows.py"
	}
	driver := filepath.Join(source, "scripts", "terminal-ui", driverName)
	if info, err := os.Stat(driver); !filepath.IsAbs(source) || err != nil || !info.Mode().IsRegular() {
		t.Fatalf("terminal/native tooling file unavailable: %s: %v", driver, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
	defer cancel()
	args := []string{driver, "--installer", f.codex.installer,
		"--root", f.codex.base.Root, "--project", f.codex.base.Project, "--source", nativeAnthropicSource}
	targets := []string{"claude", "codex"}
	if mixed {
		args = append(args, "--mixed-foreign-codex")
		targets = []string{"claude"}
	}
	command := nativeTerminalDriverCommand(ctx, python, args...)
	command.Dir = source
	command.Env = append(append([]string(nil), f.env...), "TERM=xterm-256color", "CI=1",
		"AGENTPLUGINS_NATIVE_DISPOSABLE_HOSTED=1", "GITHUB_ACTIONS=true", "RUNNER_ENVIRONMENT=github-hosted")
	var output nativeTerminalDriverOutput
	command.Stdout, command.Stderr = &output, &output
	err := command.Run()
	nativeWrite(t, filepath.Join(f.codex.base.Root, "native-terminal-driver.log"), output.Bytes(), 0600)
	if output.overflow {
		t.Fatal("terminal/native driver diagnostic exceeded its 1 MiB evidence bound")
	}
	if err != nil || ctx.Err() != nil {
		t.Fatalf("terminal/native install failed: %v; deadline=%v\n%s", err, ctx.Err(), nativeBrowserReportTail(output.Bytes()))
	}
	body, err := os.ReadFile(filepath.Join(f.codex.base.Root, "native-terminal-skills.json"))
	type mixedCustodyReport struct {
		ForeignFilesVerified int `json:"foreign_files_verified"`
		AbsentPathsVerified  int `json:"absent_paths_verified"`
	}
	type terminalCheckpoint struct {
		MixedCustody mixedCustodyReport `json:"mixed_custody"`
	}
	type terminalReport struct {
		Status                      string             `json:"status"`
		SelectedSkills              []string           `json:"selected_skills"`
		SelectedTargets             []string           `json:"selected_targets"`
		DetectedTargets             []string           `json:"detected_targets"`
		Confirmations               int                `json:"confirmations"`
		UnchangedBeforeConfirmation bool               `json:"unchanged_before_confirmation"`
		ProgressObserved            bool               `json:"progress_observed"`
		VerifiedResult              bool               `json:"verified_result"`
		ClosureVerified             bool               `json:"closure_verified"`
		DeclineVerified             bool               `json:"decline_verified"`
		Preconfirmation             terminalCheckpoint `json:"preconfirmation"`
		Postdecline                 terminalCheckpoint `json:"postdecline"`
	}
	var report terminalReport
	if err != nil || len(body) > 1<<20 || json.Unmarshal(body, &report) != nil || report.Status != "passed" ||
		!reflect.DeepEqual(report.SelectedSkills, []string{"docx", "frontend-design"}) ||
		!reflect.DeepEqual(report.SelectedTargets, targets) || !reflect.DeepEqual(report.DetectedTargets, []string{"claude", "codex"}) || report.Confirmations != 1 ||
		!report.UnchangedBeforeConfirmation || !report.ProgressObserved || !report.VerifiedResult || !report.ClosureVerified || report.DeclineVerified {
		t.Fatalf("terminal/native proof did not complete its keyboard/consent/closure contract: %+v; %v", report, err)
	}
	if mixed {
		custody := report.Preconfirmation.MixedCustody
		if custody.ForeignFilesVerified == 0 || custody.AbsentPathsVerified != len(mixedAbsentOpenCodePaths(f.codex.base, f.codex.otherProject)) {
			t.Fatalf("missing preconfirmation foreign/absent-client custody proof: %+v", custody)
		}
		body, err := os.ReadFile(filepath.Join(f.codex.base.Root, "native-terminal-skills-decline.json"))
		var decline terminalReport
		if err != nil || len(body) > 1<<20 || json.Unmarshal(body, &decline) != nil || decline.Status != "passed" ||
			!reflect.DeepEqual(decline.SelectedSkills, []string{"docx", "frontend-design"}) ||
			!reflect.DeepEqual(decline.SelectedTargets, targets) || !reflect.DeepEqual(decline.DetectedTargets, []string{"claude", "codex"}) ||
			decline.Confirmations != 0 || decline.ProgressObserved || decline.VerifiedResult ||
			!decline.DeclineVerified || !decline.UnchangedBeforeConfirmation || !decline.ClosureVerified ||
			decline.Preconfirmation.MixedCustody != custody || decline.Postdecline.MixedCustody != custody {
			t.Fatalf("mixed terminal/native proof did not verify a mutation-free keyboard refusal: %+v; %v", decline, err)
		}
	}
}

func newBrowserProjectFixture(t *testing.T) *browserProjectFixture {
	t.Helper()
	codex := newCodexProjectNativeFixture(t)
	base := codex.base
	nativeProvisionScanner(t, base)
	claudeBin := claudeNativeBinary(t, "AGENTPLUGINS_CLAUDE_BIN")
	if want := os.Getenv("AGENTPLUGINS_CLAUDE_SHA256"); len(want) != 64 || nativeSHA(t, claudeBin) != want {
		t.Fatal("project browser Claude executable pin mismatch")
	}
	profile := filepath.Join(base.Root, "claude-config")
	claudeBase := &claudeNativeFixture{Root: base.Root, Home: base.Home, ConfigDir: profile,
		StateHome: filepath.Join(base.Root, "installer-state"), transcriptSHA256: map[string]string{}}
	claude := &claudeProjectNativeFixture{base: claudeBase, client: claudeBin, installer: codex.installer,
		project: base.Project, otherProject: codex.otherProject, foreign: map[string]string{}}
	for _, root := range []string{profile, filepath.Join(base.Project, ".claude"), filepath.Join(codex.otherProject, ".claude")} {
		claude.keep(t, filepath.Join(root, "settings.json"), `{"enabledPlugins":{"foreign-project-fixture@skills-dir":false}}`)
		claude.keep(t, filepath.Join(root, "skills", "foreign-project-fixture", "SKILL.md"), "---\nname: foreign-project-fixture\ndescription: Inert foreign Skill\n---\nPreserve these bytes.\n")
	}
	foreign := map[string]any{"hasTrustDialogAccepted": true, "allowedTools": []any{}}
	nativeJSON(t, filepath.Join(profile, ".claude.json"), map[string]any{"projects": map[string]any{filepath.ToSlash(codex.otherProject): foreign}})
	// Use a genuinely registered foreign plugin: Claude may garbage-collect
	// orphan cache leaves independently of any installer operation.
	claudeProjectSeedForeignCache(t, claude)
	f := &browserProjectFixture{codex: codex, claude: claude, pins: nativeAnthropicPins(t), foreignTrust: foreign}
	f.env = append(base.env(filepath.Dir(codex.client)), "CLAUDE_CONFIG_DIR="+profile, "DISABLE_AUTOUPDATER=1", "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1")
	version, err := nativeCommand(t, base, codex.client, "example-codex-version", "--version")
	if err != nil || strings.TrimSpace(string(version)) != "codex-cli "+os.Getenv("AGENTPLUGINS_CODEX_VERSION") ||
		claudeVersionString(t, claudeBase, claudeBin) != os.Getenv("AGENTPLUGINS_CLAUDE_VERSION") {
		t.Fatal("project browser native version does not match the acquired official pin", err)
	}
	// Native SDK initialization can create its own profile metadata. Prime it
	// before UAP and capture the baseline once; no post-install rebaselining.
	claudeProjectInitializedSkills(t, claude, "example-before", nil, false)
	body, err := os.ReadFile(filepath.Join(profile, ".claude.json"))
	var document struct{ Projects map[string]map[string]any }
	if err != nil || json.Unmarshal(body, &document) != nil {
		t.Fatal("read initialized native profile", err)
	}
	f.foreignTrust = document.Projects[filepath.ToSlash(codex.otherProject)]
	if f.foreignTrust["hasTrustDialogAccepted"] != true {
		t.Fatal("native baseline lost unrelated project trust")
	}
	config, err := os.ReadFile(filepath.Join(base.CodexHome, "config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	nativeJSON(t, filepath.Join(base.Root, "native-project-baseline.json"), map[string]any{
		"other_project": codex.otherProject, "foreign_trust": f.foreignTrust, "codex_config": string(config)})
	// Only the selected project's enabledPlugins entries may be added by UAP;
	// requireForeign continues to check its pre-existing disabled foreign key.
	delete(claude.foreign, filepath.Join(base.Project, ".claude", "settings.json"))
	f.trust(t, false)
	return f
}

func nativeBrowserProjectIdentity(t *testing.T) any {
	t.Helper()
	identity, err := nativeSourceIdentity(os.Getenv("AGENTPLUGINS_INSTALLER_COMMIT"), os.Getenv("AGENTPLUGINS_INSTALLER_TREE"), os.Getenv("AGENTPLUGINS_INSTALLER_PATCH_SHA256"))
	if err != nil {
		t.Fatal(err)
	}
	return identity
}

func browserProjectTrees(t *testing.T, bindings map[string]browserProjectBinding) map[string]string {
	t.Helper()
	trees := map[string]string{}
	for _, item := range bindings {
		for _, path := range []string{item.binding.TargetLocator, item.payload, item.cache} {
			if path != "" {
				trees[path] = nativeTreeDigest(t, path)
			}
		}
	}
	return trees
}

func (f *browserProjectFixture) remove(t *testing.T, label string, item browserProjectBinding) {
	t.Helper()
	base := f.codex.base
	result, err := commandsRunInstaller(t, base.Root, base.Project, f.env, f.codex.installer, label,
		"remove", item.alias, "--target", item.binding.ClientID, "--scope", "project", "--project-root", base.Project)
	nativeRawUserSavedLifecycleResult(t, item.binding.ClientID, "remove", result, err)
	// These are the exact prior receipt-owned paths. Shared store packages and
	// unrelated native cache versions are intentionally outside this assertion.
	for _, path := range []string{item.binding.TargetLocator, item.payload, item.cache} {
		if path == "" {
			continue
		}
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatalf("selected owned path survived removal: %s: %v", path, err)
		}
	}
	f.trust(t, true)
}
