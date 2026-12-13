package environment

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
	legacyports "github.com/777genius/plugin-kit-ai/install/integrationctl/ports"
)

// scriptedMutator answers per client so tests describe one agent's behavior.
type scriptedMutator struct {
	prepareErr map[string]error
	applyErr   map[string]error
	results    map[string]installer.Result
	prepared   []string
	applied    []string
	current    string
}

func (mutator *scriptedMutator) Prepare(_ context.Context, binding PreparedBinding) (*installer.PreparedOperation, error) {
	mutator.prepared = append(mutator.prepared, binding.ClientID)
	if err := mutator.prepareErr[binding.ClientID]; err != nil {
		return nil, err
	}
	mutator.current = binding.ClientID
	return &installer.PreparedOperation{}, nil
}

func (mutator *scriptedMutator) Apply(_ context.Context, _ *installer.PreparedOperation) (installer.Result, error) {
	client := mutator.current
	mutator.applied = append(mutator.applied, client)
	result, ok := mutator.results[client]
	if !ok {
		result = installer.Result{Outcome: installer.OutcomeCompleted, Mutated: true}
	}
	return result, mutator.applyErr[client]
}

func bindings(clients ...string) PreparedSync {
	plan := PreparedSync{}
	for _, client := range clients {
		plan.Bindings = append(plan.Bindings, PreparedBinding{Alias: "demo", ClientID: client, Action: ActionInstall})
	}
	return plan
}

func statuses(outcomes []BindingOutcome) []BindingStatus {
	out := make([]BindingStatus, len(outcomes))
	for index, outcome := range outcomes {
		out[index] = outcome.Status
	}
	return out
}

func TestApplySyncOneFailingClientDoesNotBlockOthers(t *testing.T) {
	cases := map[string]*scriptedMutator{
		"prepare error":      {prepareErr: map[string]error{"codex": errors.New("codex is not detected")}},
		"apply error":        {applyErr: map[string]error{"codex": errors.New("native plugin install failed")}},
		"incomplete outcome": {results: map[string]installer.Result{"codex": {Outcome: installer.OutcomeIncomplete, Reason: "activation pending"}}},
		"conflict outcome":   {results: map[string]installer.Result{"codex": {Outcome: installer.OutcomeConflict, Reason: "foreign destination"}}},
	}
	for name, mutator := range cases {
		t.Run(name, func(t *testing.T) {
			outcomes, err := (Coordinator{Mutator: mutator}).ApplySync(context.Background(), bindings("claude", "codex", "gemini"), true)
			want := []BindingStatus{BindingApplied, BindingFailed, BindingApplied}
			if got := statuses(outcomes); fmt.Sprint(got) != fmt.Sprint(want) {
				t.Fatalf("statuses %v, want %v", got, want)
			}
			var syncErr *SyncError
			if !errors.As(err, &syncErr) || syncErr.Stopped != nil {
				t.Fatalf("want a non-stopped SyncError, got %v", err)
			}
			if outcomes[1].Err == nil {
				t.Fatal("the failed binding must carry its own cause")
			}
		})
	}
}

func TestApplySyncUnclosedProbeStopsBeforeLaterBindings(t *testing.T) {
	closeErr := errors.New("process containment close failed")
	unclosed := &domain.UnclosedClientProbe{Operation: "Claude Code plugin listing", Err: closeErr}
	for name, cause := range map[string]error{
		"bare":    unclosed,
		"wrapped": fmt.Errorf("observe native identity: %w", unclosed),
	} {
		t.Run(name, func(t *testing.T) {
			mutator := &scriptedMutator{
				applyErr: map[string]error{"claude": cause},
				results:  map[string]installer.Result{"claude": {Outcome: installer.OutcomeIncomplete}},
			}
			outcomes, err := (Coordinator{Mutator: mutator}).ApplySync(context.Background(), bindings("codex", "claude", "gemini"), true)
			want := []BindingStatus{BindingApplied, BindingFailed, BindingNotAttempted}
			if got := statuses(outcomes); fmt.Sprint(got) != fmt.Sprint(want) {
				t.Fatalf("statuses %v, want %v", got, want)
			}
			if fmt.Sprint(mutator.prepared) != "[codex claude]" || fmt.Sprint(mutator.applied) != "[codex claude]" {
				t.Fatalf("later binding reached preparation or apply: prepared=%v applied=%v", mutator.prepared, mutator.applied)
			}
			var syncErr *SyncError
			if !errors.As(err, &syncErr) || syncErr.Stopped == nil {
				t.Fatalf("want a stopped SyncError, got %v", err)
			}
			var observed *domain.UnclosedClientProbe
			if !errors.As(err, &observed) || observed != unclosed || !errors.Is(err, closeErr) {
				t.Fatalf("original cleanup cause must stay classifiable, got %v", err)
			}
			if outcomes[1].Result == nil || outcomes[1].Result.Outcome != installer.OutcomeIncomplete {
				t.Fatalf("failed binding must retain its incomplete result: %+v", outcomes[1])
			}
			if outcomes[2].Result != nil || !domain.IsUnclosedClientProbe(outcomes[2].Err) || !errors.Is(outcomes[2].Err, closeErr) {
				t.Fatalf("skipped binding must retain the cleanup refusal without a result: %+v", outcomes[2])
			}
		})
	}
}

