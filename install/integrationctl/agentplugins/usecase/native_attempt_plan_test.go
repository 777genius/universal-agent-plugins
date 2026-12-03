package usecase

import (
	"context"
	"os"
	"path/filepath"
	"slices"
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
		_, _ = service.AddGroup(context.Background(), GroupInput{Targets: []AddInput{add}, OperationGroupID: "cline-add", Confirmed: true})
		if len(plans.saved) != 1 || !slices.Equal(plans.saved[0].AbsentBefore, []string{"cline-mcp:docs"}) {
			t.Fatalf("plan did not record exactly the absent planned objects: %+v", plans.saved)
		}
		state, err := store.Load()
		if err != nil {
			t.Fatal(err)
		}
		if attempt := onlyBinding(state.Installations[0]).NativeActivationAttempt; attempt != "" {
			if _, found, _ := plans.LoadAttemptPlan(attempt); !found {
				t.Fatal("an attempt that stays open lost its plan")
			}
			return
		}
		if entries, _ := os.ReadDir(plans.Dir); len(entries) != 0 {
			t.Fatalf("a closed attempt kept its plan: %v", entries)
		}
	})
}
