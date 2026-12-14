package agentpluginscli

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
)

func TestClientNameConflictExplainsHowToProceedWithoutAutomaticRetry(t *testing.T) {
	failure := describeBindingFailure(environment.BindingOutcome{Status: environment.BindingFailed, Err: errors.Join(domain.ErrClientPluginNameConflict, errors.New("private details"))})
	if failure == nil || failure.Kind != failureClientNameConflict || failure.Retryable || !strings.Contains(failure.Summary, "already uses this name") || !strings.Contains(failure.Next, "Keep using it") || strings.Contains(failure.Summary+failure.Next, "private details") {
		t.Fatalf("unexpected public explanation: %+v", failure)
	}
}

func TestKiroPreflightFailureExplainsWhyRetryIsNotAutomatic(t *testing.T) {
	failure := describeBindingFailure(environment.BindingOutcome{Status: environment.BindingFailed, Err: domain.ErrKiroVerificationUnavailable})
	if failure == nil || failure.Kind != failureKiroVerification || failure.Retryable || !strings.Contains(failure.Summary, "installation did not complete") || !strings.Contains(failure.Next, "Kiro") {
		t.Fatalf("unexpected explanation: %+v", failure)
	}
}

func TestVerificationTimeoutExplainsWhichStepTimedOut(t *testing.T) {
	err := errors.Join(context.DeadlineExceeded, domain.ErrClientVerificationTimeout)
	failure := describeBindingFailure(environment.BindingOutcome{Status: environment.BindingFailed, Err: err})
	if failure == nil || failure.Kind != failureTimeout || !failure.Retryable || !strings.Contains(failure.Summary, "verification check timed out") {
		t.Fatalf("unexpected explanation: %+v", failure)
	}
}