func TestApplySyncBindingDeadlineDoesNotCancelHealthyParent(t *testing.T) {
	for _, preparing := range []bool{false, true} {
		t.Run(fmt.Sprintf("prepare=%v", preparing), func(t *testing.T) {
			cause := fmt.Errorf("observe native identity for codex: %w", &domain.IsolatedProbeTimeout{
				Operation: "Codex registry", Budget: time.Second, Elapsed: time.Second, Err: context.DeadlineExceeded})
			mutator := &scriptedMutator{results: map[string]installer.Result{"codex": {Outcome: installer.OutcomeIncomplete}}}
			if preparing {
				mutator.prepareErr = map[string]error{"codex": cause}
			} else {
				mutator.applyErr = map[string]error{"codex": cause}
			}
			outcomes, err := (Coordinator{Mutator: mutator}).ApplySync(context.Background(), bindings("codex", "opencode"), true)
			if got := fmt.Sprint(statuses(outcomes)); got != "[failed applied]" {
				t.Fatalf("statuses = %s", got)
			}
			var syncErr *SyncError
			if !errors.As(err, &syncErr) || syncErr.Stopped != nil || !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("want retained local deadline without stopping, got %v", err)
			}
		})
	}
}

func TestApplySyncDeadlineWithUnclosedProbeStillStops(t *testing.T) {
	cause := errors.Join(&domain.IsolatedProbeTimeout{Operation: "Codex registry", Err: context.DeadlineExceeded},
		&domain.UnclosedClientProbe{Operation: "Codex registry", Err: context.DeadlineExceeded})
	mutator := &scriptedMutator{applyErr: map[string]error{"codex": cause},
		results: map[string]installer.Result{"codex": {Outcome: installer.OutcomeIncomplete}}}
	outcomes, err := (Coordinator{Mutator: mutator}).ApplySync(context.Background(), bindings("codex", "opencode"), true)
	if got := fmt.Sprint(statuses(outcomes)); got != "[failed not_attempted]" {
		t.Fatalf("statuses = %s", got)
	}
	if !domain.IsUnclosedClientProbe(err) || !errors.Is(err, context.DeadlineExceeded) || len(mutator.prepared) != 1 {
		t.Fatalf("uncertain timed-out probe must stop before later preparation: %v", err)
	}
}

func TestApplySyncRawDeadlineStillStops(t *testing.T) {
	for name, failure := range map[string]error{
		"raw deadline":            context.DeadlineExceeded,
		"joined runner failure":   errors.Join(context.DeadlineExceeded, errors.New("runner inspection failed")),
		"joined isolated timeout": errors.Join(&domain.IsolatedProbeTimeout{Err: context.DeadlineExceeded}, errors.New("persistence failed")),
	} {
		t.Run(name, func(t *testing.T) {
			mutator := &scriptedMutator{applyErr: map[string]error{"codex": failure}}
			outcomes, err := (Coordinator{Mutator: mutator}).ApplySync(context.Background(), bindings("codex", "opencode"), true)
			if got := fmt.Sprint(statuses(outcomes)); got != "[failed not_attempted]" {
				t.Fatalf("statuses = %s", got)
			}
			if !errors.Is(err, context.DeadlineExceeded) || len(mutator.prepared) != 1 {
				t.Fatalf("unclassified deadline must stop before later preparation: %v", err)
			}
		})
	}
}

func TestApplySyncParentDeadlineStopsRemainingBindings(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	mutator := &scriptedMutator{applyErr: map[string]error{"codex": ctx.Err()}}
	outcomes, err := (Coordinator{Mutator: mutator}).ApplySync(ctx, bindings("codex", "opencode"), true)
	if got := fmt.Sprint(statuses(outcomes)); got != "[failed not_attempted]" {
		t.Fatalf("statuses = %s", got)
	}
	if !errors.Is(err, context.DeadlineExceeded) || len(mutator.prepared) != 1 {
		t.Fatalf("expired parent must stop before later preparation: %v", err)
	}
}

