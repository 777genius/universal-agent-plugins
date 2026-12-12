package pluginkitairepo_test

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

const allLiveCrossPlatform = `["gemini","copilot","cline","qoder","kimi"]`

var sharedLiveAuditInputs = []string{
	"scripts/claude_cache_retirement_audit.py",
	"scripts/codex_runtime_audit.py", "scripts/test_codex_runtime_audit.py",
	"scripts/published_codex_baseline.py", "scripts/test_published_codex_baseline.py",
	"scripts/codex_plugin_retention_audit.py", "scripts/test_codex_plugin_retention_audit.py",
	"scripts/opencode_bootstrap_audit.py", "scripts/test_opencode_bootstrap_audit.py",
}

func TestCIEfficiency_CrossPlatformCriticalInputsTriggerWorkflow(t *testing.T) {
	settings := triggerSettings(t, RepoRoot(t), "live-install-audit.yml", "pull_request")
	paths, ok := settings["paths"].([]any)
	if !ok {
		t.Fatal("live audit must retain its current input scope")
	}
	for _, path := range []string{
		"scripts/kimi_windows_cache_evidence.py", "scripts/test_kimi_windows_cache_evidence.py",
		"scripts/run-native-client-matrix.py", "scripts/gemini_windows_custody.py",
		"scripts/test_gemini_windows_runtime_audit.py", "scripts/windows_owned_job.py",
		"scripts/cline_certificate_audit.py", "scripts/grok_project_skill_audit.py",
		"scripts/claude_cache_retirement_audit.py",
		"scripts/qoder_skill_diagnostic.py", ".github/workflows/pr-changes.yml",
	} {
		if !slices.Contains(paths, any(path)) {
			t.Fatalf("%s cannot reach the selector through the workflow trigger", path)
		}
	}
}

func TestCIEfficiency_SharedLiveInputsReachBothWorkflows(t *testing.T) {
	for _, name := range []string{"live-install-audit.yml", "live-install-remaining-clients.yml"} {
		settings := triggerSettings(t, RepoRoot(t), name, "pull_request")
		paths, ok := settings["paths"].([]any)
		if !ok {
			t.Fatalf("%s must retain its input scope", name)
		}
		for _, path := range sharedLiveAuditInputs {
			if !slices.Contains(paths, any(path)) {
				t.Errorf("%s cannot reach its shared consumers in %s", path, name)
			}
		}
	}
}

func TestCIEfficiency_SharedLiveDependenciesKeepEveryConsumer(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the classifier runs on Linux")
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash unavailable")
	}
	script, fakeBin := classifierScript(t), fakeGitHubCLI(t)
	cases := []classifierCase{
		{name: "shared custody and narrow Kimi", files: []string{
			"scripts/claude_cache_retirement_audit.py", "scripts/kimi_windows_cache_evidence.py"}},
		{name: "rename out of shared custody", changed: "1",
			rawRecords: `{"filename":"docs/retired-custody.py","previous_filename":"scripts/claude_cache_retirement_audit.py"}`},
	}
	for _, path := range sharedLiveAuditInputs {
		cases = append(cases, classifierCase{name: path, files: []string{path}})
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := runClassifier(t, bash, script, fakeBin, tc)
			for key, want := range map[string]string{
				"remaining_clients":           `["cursor","kiro","windsurf","grok","chatgpt"]`,
				"live_clients":                `["codex","claude","opencode","gemini","copilot","cline","kimi","qoder","pi"]`,
				"live_cross_platform_clients": allLiveCrossPlatform,
			} {
				if got[key] != want {
					t.Fatalf("shared custody %s = %q, want %q", key, got[key], want)
				}
			}
		})
	}
}

