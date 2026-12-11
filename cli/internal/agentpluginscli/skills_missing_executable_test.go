package agentpluginscli

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/cli/internal/agentpluginscli/prompt"
	"github.com/777genius/plugin-kit-ai/cli/internal/agentpluginscli/skillspicker"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/statev2"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

func skillsTargetForTest(t *testing.T, targets []skillspicker.Target, id string) skillspicker.Target {
	t.Helper()
	for _, target := range targets {
		if target.Id == id {
			return target
		}
	}
	t.Fatalf("missing %s target: %+v", id, targets)
	return skillspicker.Target{}
}

// Both picker surfaces use this projection; the selected healthy peer then
// reaches the same SDK admission as Skills preparation, with immutable cached
// package bytes instead of host Git transport. Explicit refused targets remain
// subject to SDK admission, with no publication or native effects.
func TestSkillsTargetsSkipConfigOnlyCLIAndPrepareHealthyPeer(t *testing.T) {
	for _, executable := range []string{"", " \t\n"} {
		t.Run("missing="+executable, func(t *testing.T) {
			journey := newSavedJourney(t, t.TempDir())
			app := journey.cli.app
			copilot, cursor := fixtureClient(t, domain.ClientCopilot), fixtureClient(t, domain.ClientCursor)
			copilot.ExecutablePath = executable
			app.Detector = staticDetector{clients: []domain.DetectedClient{cursor, copilot}}
			if !app.Installer.RequiresClientExecutable("copilot") || app.Installer.RequiresClientExecutable("cursor") {
				t.Fatal("fixture must retain actual User executable policies")
			}
			targets, err := app.skillsTargets(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			unavailable := skillsTargetForTest(t, targets, "copilot")
			if unavailable.Available || unavailable.Reason == nil || !strings.Contains(*unavailable.Reason, "command-line program was not found on PATH") {
				t.Fatalf("missing executable was selectable or unexplained: %+v", unavailable)
			}
			request := skillsTargetSelectionRequest(targets)
			if !reflect.DeepEqual(request.DefaultIDs, []domain.ClientID{domain.ClientCursor}) {
				t.Fatalf("unavailable target selected by default: %+v", request)
			}
			selected, err := prompt.ValidateSelection(request, request.DefaultIDs)
			if err != nil {
				t.Fatal(err)
			}
			pin := seedDependencyCheckPackage(t, journey.cli, "pdf", "")
			app.SourceAcquirer = dependencyCheckForbiddenEffects{}
			adapter := &dependencyInstaller{app: app, opts: app.skillsOptions(), detected: detectedClientMap([]domain.DetectedClient{cursor, copilot})}
			actions := []dependencyAction{{Alias: pin.Alias, ClientID: string(selected.IDs[0]), Action: environment.ActionInstall, Package: &pin}}
			prepared, err := preflightDependencyAdapter(t.Context(), adapter, actions)
			if err != nil || len(prepared) != 1 || prepared[0].ClientID != "cursor" {
				t.Fatalf("healthy default peer was blocked: %+v %v", prepared, err)
			}
			actions[0].ClientID = "copilot"
			prepared, err = preflightDependencyAdapter(t.Context(), adapter, actions)
			var refused *dependencyPreflightError
			if !errors.As(err, &refused) || refused.ClientID != "copilot" || len(prepared) != 0 {
				t.Fatalf("explicit target bypassed SDK refusal: %+v %v", prepared, err)
			}
			app.Detector = staticDetector{clients: []domain.DetectedClient{cursor}}
			control, err := app.skillsTargets(t.Context())
			if err != nil || !reflect.DeepEqual(skillsTargetSelectionRequest(control).DefaultIDs, request.DefaultIDs) {
				t.Fatalf("configuration remnant changed healthy defaults versus fresh Cursor: %+v %v", control, err)
			}
			manifest, lock := app.dependencyPaths()
			for _, path := range []string{manifest, lock, cursor.ConfigRoot, copilot.ConfigRoot} {
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Fatalf("read-only selection/preflight wrote %s: %v", path, err)
				}
			}
			if state := journey.state(t); len(state.Installations) != 0 || journey.runner.calls != 0 {
				t.Fatal("selection/preflight created native effects", state.Installations)
			}
		})
	}
}

func skillsProjectAvailabilityApp(t *testing.T) App {
	t.Helper()
	journey := newSavedJourney(t, t.TempDir())
	app := journey.cli.app
	project, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	stateRoot := filepath.Join(project, ".uap")
	app.Scope, app.ProjectRoot, app.DependenciesRoot = domain.ScopeProject, project, project
	app.ManagedRoot = filepath.Join(stateRoot, "managed")
	app.EnvironmentLockPath = filepath.Join(stateRoot, "environment.lock")
	app.StateStore = statev2.Store{Path: filepath.Join(stateRoot, "state-v2.json"), ProjectRoot: project}
	helper, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	app.Installer, err = installer.New(installer.Config{ProjectRoot: project, StateRoot: stateRoot, Registry: app.ClientRegistry, HelperExecutable: helper})
	if err != nil {
		t.Fatal(err)
	}
	return app
}

func TestSkillsTargetsUseScopedExecutablePolicyAndKeepSafeRefusals(t *testing.T) {
	journey := newSavedJourney(t, t.TempDir())
	project := skillsProjectAvailabilityApp(t)
	client := fixtureClient(t, domain.ClientCopilot)
	client.ExecutablePath = ""
	for _, app := range []App{journey.cli.app, project} {
		app.Detector = staticDetector{clients: []domain.DetectedClient{client}}
		targets, err := app.skillsTargets(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		target := skillsTargetForTest(t, targets, "copilot")
		if target.Available == app.Installer.RequiresClientExecutable("copilot") {
			t.Fatalf("availability differs from %s executable policy: %+v reason=%v", app.scope(), target, target.Reason)
		}
		if app.scope() == domain.ScopeProject && (!target.Available || !strings.HasPrefix(target.DisplayPath, project.ProjectRoot)) {
			t.Fatalf("file-only Project surface became unavailable: %+v", target)
		}
	}
	client.DetectionError = errors.New("private configuration inspection failure")
	app := journey.cli.app
	app.Detector = staticDetector{clients: []domain.DetectedClient{client}}
	targets, err := app.skillsTargets(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	target := skillsTargetForTest(t, targets, "copilot")
	if target.Available || target.Reason == nil || *target.Reason != "Client configuration could not be inspected safely" {
		t.Fatalf("executable reason displaced safe inspection refusal: %+v", target)
	}
	app.Installer = nil
	if targets, err := app.skillsTargets(t.Context()); err != nil || len(targets) != 0 {
		t.Fatalf("missing User installer must keep targets ineligible: %+v %v", targets, err)
	}
	project.Installer = nil
	if targets, err := project.skillsTargets(t.Context()); err == nil || len(targets) != 0 {
		t.Fatalf("missing Project installer must retain namespace refusal: %+v %v", targets, err)
	}
}
