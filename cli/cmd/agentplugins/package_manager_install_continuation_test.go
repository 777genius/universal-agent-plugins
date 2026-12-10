//go:build uappm_e2e

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/dependencymanifest"
)

// Exercise the real public no-save seed and the ordinary saved add through the
// existing production-composed archive harness. These are native-file and
// transaction assertions, not live vendor process or scanner qualification.
func pmInstallExistingSourceContinuation(t *testing.T) {
	for _, scope := range []string{"user", "project"} {
		t.Run(scope, func(t *testing.T) {
			o := newPMInstallOrigin(t)
			f := newPMInstallJourney(t, o)
			project := ""
			if scope == "project" {
				project = f.a
			}
			f.run(t, project, "add", o.url(), "--no-save", "--target", "gemini")
			old, binding := f.assertInstalled(t, project, "gemini", "v1", false)
			manifestRoot := project
			if manifestRoot == "" {
				manifestRoot = f.cache
			}
			projectJourneyAbsent(t, filepath.Join(manifestRoot, "uap.toml"), filepath.Join(manifestRoot, "uap.lock"))
			if len(f.state(t, project).EnvironmentReceipts) != 0 {
				t.Fatal("fixture is not an imperative installation")
			}
			for _, receipt := range old.DataReceipts {
				projectJourneyWrite(t, filepath.Join(receipt.Locator, "keep.txt"), "existing installation user data\n")
			}
			native := pmInstallStableTree(t, f.native(project, "gemini"))
			managed := pmInstallStableTree(t, binding.TargetLocator)
			cursorForeign := pmInstallStableTree(t, f.native(project, "cursor"))
			f.run(t, project, "add", o.url(), "--alias", "rich", "--target", "cursor")
			pin := f.assertPin(t, project, "cursor", "gemini")
			if project == "" {
				pmAssertContinuedUserCursor(t, f, cursorForeign)
			} else {
				f.assertInstalled(t, project, "cursor", "v1", false)
			}
			pmAssertContinuedArchive(t, f, project, old, binding, native, managed)
			pmAssertContinuedTargets(t, f, project)

			f.run(t, project, "deps", "sync", "--locked", "--yes")
			pmAssertContinuedArchive(t, f, project, old, binding, native, managed)
			f.assertPin(t, project, "cursor", "gemini")
			before := f.activeSnapshot(t, project)
			f.run(t, project, "add", o.url(), "--alias", "rich", "--target", "cursor")
			pmInstallEqual(t, "repeat after continuation", before, f.activeSnapshot(t, project))

			if scope == "project" {
				pmAssertContinuedColdRestore(t, f, project, pin.TreeDigest)
			}
			_, cursor := f.binding(t, project, "cursor")
			f.run(t, project, "remove", "rich", "--target", "cursor")
			projectJourneyAbsent(t, cursor.TargetLocator)
			if project == "" {
				pmAssertUserCursorForeignFiles(t, f, cursorForeign)
			}
			f.assertPin(t, project, "gemini")
			pmAssertContinuedArchive(t, f, project, old, binding, native, managed)
		})
	}
}

