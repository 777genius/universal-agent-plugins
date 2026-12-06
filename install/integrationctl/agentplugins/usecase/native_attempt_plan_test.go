package usecase

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/statev2"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/providers"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/providerstest"
)

type recordingAttemptPlans struct {
	statev2.AttemptPlans
	saved []domain.NativeAttemptPlan
}

func (plans *recordingAttemptPlans) SaveAttemptPlan(plan domain.NativeAttemptPlan) error {
	plans.saved = append(plans.saved, plan)
	return plans.AttemptPlans.SaveAttemptPlan(plan)
}

// A bare attempt records its plan before the first native write, with an
// absence proof only for objects that really were absent, and forgets it
// once the attempt is acknowledged.
func TestBareAttemptPlanPrecedesNativeWritesAndIsForgotten(t *testing.T) {
	setup := func(t *testing.T) (Service, statev2.Store, *recordingAttemptPlans, domain.DetectedClient, *[][]string) {
		root := t.TempDir()
		t.Setenv("CLINE_MCP_SETTINGS_PATH", filepath.Join(root, "cline-data", "settings", "cline_mcp_settings.json"))
		service, store, _ := serviceFixture(t)
		plans := &recordingAttemptPlans{AttemptPlans: statev2.AttemptPlans{Dir: filepath.Join(root, "plans")}}
		service.AttemptPlans = plans
		var atLocks [][]string
		kernel := nativeconfig.NewWithLockAcquirer(func(nativeconfig.Paths, nativeconfig.Codec) (func() error, error) {
			entries, _ := os.ReadDir(plans.Dir)
			names := make([]string, 0, len(entries))
			for _, entry := range entries {
				names = append(names, entry.Name())
			}
			atLocks = append(atLocks, names)
			return func() error { return nil }, nil
		})
		service.Activator = providerstest.NewActivator(providers.Activator{NativeConfig: &kernel})
		client := domain.DetectedClient{ClientID: domain.ClientCline, DisplayName: "Cline", Status: domain.DetectionDetected, ConfigRoot: filepath.Join(root, ".cline")}
		return service, store, plans, client, &atLocks
	}

	t.Run("plan with both absence proofs is durable before writes and forgotten after", func(t *testing.T) {
		service, store, plans, client, atLocks := setup(t)
		add := clinePackageInput(t, client, "1.0.0", "sha256:cline-v1", "sha256:cline-manifest-v1", "sh")
		if _, err := service.AddGroup(context.Background(), GroupInput{Targets: []AddInput{add}, OperationGroupID: "cline-add", Confirmed: true}); err != nil {
			t.Fatal(err)
		}
		if len(plans.saved) != 1 || len(plans.saved[0].Planned) != 2 {
			t.Fatalf("expected one plan with two objects: %+v", plans.saved)
		}
		// Both objects exist now, so absence proofs for both show that the plan
		// was probed and saved before the skill swap and the MCP write.
		if !slices.Equal(plans.saved[0].AbsentBefore, []string{"cline-mcp:docs", "cline-skill:docs"}) {
			t.Fatalf("absence proofs = %v", plans.saved[0].AbsentBefore)
		}
		if _, err := os.Stat(filepath.Join(client.ConfigRoot, "skills", "docs", "SKILL.md")); err != nil {
			t.Fatalf("skill was not written: %v", err)
		}
		want := plans.saved[0].AttemptID + ".json"
		if len(*atLocks) == 0 || !slices.Equal((*atLocks)[0], []string{want}) {
			t.Fatalf("plan was not durable at the first native config write: %v", *atLocks)
		}
		state, err := store.Load()
		if err != nil {
			t.Fatal(err)
		}
		if attempt := onlyBinding(state.Installations[0]).NativeActivationAttempt; attempt != "" {
			t.Fatalf("successful add left attempt %s open", attempt)
		}
		if entries, _ := os.ReadDir(plans.Dir); len(entries) != 0 {
			t.Fatalf("an acknowledged attempt kept its plan: %v", entries)
		}
	})

	t.Run("pre-existing object gets no absence proof", func(t *testing.T) {
		service, store, plans, client, _ := setup(t)
		if err := os.MkdirAll(filepath.Join(client.ConfigRoot, "skills", "docs"), 0o700); err != nil {
			t.Fatal(err)
		}
		add := clinePackageInput(t, client, "1.0.0", "sha256:cline-v1", "sha256:cline-manifest-v1", "sh")
		_, err := service.AddGroup(context.Background(), GroupInput{Targets: []AddInput{add}, OperationGroupID: "cline-add", Confirmed: true})
		if len(plans.saved) != 1 || !slices.Equal(plans.saved[0].AbsentBefore, []string{"cline-mcp:docs"}) {
			t.Fatalf("plan did not record exactly the absent planned objects: %+v", plans.saved)
		}
		// Cline refuses the unowned folder before any write, so the effect is
		// certain: the attempt closes and its plan is forgotten.
		if err == nil || !strings.Contains(err.Error(), "already exists without agentplugins ownership") {
			t.Fatalf("Cline did not refuse the unowned skill folder: %v", err)
		}
		state, err := store.Load()
		if err != nil {
			t.Fatal(err)
		}
		if attempt := onlyBinding(state.Installations[0]).NativeActivationAttempt; attempt != "" {
			t.Fatalf("a refusal before any write left attempt %s open", attempt)
		}
		if entries, _ := os.ReadDir(plans.Dir); len(entries) != 0 {
			t.Fatalf("a closed attempt kept its plan: %v", entries)
		}
	})
}

