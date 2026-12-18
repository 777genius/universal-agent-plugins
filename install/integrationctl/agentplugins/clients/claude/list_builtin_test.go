package claude

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// Rows as printed by Claude Code 2.1.332 `plugin list --json` for bundled plugins.
func claudeBuiltinRows() []map[string]any {
	return []map[string]any{
		{"id": "cc-plugin-agents-md@builtin", "version": "unknown", "scope": "user", "enabled": true, "hasUserConfig": true},
		{"id": "cc-plugin-plugin-authoring@builtin", "version": "unknown", "scope": "user", "enabled": true},
		{"id": "cc-plugin-privacy@builtin", "version": "unknown", "scope": "user", "enabled": true},
	}
}

func TestListingSkipsBuiltinRowsWithoutInstallPath(t *testing.T) {
	active := filepath.Join(t.TempDir(), "claude-config", "skills", "demo-managed")
	localPath := filepath.Join(t.TempDir(), "cache", "x", "1.0.0")
	projectOne := filepath.Join(t.TempDir(), "projects", "one")
	projectTwo := filepath.Join(t.TempDir(), "projects", "two")
	managed := map[string]any{"id": "demo@skills-dir", "version": "1.0.0", "scope": "user", "enabled": true, "installPath": active}
	for _, test := range []struct {
		name string
		edit func([]map[string]any) []map[string]any
		want ListStatus
	}{
		{"builtin-and-managed", func(rows []map[string]any) []map[string]any { return append(rows, managed) }, StatusInstalled},
		{"managed-and-builtin", func(rows []map[string]any) []map[string]any { return append([]map[string]any{managed}, rows...) }, StatusInstalled},
		{"builtin-only", func(rows []map[string]any) []map[string]any { return rows }, StatusAbsent},
		{"duplicate-builtin", func(rows []map[string]any) []map[string]any { return append(rows, rows[0], managed) }, StatusUnknown},
		{"builtin-with-install-path", func(rows []map[string]any) []map[string]any {
			rows[0]["installPath"] = localPath
			return append(rows, managed)
		}, StatusUnknown},
		{"malformed-builtin-after-valid-copy", func(rows []map[string]any) []map[string]any {
			rows[0]["installPath"] = localPath
			return append(rows, claudeBuiltinRows()[0], managed)
		}, StatusUnknown},
		{"builtin-with-project-path", func(rows []map[string]any) []map[string]any {
			rows[0]["projectPath"] = projectOne
			return append(rows, managed)
		}, StatusUnknown},
		{"builtin-empty-path", func(rows []map[string]any) []map[string]any {
			rows[0]["installPath"] = ""
			return append(rows, managed)
		}, StatusUnknown},
		{"builtin-no-enabled", func(rows []map[string]any) []map[string]any { delete(rows[0], "enabled"); return append(rows, managed) }, StatusUnknown},
		{"builtin-no-scope", func(rows []map[string]any) []map[string]any { delete(rows[0], "scope"); return append(rows, managed) }, StatusUnknown},
		{"bare-builtin-id-with-install-path", func(rows []map[string]any) []map[string]any {
			rows[0]["id"], rows[0]["installPath"] = "@builtin", localPath
			return append(rows, managed)
		}, StatusUnknown},
		{"other-source-no-path", func(rows []map[string]any) []map[string]any { rows[0]["id"] = "x@market"; return append(rows, managed) }, StatusUnknown},
		{"local-rows-per-project", func(rows []map[string]any) []map[string]any {
			local := func(project string) map[string]any {
				return map[string]any{"id": "x@market", "scope": "local", "enabled": true, "installPath": localPath, "projectPath": project}
			}
			return append(rows, local(projectOne), local(projectTwo), managed)
		}, StatusInstalled},
		{"duplicate-local-row", func(rows []map[string]any) []map[string]any {
			local := map[string]any{"id": "x@market", "scope": "local", "enabled": true, "installPath": localPath, "projectPath": projectOne}
			return append(rows, local, local, managed)
		}, StatusUnknown},
		{"managed-no-path", func(rows []map[string]any) []map[string]any {
			return append(rows, map[string]any{"id": "demo@skills-dir", "scope": "user", "enabled": true})
		}, StatusUnknown},
	} {
		t.Run(test.name, func(t *testing.T) {
			body, err := json.Marshal(test.edit(claudeBuiltinRows()))
			if err != nil {
				t.Fatal(err)
			}
			if got := PluginStatusFromList(body, "demo", active); got != test.want {
				t.Fatalf("status=%v want=%v body=%s", got, test.want, body)
			}
		})
	}
}

