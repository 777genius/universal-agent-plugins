package agentpluginscli

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/cli/internal/agentpluginscli/prompt"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

func TestForeignNativeIdentityNeedsDecisionBeforeRetry(t *testing.T) {
	cause := fmt.Errorf("private native diagnostic: %w", &domain.TypedError{Text: "native identity is unmanaged", Kind: domain.ErrForeignNativeIdentity})
	for _, failure := range []*installFailure{
		describeBindingFailure(environment.BindingOutcome{Status: environment.BindingFailed, Err: cause}),
		describeSyncFailure(cause),
	} {
		if failure.Kind != failureForeignTarget || failure.Retryable || !strings.Contains(failure.Summary, "already exists") || !strings.Contains(failure.Summary, "not owned") {
			t.Fatalf("foreign native identity became a generic or retryable failure: %+v", failure)
		}
		if !strings.Contains(failure.Next, "Inspect") || !strings.Contains(failure.Next, "Keep using it") || !strings.Contains(failure.Next, "owning client or installer") || strings.Contains(failure.Summary+failure.Next, "private native diagnostic") || !strings.Contains(failure.Detail, "private native diagnostic") {
			t.Fatalf("lost safe decision guidance or private detail: %+v", failure)
		}
	}
	skipped := describeBindingFailure(environment.BindingOutcome{Status: environment.BindingNotAttempted, Err: cause})
	if skipped.Kind != failureSkipped || skipped.Retryable || !strings.Contains(skipped.Summary, "Not attempted") {
		t.Fatalf("skipped peer inherited a native collision or useless retry: %+v", skipped)
	}
	ordinary := describeSyncFailure(installer.ErrForeignSkillDestination)
	if ordinary.Kind != failureForeignTarget || !ordinary.Retryable || strings.Contains(ordinary.Summary, "native entry") {
		t.Fatalf("unrelated foreign-file retry policy changed: %+v", ordinary)
	}
	urgent := describeSyncFailure(errors.Join(cause, installer.ErrRecoveryRequired))
	if urgent.Kind != failureRecovery || strings.Contains(urgent.Summary, "native entry") {
		t.Fatalf("native conflict hid recovery: %+v", urgent)
	}

	reports := reportByAgent([]agentItem{failedItem("playwright", "gemini", cause), {Alias: "playwright", ClientID: "opencode", Status: "completed"}})
	assertForeignNativeHasNoAutomaticRetry(t, cause, reports)
}

func assertForeignNativeHasNoAutomaticRetry(t *testing.T, cause error, reports []agentReport) {
	t.Helper()
	if len(retryableAgents(reports)) != 0 || retryTargetHint(reports) != "" {
		t.Fatalf("unchanged foreign entry was offered for retry: %+v", reports)
	}
	for _, route := range []string{"add", "converge"} {
		t.Run(route, func(t *testing.T) {
			asked, reruns := 0, 0
			app := App{Terminal: true, Prompter: fakePrompter{
				confirmFn: func() (prompt.ConfirmationResult, error) {
					asked++
					return prompt.ConfirmationResult{Accepted: true}, nil
				},
				selectFn: func(prompt.TargetSelectionRequest) (prompt.TargetSelectionResult, error) {
					asked++
					return prompt.TargetSelectionResult{IDs: []domain.ClientID{domain.ClientGemini}}, nil
				},
			}}
			cmd, _, _ := retryTestCommand(t)
			opts := &options{format: "human", installResult: &installOutcome{Agents: reports}}
			var got error
			if route == "add" {
				got = retryFailedAgents(cmd, app, opts, cause, func(string, []string) error { reruns++; return nil })
			} else {
				got = retryConverge(cmd, app, opts, cause, func() error { reruns++; return nil })
			}
			if !errors.Is(got, cause) || asked != 0 || reruns != 0 {
				t.Fatalf("foreign entry prompted or reran without a decision: asked=%d reruns=%d err=%v", asked, reruns, got)
			}
		})
	}
}