// User Cursor is a prepared plugins/local package, not a Project component
// installation. Assert its exact native package layout and keep unrelated
// global configuration untouched; never claim the editor discovered it.
func pmAssertContinuedUserCursor(t *testing.T, f pmInstallJourney, foreign map[string]string) {
	t.Helper()
	_, binding := f.binding(t, "", "cursor")
	root := f.native("", "cursor")
	if binding.Scope != string(domain.ScopeUser) || (binding.NativeProfileRoot != "" && binding.NativeProfileRoot != root) ||
		binding.TargetLocator != filepath.Join(root, "plugins", "local", binding.PhysicalArtifact) ||
		binding.Activation != domain.ActivationManual || binding.Verification != domain.VerificationPackageValid {
		t.Fatalf("Cursor User preparation did not preserve its native contract: %+v", binding)
	}
	var manifest struct {
		Name       string `json:"name"`
		Skills     string `json:"skills"`
		MCPServers string `json:"mcpServers"`
	}
	if err := json.Unmarshal([]byte(projectJourneyRead(t, filepath.Join(binding.TargetLocator, ".cursor-plugin", "plugin.json"))), &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.Name != "install-rich" || manifest.Skills != "./skills/" || manifest.MCPServers != "./mcp.json" {
		t.Fatalf("Cursor prepared manifest=%+v", manifest)
	}
	for _, name := range []string{"docs", "audit"} {
		if got := projectJourneyRead(t, filepath.Join(binding.TargetLocator, "skills", name, "SKILL.md")); got != pmInstallSkill(name, "v1") {
			t.Fatalf("Cursor prepared skill %s changed: %q", name, got)
		}
	}
	var config struct {
		Servers map[string]map[string]any `json:"mcpServers"`
	}
	if err := json.Unmarshal([]byte(projectJourneyRead(t, filepath.Join(binding.TargetLocator, "mcp.json"))), &config); err != nil {
		t.Fatal(err)
	}
	if config.Servers["docs"]["url"] != "https://managed.test/v1" || config.Servers["worker"] == nil {
		t.Fatalf("Cursor prepared MCP selection=%+v", config.Servers)
	}
	pmAssertUserCursorForeignFiles(t, f, foreign)
}

func pmAssertUserCursorForeignFiles(t *testing.T, f pmInstallJourney, foreign map[string]string) {
	t.Helper()
	current := pmInstallStableTree(t, f.native("", "cursor"))
	for path, before := range foreign {
		if current[path] != before {
			t.Fatalf("Cursor foreign file changed: %s", path)
		}
	}
}

func pmAssertContinuedArchive(t *testing.T, f pmInstallJourney, project string, old domain.Installation, binding domain.ClientBinding, native, managed map[string]string) {
	t.Helper()
	got, current := f.assertInstalled(t, project, "gemini", "v1", false)
	if got.InstallationID != old.InstallationID || got.Source.SourceBindingID != old.Source.SourceBindingID || got.Source.ResolvedRevision != old.Source.ResolvedRevision || got.Source.TreeDigest != old.Source.TreeDigest {
		t.Fatal("continuation changed existing installation identity or pin")
	}
	pmInstallEqual(t, "unselected Gemini binding", binding, current)
	pmInstallEqual(t, "unselected native files", native, pmInstallStableTree(t, f.native(project, "gemini")))
	pmInstallEqual(t, "unselected managed files", managed, pmInstallStableTree(t, binding.TargetLocator))
	for key, receipt := range old.DataReceipts {
		pmInstallEqual(t, "existing data receipt", receipt, got.DataReceipts[key])
		if projectJourneyRead(t, filepath.Join(receipt.Locator, "keep.txt")) != "existing installation user data\n" {
			t.Fatal("continuation lost user data")
		}
	}
}

func pmAssertContinuedTargets(t *testing.T, f pmInstallJourney, project string) {
	t.Helper()
	pair := f.pair(t, project)
	document, err := dependencymanifest.Decode([]byte(pair[0]), "uap.toml")
	if err != nil {
		t.Fatal(err)
	}
	requirements, err := document.Root()
	if err != nil {
		t.Fatal(err)
	}
	pmInstallEqual(t, "portable target union", map[string][]string{"cursor": {"rich"}, "gemini": {"rich"}}, requirements.Targets)
}

func pmAssertContinuedColdRestore(t *testing.T, f pmInstallJourney, project, digest string) {
	t.Helper()
	pair := f.pair(t, project)
	cold := newPMInstallJourney(t, f.origin)
	projectJourneyAbsent(t, cold.cache, filepath.Join(cold.a, ".uap"))
	projectJourneyWrite(t, filepath.Join(cold.a, "uap.toml"), pair[0])
	projectJourneyWrite(t, filepath.Join(cold.a, "uap.lock"), pair[1])
	cold.run(t, cold.a, "deps", "sync", "--locked", "--yes")
	pin := cold.assertPin(t, cold.a, "cursor", "gemini")
	if pin.TreeDigest != digest {
		t.Fatal("cold restore selected a different package")
	}
	cold.assertInstalled(t, cold.a, "cursor", "v1", false)
	cold.assertInstalled(t, cold.a, "gemini", "v1", false)
	pmAssertContinuedTargets(t, cold, cold.a)
	pmInstallEqual(t, "cold portable agreement", pair, cold.pair(t, cold.a))
}

func pmInstallExistingSourceMetadataOnly(t *testing.T) {
	o := newPMInstallOrigin(t)
	f := newPMInstallJourney(t, o)
	f.run(t, "", "add", o.url(), "--no-save", "--target", "gemini")
	old, binding := f.assertInstalled(t, "", "gemini", "v1", false)
	for _, receipt := range old.DataReceipts {
		projectJourneyWrite(t, filepath.Join(receipt.Locator, "keep.txt"), "existing installation user data\n")
	}
	native := pmInstallStableTree(t, f.native("", "gemini"))
	managed := pmInstallStableTree(t, binding.TargetLocator)
	before := pmExistingSnapshot(t, f, "")
	f.run(t, "", "add", o.url(), "--alias", "rich", "--target", "gemini", "--dry-run")
	pmInstallEqual(t, "metadata-only dry run", before, pmExistingSnapshot(t, f, ""))
	f.run(t, "", "add", o.url(), "--alias", "rich", "--target", "gemini")
	f.assertPin(t, "", "gemini")
	pmAssertContinuedArchive(t, f, "", old, binding, native, managed)
	after := f.activeSnapshot(t, "")
	f.run(t, "", "add", o.url(), "--alias", "rich", "--target", "gemini")
	pmInstallEqual(t, "metadata-only repeat", after, f.activeSnapshot(t, ""))
}

func TestPackageManagerInstallContinuationRejectsMissingCodexProjectSkill(t *testing.T) {
	origin := newPMInstallOrigin(t)
	f := newPMInstallJourney(t, origin)
	f.enableCodexProjectContinuation(t)
	project := f.a
	foreignSkill := filepath.Join(project, ".agents", "skills", "foreign", "SKILL.md")
	projectJourneyWrite(t, foreignSkill, "foreign Codex project Skill must survive\n")

	f.run(t, project, "add", origin.url(), "--no-save", "--target", "codex")
	before, binding := f.binding(t, project, "codex")
	if len(before.Clients) != 1 || binding.Scope != string(domain.ScopeProject) ||
		binding.NativeProfileRoot != project || binding.TargetLocator == "" {
		t.Fatalf("fixture did not create one recorded Codex project binding: %+v %+v", before, binding)
	}
	if len(f.state(t, project).EnvironmentReceipts) != 0 {
		t.Fatal("imperative Codex seed unexpectedly has environment ownership")
	}
	skillPath := filepath.Join(project, ".agents", "skills", "docs")
	if _, err := os.Stat(skillPath); err != nil {
		t.Fatalf("recorded Codex project Skill was not installed: %v", err)
	}
	auditSkill := filepath.Join(project, ".agents", "skills", "audit")
	if _, err := os.Stat(auditSkill); err != nil {
		t.Fatalf("second recorded Codex project Skill was not installed: %v", err)
	}
	nativeConfigPath := filepath.Join(project, ".codex", "config.toml")
	nativeConfigBefore, err := os.ReadFile(nativeConfigPath)
	if err != nil || len(nativeConfigBefore) == 0 {
		t.Fatalf("Codex project MCP registration was not installed: %v", err)
	}
	managed := pmInstallStableTree(t, binding.TargetLocator)
	if err := os.RemoveAll(skillPath); err != nil {
		t.Fatal(err)
	}

	_, err := f.execute(t, project, "", false, "add", origin.url(), "--alias", "rich", "--target", "codex")
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "cannot prove existing codex projection") {
		t.Fatalf("saved add accepted a Codex project binding with a deleted Skill: %v", err)
	}
	after, afterBinding := f.binding(t, project, "codex")
	pmInstallEqual(t, "installation after missing-Skill refusal", before, after)
	pmInstallEqual(t, "binding after missing-Skill refusal", binding, afterBinding)
	if _, err := os.Stat(auditSkill); err != nil {
		t.Fatalf("saved add changed the remaining owned Codex project Skill: %v", err)
	}
	nativeConfigAfter, err := os.ReadFile(nativeConfigPath)
	if err != nil || string(nativeConfigAfter) != string(nativeConfigBefore) {
		t.Fatalf("saved add changed the existing Codex project MCP registration: %v", err)
	}
	if len(f.state(t, project).EnvironmentReceipts) != 0 {
		t.Fatal("missing-Skill refusal recorded environment ownership")
	}
	projectJourneyAbsent(t, filepath.Join(project, "uap.toml"), filepath.Join(project, "uap.lock"))
	pmInstallEqual(t, "managed package after missing-Skill refusal", managed, pmInstallStableTree(t, binding.TargetLocator))
	if _, err := os.Lstat(skillPath); !os.IsNotExist(err) {
		t.Fatalf("saved add recreated the deleted native Skill: %v", err)
	}
	if got := projectJourneyRead(t, foreignSkill); got != "foreign Codex project Skill must survive\n" {
		t.Fatalf("saved add changed a foreign project Skill: %q", got)
	}
}