func TestUnrelatedDisabledNameConflictDoesNotBlockInstallation(t *testing.T) {
	row := map[string]any{"id": "playwright-123@skills-dir", "scope": "user", "enabled": false, "installPath": "", "errors": []string{`Not loaded — the name "playwright" is already taken by an installed plugin (playwright@market), which takes precedence.`}}
	active := filepath.Join(t.TempDir(), "managed")
	for _, tc := range []struct {
		name  string
		rows  []map[string]any
		query string
		want  ListStatus
	}{
		{"unrelated", []map[string]any{row}, "supabase", StatusAbsent},
		{"same-name", []map[string]any{row}, "playwright", StatusUnknown},
		{"duplicate", []map[string]any{row, row}, "supabase", StatusUnknown},
		{"missing-evidence", []map[string]any{{"id": "playwright-123@skills-dir", "scope": "user", "enabled": false, "installPath": ""}}, "supabase", StatusUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, err := json.Marshal(tc.rows)
			if err != nil {
				t.Fatal(err)
			}
			if got := PluginStatusFromList(body, tc.query, active); got != tc.want {
				t.Fatalf("status=%v want=%v", got, tc.want)
			}
		})
	}
}

func TestProjectListingSkipsBuiltinRows(t *testing.T) {
	fixture := projectListFixture(t)
	rows := append(claudeBuiltinRows(), fixture.selected)
	body, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	if got := PluginStatusFromListForScope(body, "demo", fixture.active, domain.ScopeProject); got != StatusInstalled {
		t.Fatalf("project status=%v", got)
	}
	if got := observeClaudeProjectList(body, "demo", fixture.active, fixture.root, fixture.user); got.state != projectListEnabled {
		t.Fatalf("project observation=%+v", got)
	}
	dup, err := json.Marshal(append(rows, claudeBuiltinRows()[0]))
	if err != nil {
		t.Fatal(err)
	}
	if got := observeClaudeProjectList(dup, "demo", fixture.active, fixture.root, fixture.user); got.state != projectListUnknown {
		t.Fatalf("duplicate builtin observation=%+v", got)
	}
}

func TestListingRejectsMalformedUserProjectIdentity(t *testing.T) {
	active := filepath.Join(t.TempDir(), "config", "skills", "demo-managed")
	foreign := filepath.Join(t.TempDir(), "cache", "plugin")
	for _, tc := range []struct {
		name string
		row  map[string]any
	}{
		{"user-row-with-relative-project", map[string]any{"id": "x@market", "scope": "user", "enabled": true, "installPath": foreign, "projectPath": "relative"}},
		{"local-row-with-nonabsolute-project", map[string]any{"id": "x@market", "scope": "local", "enabled": true, "installPath": foreign, "projectPath": "relative"}},
		{"local-row-with-nonstring-project", map[string]any{"id": "x@market", "scope": "local", "enabled": true, "installPath": foreign, "projectPath": true}},
		{"unknown-scope", map[string]any{"id": "x@market", "scope": "future-scope", "enabled": true, "installPath": foreign}},
		{"builtin-row-with-project-scope", map[string]any{"id": "cc-plugin-privacy@builtin", "scope": "project", "enabled": true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := []map[string]any{tc.row, {"id": "demo@skills-dir", "scope": "user", "enabled": true, "installPath": active}}
			body, err := json.Marshal(rows)
			if err != nil {
				t.Fatal(err)
			}
			if got := PluginStatusFromList(body, "demo", active); got != StatusUnknown {
				t.Fatalf("malformed listing classified as %v: %s", got, body)
			}
		})
	}
}

func TestProjectListingAllowsUnrelatedProjectRows(t *testing.T) {
	fixture := projectListFixture(t)
	cache := filepath.Join(t.TempDir(), "cache", "comfy")
	a, b := filepath.Join(t.TempDir(), "external-A"), filepath.Join(t.TempDir(), "external-B")
	local := func(project string) map[string]any {
		return map[string]any{"id": "comfy@comfyui-mcp", "scope": "local", "enabled": true, "installPath": cache, "projectPath": project}
	}
	rows := []map[string]any{
		fixture.selected,
		local(a),
		local(b),
		{"id": "pdf-viewer@synced", "scope": "synced", "enabled": true, "installPath": filepath.Join(t.TempDir(), "synced", "pdf-viewer")},
	}
	body, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	if got := observeClaudeProjectList(body, "demo", fixture.active, fixture.root, fixture.user); got.state != projectListEnabled {
		t.Fatalf("unrelated project/plugin metadata blocked managed observation: %+v", got)
	}
	if got := PluginStatusFromListForScope(body, "demo", fixture.active, domain.ScopeProject); got != StatusInstalled {
		t.Fatalf("per-project listing classified as %v", got)
	}
	body, err = json.Marshal(append(rows, local(a)))
	if err != nil {
		t.Fatal(err)
	}
	if got := observeClaudeProjectList(body, "demo", fixture.active, fixture.root, fixture.user); got.state != projectListUnknown {
		t.Fatalf("duplicate local row classified as %+v", got)
	}
}