func TestApplySyncRecoveryRequiredStopsRemainingBindings(t *testing.T) {
	mutator := &scriptedMutator{prepareErr: map[string]error{"codex": installer.ErrRecoveryRequired}}
	outcomes, err := (Coordinator{Mutator: mutator}).ApplySync(context.Background(), bindings("claude", "codex", "gemini"), true)
	want := []BindingStatus{BindingApplied, BindingFailed, BindingNotAttempted}
	if got := statuses(outcomes); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("statuses %v, want %v", got, want)
	}
	if !errors.Is(err, installer.ErrRecoveryRequired) {
		t.Fatalf("recovery cause must stay classifiable, got %v", err)
	}
	if len(mutator.applied) != 1 {
		t.Fatalf("no binding may run after recovery is required: %v", mutator.applied)
	}
	if !errors.Is(outcomes[2].Err, installer.ErrRecoveryRequired) {
		t.Fatal("a skipped binding must say why it was skipped")
	}
}

func TestApplySyncStopMarkerAndResultOutcomesEndTheSync(t *testing.T) {
	cases := map[string]*scriptedMutator{
		"marked guard":     {prepareErr: map[string]error{"codex": Stop(errors.New("inputs changed after review"))}},
		"marked timeout":   {applyErr: map[string]error{"codex": Stop(&domain.IsolatedProbeTimeout{Err: context.DeadlineExceeded})}},
		"explicit cancel":  {applyErr: map[string]error{"codex": installer.ErrCancelled}},
		"plan changed":     {applyErr: map[string]error{"codex": installer.ErrPlanChanged}},
		"recovery outcome": {results: map[string]installer.Result{"codex": {Outcome: installer.OutcomeRecovery}}},
		"canceled outcome": {results: map[string]installer.Result{"codex": {Outcome: installer.OutcomeCancelled}}},
	}
	for name, mutator := range cases {
		t.Run(name, func(t *testing.T) {
			outcomes, err := (Coordinator{Mutator: mutator}).ApplySync(context.Background(), bindings("claude", "codex", "gemini"), true)
			if outcomes[2].Status != BindingNotAttempted {
				t.Fatalf("later binding must not run after a stopping failure: %v", statuses(outcomes))
			}
			var syncErr *SyncError
			if !errors.As(err, &syncErr) || syncErr.Stopped == nil {
				t.Fatalf("want a stopped SyncError, got %v", err)
			}
		})
	}
}

func TestApplySyncCanceledContextStopsBeforeLaterBindings(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	mutator := &cancelingMutator{scriptedMutator: &scriptedMutator{}, cancel: cancel}
	outcomes, err := (Coordinator{Mutator: mutator}).ApplySync(ctx, bindings("claude", "codex"), true)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want context.Canceled, got %v", err)
	}
	if outcomes[1].Status != BindingNotAttempted {
		t.Fatalf("statuses %v", statuses(outcomes))
	}
}

type cancelingMutator struct {
	*scriptedMutator
	cancel context.CancelFunc
}

func (mutator *cancelingMutator) Apply(ctx context.Context, prepared *installer.PreparedOperation) (installer.Result, error) {
	mutator.cancel()
	return installer.Result{Outcome: installer.OutcomeCompleted, Mutated: true}, ctx.Err()
}

func TestApplySyncRejectsPlanWithMissingActionBeforeMutating(t *testing.T) {
	mutator := &scriptedMutator{}
	plan := bindings("claude", "codex")
	plan.Bindings[1].Action = ""
	if _, err := (Coordinator{Mutator: mutator}).ApplySync(context.Background(), plan, true); !errors.Is(err, ErrSourceChange) {
		t.Fatalf("want ErrSourceChange, got %v", err)
	}
	if len(mutator.applied) != 0 {
		t.Fatal("an unusable plan must not be applied partially")
	}
}

func TestApplySyncSuccessReturnsNoErrorAndKeepsUnchangedBindings(t *testing.T) {
	plan := bindings("claude", "codex")
	plan.Bindings[0].Action = ActionUnchanged
	outcomes, err := (Coordinator{Mutator: &scriptedMutator{}}).ApplySync(context.Background(), plan, true)
	if err != nil || fmt.Sprint(statuses(outcomes)) != fmt.Sprint([]BindingStatus{BindingUnchanged, BindingApplied}) {
		t.Fatalf("%v %v", statuses(outcomes), err)
	}
	if got := Results(outcomes); len(got) != 1 {
		t.Fatalf("Results must list only bindings that produced a result: %v", got)
	}
}

