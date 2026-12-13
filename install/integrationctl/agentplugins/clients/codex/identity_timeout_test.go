package codex

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	legacyports "github.com/777genius/plugin-kit-ai/install/integrationctl/ports"
)

type timedOutRegistryRunner struct {
	cleanupComplete bool
	cancel          context.CancelFunc
	err             error
}

func (runner timedOutRegistryRunner) Run(ctx context.Context, _ legacyports.Command) (legacyports.CommandResult, error) {
	if runner.cancel != nil {
		runner.cancel()
	}
	<-ctx.Done()
	if runner.err != nil {
		return legacyports.CommandResult{CleanupComplete: runner.cleanupComplete}, runner.err
	}
	return legacyports.CommandResult{CleanupComplete: runner.cleanupComplete}, ctx.Err()
}

func TestCodexRegistryDeadlinePreservesCleanupEvidence(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, closed := range []bool{false, true} {
		name := "unclosed"
		if closed {
			name = "closed"
		}
		t.Run(name, func(t *testing.T) {
			root := tempRoot(t)
			ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
			defer cancel()
			finding, err := New().InspectNativeRegistry(ctx, clients.Env{Runner: timedOutRegistryRunner{cleanupComplete: closed}},
				domain.DetectedClient{ConfigRoot: root}, domain.DeliveryPlan{
					NativeRegistryRoot: root, NativeRegistryExecutable: executable, DeclaredName: "demo",
				}, nil)
			if finding != clients.RegistryIndeterminate || !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("finding=%v err=%v", finding, err)
			}
			if domain.IsUnclosedClientProbe(err) == closed {
				t.Fatalf("cleanup complete=%v must survive expired query context: %v", closed, err)
			}
			if domain.IsIsolatedProbeTimeout(err) != closed {
				t.Fatalf("only confirmed cleanup can isolate a timeout: cleanup=%v err=%v", closed, err)
			}
			if closed {
				var timeout *domain.IsolatedProbeTimeout
				if !errors.As(err, &timeout) || timeout.Operation != "codex plugin list --json" || timeout.Budget <= 0 || timeout.Elapsed < timeout.Budget {
					t.Fatalf("missing bounded command diagnostic: %v", err)
				}
			}
		})
	}
}

func TestCodexRegistryCancellationIsNotIsolatedTimeout(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	root := tempRoot(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_, err = New().InspectNativeRegistry(ctx, clients.Env{Runner: timedOutRegistryRunner{cleanupComplete: true, cancel: cancel}},
		domain.DetectedClient{ConfigRoot: root}, domain.DeliveryPlan{
			NativeRegistryRoot: root, NativeRegistryExecutable: executable, DeclaredName: "demo",
		}, nil)
	if !errors.Is(err, context.Canceled) || domain.IsIsolatedProbeTimeout(err) {
		t.Fatalf("caller cancellation must remain cancellation: %v", err)
	}
}

func TestCodexRegistryDeadlineDoesNotHideDifferentRunnerFailure(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cause := errors.New("runner inspection failed")
	for name, failure := range map[string]error{
		"different failure": cause,
		"joined deadline":   errors.Join(context.DeadlineExceeded, cause),
		"wrapped join":      fmt.Errorf("runner: %w", errors.Join(context.DeadlineExceeded, cause)),
	} {
		t.Run(name, func(t *testing.T) {
			root := tempRoot(t)
			ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
			defer cancel()
			_, err := New().InspectNativeRegistry(ctx, clients.Env{Runner: timedOutRegistryRunner{cleanupComplete: true, err: failure}},
				domain.DetectedClient{ConfigRoot: root}, domain.DeliveryPlan{
					NativeRegistryRoot: root, NativeRegistryExecutable: executable, DeclaredName: "demo",
				}, nil)
			if !errors.Is(err, cause) || !errors.Is(err, context.DeadlineExceeded) || domain.IsIsolatedProbeTimeout(err) {
				t.Fatalf("adjacent runner failure must remain nonisolated: %v", err)
			}
		})
	}
}

func TestPureRegistryDeadline(t *testing.T) {
	for name, failure := range map[string]error{
		"deadline":          context.DeadlineExceeded,
		"wrapped":           fmt.Errorf("runner: %w", context.DeadlineExceeded),
		"single cause join": errors.Join(context.DeadlineExceeded),
	} {
		t.Run(name, func(t *testing.T) {
			if !pureRegistryDeadline(failure) {
				t.Fatalf("pure deadline rejected: %v", failure)
			}
		})
	}
}
