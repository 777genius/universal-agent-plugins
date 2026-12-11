package installer

import (
	"path/filepath"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/statev2"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/all"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/ports"
)

// Dependency installs run through the facade. A facade run killed mid-write
// must leave its plan where CLI repair looks for it, and only for the scopes
// whose clients prove their probes; project scopes stay manual.
func TestFacadeRecordsAttemptPlansWhereRepairReadsThem(t *testing.T) {
	stateRoot := filepath.Join(t.TempDir(), "uap")
	eng, err := newTestEngine(t, Config{StateRoot: stateRoot, Registry: all.Default()})
	if err != nil {
		t.Fatal(err)
	}
	svc := eng.lifecycle(nil, BindingFacts{}, nil)
	if svc.AttemptPlans != statev2.AttemptPlansIn(stateRoot) {
		t.Fatalf("facade plan store = %+v", svc.AttemptPlans)
	}
	prober, ok := svc.Activator.(ports.NativeObjectProber)
	if !ok {
		t.Fatal("seamActivator dropped the native object probe")
	}
	for _, tc := range []struct {
		client domain.ClientID
		scope  domain.InstallScope
		want   bool
	}{
		{domain.ClientGemini, domain.ScopeUser, true},
		{domain.ClientCline, domain.ScopeUser, true},
		{domain.ClientGemini, domain.ScopeProject, false},
		{domain.ClientCline, domain.ScopeProject, false},
		{domain.ClientCodex, domain.ScopeProject, false},
		{domain.ClientClaude, domain.ScopeProject, false},
	} {
		if got := prober.RecoversFromAttemptPlan(tc.client, tc.scope); got != tc.want {
			t.Errorf("%s %s recovers from a plan = %v, want %v", tc.client, tc.scope, got, tc.want)
		}
	}
}
