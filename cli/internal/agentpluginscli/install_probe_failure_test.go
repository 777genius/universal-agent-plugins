package agentpluginscli

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
)

func TestIsolatedProbeTimeoutExplainsAgentCheck(t *testing.T) {
	cause := &domain.IsolatedProbeTimeout{Operation: "codex plugin list --json", Budget: time.Minute, Elapsed: time.Minute, Err: context.DeadlineExceeded}
	failed := describeBindingFailure(environment.BindingOutcome{Status: environment.BindingFailed, Err: cause})
	if failed.Kind != failureTimeout || !failed.Retryable || failed.Summary != "The agent's verification check timed out." {
		t.Fatalf("scoped probe lost its actual explanation or existing code: %+v", failed)
	}
	if !strings.Contains(failed.Next, "retry this agent") || strings.Contains(failed.Next, "network") || !strings.Contains(failed.Detail, cause.Operation) {
		t.Fatalf("scoped probe guessed a network cause or lost technical detail: %+v", failed)
	}
	skipped := describeBindingFailure(environment.BindingOutcome{Status: environment.BindingNotAttempted, Err: cause})
	if skipped.Kind != failureSkipped || strings.Contains(skipped.Summary, "verification check") {
		t.Fatalf("unattempted peer borrowed the failing agent's probe: %+v", skipped)
	}
	ordinary := describeSyncFailure(context.DeadlineExceeded)
	if ordinary.Summary == failed.Summary || ordinary.Kind != failureTimeout {
		t.Fatalf("unclassified deadline was relabeled as a proven agent check: %+v", ordinary)
	}
}