func TestCIEfficiency_CrossPlatformSelection(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the classifier runs on Linux")
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash unavailable")
	}
	cases := []struct {
		name, selected string
		files          []string
	}{
		{"Kimi Windows cache", `["kimi"]`, []string{"scripts/kimi_windows_cache_evidence.py"}},
		{"Kimi cache test", `["kimi"]`, []string{"scripts/test_kimi_windows_cache_evidence.py"}},
		{"Kimi Windows binary provenance", `["kimi"]`, []string{"scripts/run-native-client-matrix.py"}},
		{"Kimi repeat log", `["kimi"]`, []string{"scripts/test_kimi_repeat_log_audit.py"}},
		{"Gemini Windows custody", `["gemini"]`, []string{"scripts/gemini_windows_custody.py"}},
		{"Gemini runtime", `["gemini"]`, []string{"scripts/gemini_runtime_audit.py"}},
		{"Cline certificates", `["cline"]`, []string{"scripts/cline_certificate_audit.py"}},
		{"Copilot binding", `["copilot"]`, []string{"scripts/grok_project_skill_audit.py"}},
		{"Qoder diagnostic", `["qoder"]`, []string{"scripts/qoder_skill_diagnostic.py"}},
		{"Pi Qoder shared helper", `["qoder"]`, []string{"scripts/pi_qoder_installation_audit.py"}},
		{"Windsurf Qoder shared helper", `["qoder"]`, []string{"scripts/windsurf_global_skill_audit.py"}},
		{"two clients", `["gemini","kimi"]`, []string{"scripts/test_kimi_windows_cache_evidence.py", "scripts/gemini_runtime_audit.py"}},
		{"rename out of helper", `["kimi"]`, []string{"docs/retired-cache.txt", "scripts/kimi_windows_cache_evidence.py"}},
		{"rename into shared source", allLiveCrossPlatform, []string{"scripts/kimi_windows_cache_evidence.py", "scripts/new-shared-custody.py"}},
		{"shared native environment", allLiveCrossPlatform, []string{"scripts/native_client_research.py"}},
		{"shared Windows owner", allLiveCrossPlatform, []string{"scripts/windows_owned_job.py"}},
		{"shared fixture", allLiveCrossPlatform, []string{"tests/live-install/fixtures.json"}},
		{"workflow policy", allLiveCrossPlatform, []string{".github/workflows/pr-changes.yml"}},
		{"workflow lifecycle", allLiveCrossPlatform, []string{".github/workflows/live-install-audit.yml"}},
		{"unknown script", allLiveCrossPlatform, []string{"scripts/new-native-input.py"}},
		{"shared CLI combined with narrow audit", allLiveCrossPlatform, []string{"cli/internal/agentpluginscli/app.go", "scripts/cline_certificate_audit.py"}},
		{"shared installer", allLiveCrossPlatform, []string{"install/integrationctl/agentplugins/installer/apply.go"}},
		{"module inputs", allLiveCrossPlatform, []string{"go.mod"}},
		{"embedded Markdown", allLiveCrossPlatform, []string{"cli/README.md"}},
		{"shared Codex loader", allLiveCrossPlatform, []string{"scripts/codex_runtime_audit.py"}},
		{"shared OpenCode loader", allLiveCrossPlatform, []string{"scripts/opencode_bootstrap_audit.py"}},
		{"Pi-only audit", `[]`, []string{"scripts/pi_project_skill_audit.py"}},
		{"Pi-only catalog", `[]`, []string{"scripts/pi_plugin_catalog_audit.py"}},
		{"OpenCode partial-negative contract", `[]`, []string{"scripts/test_live_install_audit_opencode_negative.py"}},
		{"Linux-only Codex sandbox", `[]`, []string{"scripts/prepare-codex-linux-sandbox.sh"}},
		{"documentation", `[]`, []string{"README.md", "docs/CI_RUNNERS.md"}},
	}
	script, fakeBin := classifierScript(t), fakeGitHubCLI(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := runClassifier(t, bash, script, fakeBin, classifierCase{files: tc.files})
			if got["live_cross_platform_clients"] != tc.selected {
				t.Fatalf("selected %q; want %q", got["live_cross_platform_clients"], tc.selected)
			}
			if tc.name == "Kimi Windows cache" && got["live_clients"] != `["kimi"]` {
				t.Fatalf("Kimi helper must also retain its Linux audit: %v", got)
			}
		})
	}
}

func TestCIEfficiency_ClassifierRevisionRaceRunsAll(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the classifier runs on Linux")
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash unavailable")
	}
	head, base, other := strings.Repeat("a", 40), strings.Repeat("b", 40), strings.Repeat("c", 40)
	cases := []classifierCase{
		{name: "head changed before pages", before: other + "\t" + base + "\t1"},
		{name: "head changed during pages", after: other + "\t" + base + "\t1"},
		{name: "base changed during pages", after: head + "\t" + other + "\t1"},
		{name: "file count changed during pages", after: head + "\t" + base + "\t2"},
		{name: "first metadata unavailable", metadataFail: "before"},
		{name: "last metadata unavailable", metadataFail: "after"},
		{name: "missing head identity", head: "invalid"},
		{name: "missing base identity", base: "invalid"},
		{name: "invalid file count", changed: "unknown"},
		{name: "truncated files API", changed: "3000"},
		{name: "files API unavailable", fail: "1"},
		{name: "manual audit", event: "workflow_dispatch"},
	}
	script, fakeBin := classifierScript(t), fakeGitHubCLI(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.files = []string{"scripts/cline_certificate_audit.py"}
			got := runClassifier(t, bash, script, fakeBin, tc)
			for key, expected := range map[string]string{
				"lint": "true", "management_sdk": "true", "authoring": "true",
				"native_clients":              `["codex","claude","opencode"]`,
				"remaining_clients":           `["cursor","kiro","windsurf","grok","chatgpt"]`,
				"live_clients":                `["codex","claude","opencode","gemini","copilot","cline","kimi","qoder","pi"]`,
				"live_cross_platform_clients": allLiveCrossPlatform,
			} {
				if got[key] != expected {
					t.Fatalf("%s = %q; want %q", key, got[key], expected)
				}
			}
		})
	}
}