func TestProjectListingRejectsManagedDuplicateWithOptionalProjectPath(t *testing.T) {
	for _, tc := range []struct {
		name           string
		withoutEnabled bool
		withFirst      bool
	}{
		{"omitted-disabled-first", false, false},
		{"present-enabled-first", false, true},
		{"omitted-enabled-first", true, false},
		{"present-disabled-first", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture := projectListFixture(t)
			withoutProject := map[string]any{
				"id": "demo@skills-dir", "scope": "project",
				"enabled": tc.withoutEnabled, "installPath": fixture.active,
			}
			fixture.selected["enabled"] = !tc.withoutEnabled
			rows := []map[string]any{withoutProject, fixture.selected}
			if tc.withFirst {
				rows[0], rows[1] = rows[1], rows[0]
			}
			body, err := json.Marshal(rows)
			if err != nil {
				t.Fatal(err)
			}
			if got := PluginStatusFromListForScope(body, "demo", fixture.active, domain.ScopeProject); got != StatusUnknown {
				t.Fatalf("duplicate managed project rows classified as %v", got)
			}
		})
	}
}

func TestProjectListingKeepsUnrelatedRegistrationsProjectQualified(t *testing.T) {
	for _, scope := range []string{"local", "project"} {
		t.Run(scope, func(t *testing.T) {
			fixture := projectListFixture(t)
			cache := filepath.Join(t.TempDir(), "foreign")
			rows := make([]map[string]any, 1, 3)
			rows[0] = fixture.selected
			for range 2 {
				rows = append(rows, map[string]any{
					"id": "other@market", "scope": scope, "enabled": true,
					"installPath": cache, "projectPath": t.TempDir(),
				})
			}
			body, err := json.Marshal(rows)
			if err != nil {
				t.Fatal(err)
			}
			if got := PluginStatusFromListForScope(body, "demo", fixture.active, domain.ScopeProject); got != StatusInstalled {
				t.Fatalf("unrelated per-project registrations classified as %v", got)
			}
		})
	}
}

func TestClaude21332NativeListingWithDisabledAndEnabledManagedPlugin(t *testing.T) {
	// Regresses the complete list shape reported for agent-notify activation:
	// builtin rows without installPath, several per-project local rows, a
	// project-scoped plugin from another repository and a synced plugin.
	root := t.TempDir()
	active := filepath.Join(root, ".claude", "skills", "agent-notify")
	managed := map[string]any{
		"id": "agent-notify@skills-dir", "version": "unknown",
		"scope": "user", "enabled": false, "installPath": active,
	}
	rows := append(claudeBuiltinRows(), managed)
	cache := filepath.Join(t.TempDir(), "plugins", "comfy")
	for range 6 {
		rows = append(rows, map[string]any{
			"id": "comfy@comfyui-mcp", "scope": "local", "enabled": true,
			"installPath": cache, "projectPath": filepath.Join(t.TempDir(), "project"),
		})
	}
	rows = append(rows, map[string]any{
		"id": "jdtls-lsp@claude-plugins-official", "scope": "project", "enabled": true,
		"installPath": filepath.Join(t.TempDir(), "jdtls"),
		"projectPath": filepath.Join(t.TempDir(), "unrelated-repo"),
	})
	rows = append(rows, map[string]any{
		"id": "pdf-viewer@synced", "scope": "synced", "enabled": true,
		"installPath": filepath.Join(t.TempDir(), "synced", "pdf-viewer"),
	})
	for _, tc := range []struct {
		enabled bool
		want    ListStatus
	}{
		{false, StatusAbsent},
		{true, StatusInstalled},
	} {
		managed["enabled"] = tc.enabled
		body, err := json.Marshal(rows)
		if err != nil {
			t.Fatal(err)
		}
		if got := PluginStatusFromList(body, "agent-notify", active); got != tc.want {
			t.Fatalf("managed enabled=%v: status=%v want=%v", tc.enabled, got, tc.want)
		}
	}
}

