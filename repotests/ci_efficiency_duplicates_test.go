package pluginkitairepo_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

type efficiencyStep struct {
	Name             string            `yaml:"name"`
	If               string            `yaml:"if"`
	Run              string            `yaml:"run"`
	WorkingDirectory string            `yaml:"working-directory"`
	Env              map[string]string `yaml:"env"`
	ContinueOnError  any               `yaml:"continue-on-error"`
}

type efficiencyWorkflow struct {
	Jobs map[string]struct {
		If              string            `yaml:"if"`
		Uses            string            `yaml:"uses"`
		With            map[string]string `yaml:"with"`
		ContinueOnError any               `yaml:"continue-on-error"`
		Strategy        struct {
			Matrix struct {
				Goos []string `yaml:"goos"`
			} `yaml:"matrix"`
		} `yaml:"strategy"`
		Steps []efficiencyStep `yaml:"steps"`
	} `yaml:"jobs"`
}

func readEfficiencyWorkflow(t *testing.T, name string) efficiencyWorkflow {
	t.Helper()
	var workflow efficiencyWorkflow
	if err := yaml.Unmarshal([]byte(readRepoFile(t, RepoRoot(t), ".github", "workflows", name)), &workflow); err != nil {
		t.Fatal(err)
	}
	return workflow
}

// Evaluate the actual job expressions: main keeps one lint and vet owner,
// while Draft and stacked PRs keep the checks Required/test does not run.
func TestCIEfficiency_LintAndVetHaveOneOwner(t *testing.T) {
	core := readTierWorkflow(t, "core-fast.yml")
	required := readTierWorkflow(t, "ci.yml")
	settings := triggerSettings(t, RepoRoot(t), "ci.yml", "pull_request")
	if !reflect.DeepEqual(settings["branches"], []any{"main", "master"}) {
		t.Fatal("re-evaluate Core lint/vet ownership when Required target branches change")
	}
	requireUnfilteredTrigger(t, RepoRoot(t), "ci.yml", "pull_request")
	coreSpec := readEfficiencyWorkflow(t, "core-fast.yml")
	requiredSpec := readEfficiencyWorkflow(t, "ci.yml")
	if coreSpec.Jobs["lint"].Uses != "./.github/workflows/lint.yml" ||
		coreSpec.Jobs["lint"].Uses != requiredSpec.Jobs["lint"].Uses ||
		!reflect.DeepEqual(coreSpec.Jobs["lint"].With, requiredSpec.Jobs["lint"].With) {
		t.Fatal("lint owners must use the same reusable lane and baseline")
	}
	requireStrictEfficiencyCommand(t, coreSpec, "vet-all", "make vet")
	requireStrictEfficiencyCommand(t, requiredSpec, "test", "make vet")
	for _, tc := range []struct {
		name, base string
		draft      bool
	}{
		{"ready main", "main", false}, {"draft main", "main", true},
		{"ready master", "master", false},
		{"ready refactor", "refactor/installer-core-clean-architecture", false},
		{"draft refactor", "refactor/installer-core-clean-architecture", true},
		{"ready feature", "feat/project-lifecycle", false},
		{"draft feature", "feat/project-lifecycle", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := map[string]any{
				tierCanceledContext: false, "github.event_name": "pull_request",
				"github.base_ref": tc.base, "github.event.pull_request.draft": tc.draft,
				"needs.changes.result": "success", "needs.changes.outputs.lint": "true",
			}
			requiredTriggered := tc.base == "main" || tc.base == "master"
			for _, pair := range [][2]string{{"lint", "lint"}, {"vet-all", "test"}} {
				owners := 0
				if evalTierJob(t, core, pair[0], ctx) {
					owners++
				}
				if requiredTriggered && evalTierJob(t, required, pair[1], ctx) {
					owners++
				}
				if owners != 1 {
					t.Errorf("%s has %d active owners, want exactly one", pair[0], owners)
				}
			}
		})
	}
}

func requireStrictEfficiencyCommand(t *testing.T, workflow efficiencyWorkflow, job, command string) {
	t.Helper()
	spec, exists := workflow.Jobs[job]
	if !exists || spec.ContinueOnError != nil && spec.ContinueOnError != false {
		t.Fatalf("%s must retain a strict job", job)
	}
	for _, step := range spec.Steps {
		if strings.TrimSpace(step.Run) == command {
			if step.If != "" || step.ContinueOnError != nil && step.ContinueOnError != false {
				t.Fatalf("%s must retain unconditional strict %q", job, command)
			}
			return
		}
	}
	t.Fatalf("%s lost %q", job, command)
}

func TestCIEfficiency_CoverageDoesNotRepeatCoreTests(t *testing.T) {
	core := readEfficiencyWorkflow(t, "core-fast.yml")
	requireStrictEfficiencyCommand(t, core, "test-core", "make test-core")
	if core.Jobs["test-core"].If != "" {
		t.Fatal("strict Core tests must still cover Draft and stacked PRs")
	}
	for _, job := range core.Jobs {
		for _, step := range job.Steps {
			if strings.Contains(step.Run, "-cover") {
				t.Fatal("Core must not repeat its suite for advisory coverage")
			}
		}
	}
	coverage := readEfficiencyWorkflow(t, "coverage.yml")
	for _, step := range coverage.Jobs["coverage"].Steps {
		if strings.Contains(step.Run, "-coverprofile=coverage/cli.out ./cli/...") &&
			strings.Contains(step.Run, "-coverprofile=\"$agentplugins_cover\" ./...") {
			if step.If != "" || step.ContinueOnError != nil && step.ContinueOnError != false {
				t.Fatal("the dedicated Core/CLI coverage collection must stay strict")
			}
			return
		}
	}
	t.Fatal("dedicated Coverage lost the Core or CLI instrumented suite")
}

func TestCIEfficiency_Windows386CompilesOnce(t *testing.T) {
	workflow := readEfficiencyWorkflow(t, "core-fast.yml")
	job := workflow.Jobs["cross-build"]
	if !slices.Equal(job.Strategy.Matrix.Goos, []string{"linux", "darwin", "windows"}) {
		t.Fatal("keep every core cross-build target")
	}
	executions := 0
	for _, step := range job.Steps {
		if step.Env["GOARCH"] != "386" {
			continue
		}
		if step.Env["GOOS"] != "windows" || step.WorkingDirectory != "plugininstall" ||
			step.Run != "go test -c -o \"$RUNNER_TEMP/plugininstall-fs-windows-386.test.exe\" ./adapters/fs" ||
			step.ContinueOnError != nil && step.ContinueOnError != false {
			t.Fatal("preserve strict Windows 386 file-publication ABI compilation")
		}
		for _, goos := range job.Strategy.Matrix.Goos {
			if step.If == "" || truthy(evalTemplate(t, step.If, map[string]any{"matrix.goos": goos})) {
				executions++
			}
		}
	}
	if executions != 1 {
		t.Fatalf("Windows 386 compilation executes %d times, want exactly once", executions)
	}
}