func TestCIEfficiency_ClassifierFileRecords(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the classifier runs on Linux")
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash unavailable")
	}
	cline := `{"filename":"scripts/cline_certificate_audit.py","previous_filename":null}`
	rename := `{"filename":"docs/retired.txt","previous_filename":"scripts/kimi_windows_cache_evidence.py"}`
	var pages strings.Builder
	for index := range 101 {
		fmt.Fprintf(&pages, "{\"filename\":\"docs/page-%d.md\",\"previous_filename\":null}\n", index)
	}
	pages.WriteString(rename)
	cases := []struct {
		name, changed, records, selected string
		full                             bool
	}{
		{"complete renamed file", "1", rename, `["kimi"]`, false},
		{"complete records across pages", "102", pages.String(), `["kimi"]`, false},
		{"partial nonempty page", "2", cline, allLiveCrossPlatform, true},
		{"rename paths cannot mask missing record", "2", rename, allLiveCrossPlatform, true},
		{"duplicate records", "2", cline + "\n" + cline, allLiveCrossPlatform, true},
		{"too many records", "1", cline + "\n" + rename, allLiveCrossPlatform, true},
		{"empty partial response", "1", "", allLiveCrossPlatform, true},
		{"legitimate empty diff", "0", "", `[]`, false},
		{"malformed JSON", "1", `{`, allLiveCrossPlatform, true},
		{"wrong record type", "1", `[]`, allLiveCrossPlatform, true},
		{"missing filename", "1", `{"previous_filename":null}`, allLiveCrossPlatform, true},
		{"non-string filename", "1", `{"filename":23}`, allLiveCrossPlatform, true},
		{"empty filename", "1", `{"filename":""}`, allLiveCrossPlatform, true},
		{"non-string previous filename", "1", `{"filename":"docs/current.md","previous_filename":23}`, allLiveCrossPlatform, true},
		{"empty previous filename", "1", `{"filename":"docs/current.md","previous_filename":""}`, allLiveCrossPlatform, true},
		{"newline filename", "1", `{"filename":"docs/a\nb.md"}`, allLiveCrossPlatform, true},
		{"NUL filename", "1", `{"filename":"docs/a\u0000b.md"}`, allLiveCrossPlatform, true},
	}
	script, fakeBin := classifierScript(t), fakeGitHubCLI(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := runClassifier(t, bash, script, fakeBin, classifierCase{changed: tc.changed, rawRecords: tc.records})
			if got["live_cross_platform_clients"] != tc.selected {
				t.Fatalf("selected %q, want %q", got["live_cross_platform_clients"], tc.selected)
			}
			if tc.full && (got["lint"] != "true" || got["management_sdk"] != "true" || got["authoring"] != "true" ||
				got["native_clients"] != `["codex","claude","opencode"]` ||
				got["remaining_clients"] != `["cursor","kiro","windsurf","grok","chatgpt"]` ||
				got["live_clients"] != `["codex","claude","opencode","gemini","copilot","cline","kimi","qoder","pi"]`) {
				t.Fatalf("incomplete or malformed records must run every gated job: %v", got)
			}
		})
	}
}