func TestProjectMetadataMustBeCanonicalOnEverySupportedScope(t *testing.T) {
	fixture := projectListFixture(t)
	for _, scope := range []string{"user", "managed", "synced"} {
		t.Run(scope, func(t *testing.T) {
			row := map[string]any{
				"id": "x@market", "scope": scope, "enabled": true,
				"installPath": filepath.Join(t.TempDir(), "plugin"),
				"projectPath": "relative",
			}
			rows := append(claudeBuiltinRows(), fixture.selected, row)
			body, err := json.Marshal(rows)
			if err != nil {
				t.Fatal(err)
			}
			if got := observeClaudeProjectList(body, "demo", fixture.active, fixture.root, fixture.user); got.state != projectListUnknown {
				t.Fatalf("relative project metadata became %+v", got)
			}
			body, err = json.Marshal([]map[string]any{row, {
				"id": "demo@skills-dir", "scope": "user", "enabled": true,
				"installPath": fixture.active,
			}})
			if err != nil {
				t.Fatal(err)
			}
			if got := PluginStatusFromList(body, "demo", fixture.active); got != StatusUnknown {
				t.Fatalf("relative project metadata classified as %v", got)
			}
		})
	}
	for _, field := range []string{"installPath", "projectPath"} {
		t.Run("malformed-builtin-"+field, func(t *testing.T) {
			row := map[string]any{
				"id": "cc-plugin-privacy@builtin", "scope": "user", "enabled": true,
			}
			if field == "installPath" {
				row[field] = filepath.Join(t.TempDir(), "builtin")
			} else {
				row[field] = fixture.root
			}
			body, err := json.Marshal(append(claudeBuiltinRows(), fixture.selected, row))
			if err != nil {
				t.Fatal(err)
			}
			if got := observeClaudeProjectList(body, "demo", fixture.active, fixture.root, fixture.user); got.state != projectListUnknown {
				t.Fatalf("malformed builtin row became %+v", got)
			}
		})
	}
}

func TestUserScopedRowsMayCarryCanonicalProjectPath(t *testing.T) {
	active := filepath.Join(t.TempDir(), "config", "skills", "demo-managed")
	foreign := filepath.Join(t.TempDir(), "cache", "x", "1.0.0")
	projectOne := filepath.Join(t.TempDir(), "projects", "one")
	projectTwo := filepath.Join(t.TempDir(), "projects", "two")
	other := map[string]any{
		"id": "x@market", "scope": "user", "enabled": true,
		"installPath": foreign, "projectPath": projectOne,
	}
	managed := func(project any) map[string]any {
		row := map[string]any{
			"id": "demo@skills-dir", "scope": "user", "enabled": true,
			"installPath": active,
		}
		if project != nil {
			row["projectPath"] = project
		}
		return row
	}
	body, err := json.Marshal([]map[string]any{other, managed(nil)})
	if err != nil {
		t.Fatal(err)
	}
	if got := PluginStatusFromList(body, "demo", active); got != StatusInstalled {
		t.Fatalf("valid user-scope project metadata made list unknown: %v, %s", got, body)
	}

	// A projectPath must not turn two reports of the same managed user
	// installation into two distinct install identities.
	body, err = json.Marshal([]map[string]any{managed(projectOne), managed(projectTwo)})
	if err != nil {
		t.Fatal(err)
	}
	if got := PluginStatusFromList(body, "demo", active); got != StatusUnknown {
		t.Fatalf("duplicate managed user rows with differing projectPath were accepted: %v", got)
	}

	// Unrelated global rows must also remain unique; metadata from separate
	// projects cannot turn duplicate user-scope identities into two installs.
	first, second := map[string]any{
		"id": "other@market", "scope": "user", "enabled": true,
		"installPath": foreign, "projectPath": projectOne,
	}, map[string]any{
		"id": "other@market", "scope": "user", "enabled": false,
		"installPath": foreign, "projectPath": projectTwo,
	}
	body, err = json.Marshal([]map[string]any{first, second, managed(nil)})
	if err != nil {
		t.Fatal(err)
	}
	if got := PluginStatusFromList(body, "demo", active); got != StatusUnknown {
		t.Fatalf("duplicate unrelated user rows with differing projectPath were accepted: %v", got)
	}
}