// killedActivator stands in for a run killed during its client writes: the
// writes land and no effect is recorded, so the attempt and its plan stay as
// a SIGKILL leaves them.
type killedActivator struct{ providers.Activator }

func (a killedActivator) Activate(ctx context.Context, request domain.ActivationRequest) (domain.ActivationOutcome, error) {
	outcome, err := a.Activator.Activate(ctx, request)
	outcome.NativeEffect = domain.NativeEffectUncertain
	return outcome, errors.Join(err, errors.New("killed during the client write"))
}

// The plan of a killed add is what repair --yes settles from, through the
// real plan store: it survives the uncertain effect, an unusable one keeps
// the attempt manual, and a usable one is adopted, closes the attempt and is
// deleted.
func TestKilledAttemptIsSettledFromItsStoredPlan(t *testing.T) {
	root := t.TempDir()
	t.Setenv("CLINE_MCP_SETTINGS_PATH", filepath.Join(root, "cline-data", "settings", "cline_mcp_settings.json"))
	service, store, _ := serviceFixture(t)
	plans := statev2.AttemptPlans{Dir: filepath.Join(root, "plans")}
	service.AttemptPlans = plans
	live := providerstest.NewActivator(providers.Activator{})
	service.Activator = killedActivator{live}
	client := domain.DetectedClient{ClientID: domain.ClientCline, DisplayName: "Cline", Status: domain.DetectionDetected, ConfigRoot: filepath.Join(root, ".cline")}
	add := clinePackageInput(t, client, "1.0.0", "sha256:cline-v1", "sha256:cline-manifest-v1", "sh")
	if _, err := service.AddGroup(context.Background(), GroupInput{Targets: []AddInput{add}, OperationGroupID: "cline-add", Confirmed: true}); err == nil {
		t.Fatal("the killed add reported success")
	}
	service.Activator = live
	state, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	installationID, binding := state.Installations[0].InstallationID, onlyBinding(state.Installations[0])
	attempt := binding.NativeActivationAttempt
	if _, found, err := plans.LoadAttemptPlan(attempt); attempt == "" || !found || err != nil {
		t.Fatalf("an uncertain effect did not keep attempt %q with its plan: %v %v", attempt, found, err)
	}
	if got := service.InterruptedAttemptConfirmation(installationID, binding); got != AttemptPlanRecorded {
		t.Fatalf("confirmation = %v, want a recorded plan", got)
	}
	if !service.guardFrozenProfiles(context.Background(), nil, nil).recoversFromAttemptPlan(domain.ClientCline, domain.ScopeUser) {
		t.Fatal("an operation with an opted profile would record no plan")
	}
	input := InterruptedAttemptInput{InstallationID: installationID, Client: client, Scope: domain.ScopeUser, Confirmed: true}
	path := filepath.Join(plans.Dir, attempt+".json")
	good, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	foreign, _, _ := plans.LoadAttemptPlan(attempt)
	foreign.BindingID = "another-binding"
	for name, spoil := range map[string]func() error{
		"missing":         func() error { return os.Remove(path) },
		"corrupt":         func() error { return os.WriteFile(path, []byte("{"), 0o600) },
		"another binding": func() error { return plans.SaveAttemptPlan(foreign) },
	} {
		if err := spoil(); err != nil {
			t.Fatal(err)
		}
		if got := service.InterruptedAttemptConfirmation(installationID, binding); got != AttemptPlanMissing {
			t.Fatalf("%s plan: confirmation = %v, want a missing plan", name, got)
		}
		if _, err := service.ConfirmInterruptedNativeAttempt(context.Background(), input); err == nil || !strings.Contains(err.Error(), "manual recovery") {
			t.Fatalf("%s plan was settled: %v", name, err)
		}
		if err := os.WriteFile(path, good, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	result, err := service.ConfirmInterruptedNativeAttempt(context.Background(), input)
	if err != nil || !result.Recorded || result.AttemptID != attempt {
		t.Fatalf("the planned attempt was not settled: %+v %v", result, err)
	}
	state, err = store.Load()
	if err != nil {
		t.Fatal(err)
	}
	settled := onlyBinding(state.Installations[0])
	owned := make([]string, 0, len(settled.NativeObjects))
	for _, object := range domain.ClientNativeObjects(settled.NativeObjects) {
		owned = append(owned, object.ObjectID)
	}
	if settled.NativeActivationAttempt != "" || settled.Activation != domain.ActivationFailed || !slices.Equal(owned, []string{"cline-mcp:docs", "cline-skill:docs"}) {
		t.Fatalf("settled binding: attempt %q activation %q owned %v", settled.NativeActivationAttempt, settled.Activation, owned)
	}
	if _, found, err := plans.LoadAttemptPlan(attempt); found || err != nil {
		t.Fatalf("the settled attempt kept its plan: %v %v", found, err)
	}
}

type fullDiskAttemptPlans struct{ statev2.AttemptPlans }

func (fullDiskAttemptPlans) SaveAttemptPlan(domain.NativeAttemptPlan) error {
	return errors.New("no space left on device")
}

// A plan that cannot be saved never stops an install, and a run that then
// ends uncertain says why its attempt has no plan.
func TestUnsavedAttemptPlanIsReportedOnlyWhenTheAttemptStaysOpen(t *testing.T) {
	for _, killed := range []bool{false, true} {
		root := t.TempDir()
		t.Setenv("CLINE_MCP_SETTINGS_PATH", filepath.Join(root, "cline-data", "settings", "cline_mcp_settings.json"))
		service, _, _ := serviceFixture(t)
		service.AttemptPlans = fullDiskAttemptPlans{statev2.AttemptPlans{Dir: filepath.Join(root, "plans")}}
		live := providerstest.NewActivator(providers.Activator{})
		service.Activator = live
		if killed {
			service.Activator = killedActivator{live}
		}
		client := domain.DetectedClient{ClientID: domain.ClientCline, DisplayName: "Cline", Status: domain.DetectionDetected, ConfigRoot: filepath.Join(root, ".cline")}
		add := clinePackageInput(t, client, "1.0.0", "sha256:cline-v1", "sha256:cline-manifest-v1", "sh")
		_, err := service.AddGroup(context.Background(), GroupInput{Targets: []AddInput{add}, OperationGroupID: "cline-add", Confirmed: true})
		if !killed && err != nil {
			t.Fatalf("an unsaved plan stopped a successful install: %v", err)
		}
		if killed && (err == nil || !strings.Contains(err.Error(), "recovery plan") || !strings.Contains(err.Error(), "no space left on device")) {
			t.Fatalf("the uncertain run did not report its unsaved plan: %v", err)
		}
	}
}