func TestSyncErrorUnwrapListsEachCauseOnce(t *testing.T) {
	stop := errors.New("stop cause")
	other := errors.New("other cause")
	err := &SyncError{Stopped: stop, stoppedAt: 0, Outcomes: []BindingOutcome{
		{Status: BindingFailed, Err: stop}, {Status: BindingFailed, Err: other}, {Status: BindingNotAttempted, Err: stop},
	}}
	if causes := err.Unwrap(); len(causes) != 2 {
		t.Fatalf("causes %v", causes)
	}
	if !errors.Is(err, stop) || !errors.Is(err, other) {
		t.Fatal("every cause must stay reachable")
	}
}

func TestApplySyncUnclosedProbeStopsRemainingBindings(t *testing.T) {
	cause := errors.New("readonly family closure remains unproved")
	marker := &domain.UnclosedClientProbe{Operation: "readonly inventory", Err: cause}
	for _, phase := range []string{"prepare", "apply"} {
		t.Run(phase, func(t *testing.T) {
			failure := fmt.Errorf("binding failed: %w", errors.Join(errors.New("other cause"), marker))
			mutator := &scriptedMutator{}
			if phase == "prepare" {
				mutator.prepareErr = map[string]error{"grok": failure}
			} else {
				mutator.applyErr = map[string]error{"grok": failure}
			}
			outcomes, err := (Coordinator{Mutator: mutator}).ApplySync(context.Background(), bindings("grok", "gemini"), true)
			if fmt.Sprint(statuses(outcomes)) != fmt.Sprint([]BindingStatus{BindingFailed, BindingNotAttempted}) || !domain.IsUnclosedClientProbe(err) || !errors.Is(err, cause) || !errors.Is(outcomes[1].Err, cause) {
				t.Fatalf("unclosed probe did not stop sync with original cause: %+v %v", outcomes, err)
			}
			for _, client := range mutator.applied {
				if client == "gemini" {
					t.Fatal("later client executed after unclosed probe")
				}
			}
			if mutator.current == "gemini" {
				t.Fatal("later client prepared after unclosed probe")
			}
		})
	}
}

func TestApplySyncRawProcessClosureStopsRemainingBindings(t *testing.T) {
	for _, kind := range []string{"domain", "runner"} {
		for _, stage := range []string{"prepare", "apply"} {
			t.Run(kind+"/"+stage, func(t *testing.T) {
				cause := errors.New("containment close failed")
				domainProbe := &domain.UnclosedClientProbe{Operation: "native observation", Err: cause}
				runnerProbe := &legacyports.ProcessClosureError{Cause: cause}
				var probe error = domainProbe
				if kind == "runner" {
					probe = runnerProbe
				}
				mutator := &scriptedMutator{}
				if stage == "prepare" {
					mutator.prepareErr = map[string]error{"codex": fmt.Errorf("prepare native command: %w", probe)}
				} else {
					mutator.applyErr = map[string]error{"codex": fmt.Errorf("apply native command: %w", probe)}
					mutator.results = map[string]installer.Result{"codex": {Outcome: installer.OutcomeIncomplete}}
				}
				outcomes, err := (Coordinator{Mutator: mutator}).ApplySync(context.Background(), bindings("claude", "codex", "gemini"), true)
				if got := statuses(outcomes); fmt.Sprint(got) != fmt.Sprint([]BindingStatus{BindingApplied, BindingFailed, BindingNotAttempted}) {
					t.Fatalf("unsafe continuation: %v", got)
				}
				if outcomes[0].Result == nil || outcomes[0].Result.Outcome != installer.OutcomeCompleted || !outcomes[0].Result.Mutated {
					t.Fatalf("lost completed predecessor: %+v", outcomes[0])
				}
				if kind == "runner" {
					var observed *legacyports.ProcessClosureError
					if !errors.As(err, &observed) || observed != runnerProbe {
						t.Fatalf("lost original runner probe: %v", err)
					}
				} else {
					var observed *domain.UnclosedClientProbe
					if !errors.As(err, &observed) || observed != domainProbe {
						t.Fatalf("lost original domain probe: %v", err)
					}
				}
				if !errors.Is(err, cause) {
					t.Fatalf("lost underlying cause: %v", err)
				}
				for _, client := range mutator.applied {
					if client == "gemini" {
						t.Fatal("acted after unclosed probe")
					}
				}
			})
		}
	}
}