// The fake gh fixture above models API output. Execute the workflow's real jq
// expressions too, so renamed files and snapshot identity cannot disappear
// from the data that the shell classifier actually receives.
func TestCIEfficiency_ClassifierAPIQueries(t *testing.T) {
	jq, err := exec.LookPath("jq")
	if err != nil {
		t.Skip("jq unavailable")
	}
	queries := regexp.MustCompile(`--jq '([^']+)'`).FindAllStringSubmatch(classifierScript(t), -1)
	if len(queries) != 2 {
		t.Fatalf("expected revision and whole-diff queries, got %d", len(queries))
	}
	cases := []struct{ query, input, want string }{
		{queries[0][1], `{"head":{"sha":"head"},"base":{"sha":"base"},"changed_files":2}`, "head\tbase\t2\n"},
		{queries[1][1], `[{"filename":"docs/retired.txt","previous_filename":"scripts/kimi_windows_cache_evidence.py"}]` + "\n" + `[{"filename":"docs/bad\nname"}]`,
			`{"filename":"docs/retired.txt","previous_filename":"scripts/kimi_windows_cache_evidence.py"}` + "\n" + `{"filename":"docs/bad\nname","previous_filename":null}` + "\n"},
	}
	for _, tc := range cases {
		cmd := exec.CommandContext(t.Context(), jq, "-r", tc.query)
		cmd.Stdin = strings.NewReader(tc.input)
		out, err := cmd.CombinedOutput()
		if err != nil || string(out) != tc.want {
			t.Fatalf("API query %q: got %q, want %q, error %v", tc.query, out, tc.want, err)
		}
	}
}

func TestCIEfficiency_CrossPlatformMatrixBehavior(t *testing.T) {
	var workflow struct {
		Jobs map[string]struct {
			If       string `yaml:"if"`
			Strategy struct {
				Matrix yaml.Node `yaml:"matrix"`
			} `yaml:"strategy"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(readRepoFile(t, RepoRoot(t), ".github", "workflows", "live-install-audit.yml")), &workflow); err != nil {
		t.Fatal(err)
	}
	job := workflow.Jobs["cross-platform-native"]
	matrix := map[string]string{}
	if err := job.Strategy.Matrix.Decode(&matrix); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, event, lane, result, selected string
		run, canceled, draft                bool
		targets, platforms                  []string
	}{
		{"selected Kimi", "pull_request", "", "success", `["kimi"]`, true, false, false, []string{"kimi"}, []string{"macos-15", "windows-2025"}},
		{"shared inputs", "pull_request", "", "success", allLiveCrossPlatform, true, false, false, []string{"gemini", "copilot", "cline", "qoder", "kimi"}, []string{"macos-15", "windows-2025"}},
		{"failed classifier", "pull_request", "", "failure", "", true, false, false, []string{"gemini", "copilot", "cline", "qoder", "kimi"}, []string{"macos-15", "windows-2025"}},
		{"missing output", "pull_request", "", "success", "", true, false, false, []string{"gemini", "copilot", "cline", "qoder", "kimi"}, []string{"macos-15", "windows-2025"}},
		{"not affected", "pull_request", "", "success", `[]`, false, false, false, nil, nil},
		{"canceled", "pull_request", "", "failure", "", false, true, false, nil, nil},
		{"draft", "pull_request", "", "success", allLiveCrossPlatform, false, false, true, nil, nil},
		{"manual Cline Windows", "workflow_dispatch", "cline-windows", "skipped", "", true, false, false, []string{"cline"}, []string{"windows-2025"}},
		{"manual all", "workflow_dispatch", "all", "success", allLiveCrossPlatform, true, false, false, []string{"gemini", "copilot", "cline", "qoder", "kimi"}, []string{"macos-15", "windows-2025"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := map[string]any{
				"github.event_name": tc.event, "github.event.action": "synchronize",
				"github.event.label.name": "", "github.event.pull_request.draft": tc.draft,
				"github.event.pull_request.labels.*.name": []string{}, "inputs.current_source_lane": tc.lane,
				"needs.changes.result": tc.result, "needs.changes.outputs.live_cross_platform_clients": tc.selected,
				tierCanceledContext: tc.canceled,
			}
			if got := truthy(evalTemplate(t, job.If, ctx)); got != tc.run {
				t.Fatalf("matrix run = %v, want %v", got, tc.run)
			}
			if !tc.run {
				return
			}
			for key, want := range map[string][]string{"target": tc.targets, "os": tc.platforms} {
				expression := matrix[key]
				if !strings.HasPrefix(expression, "${{ fromJSON(") || !strings.HasSuffix(expression, ") }}") {
					t.Fatalf("unsupported matrix expression %q", expression)
				}
				inner := strings.TrimSuffix(strings.TrimPrefix(expression, "${{ fromJSON("), ") }}")
				encoded, ok := evalExpression(t, inner, ctx).(string)
				var got []string
				if !ok || json.Unmarshal([]byte(encoded), &got) != nil || !reflect.DeepEqual(got, want) {
					t.Fatalf("%s = %q, want %v", key, encoded, want)
				}
			}
		})
	}
}
