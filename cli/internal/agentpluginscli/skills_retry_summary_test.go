package agentpluginscli

import (
	"bytes"
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/cli/internal/agentpluginscli/prompt"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

// Real loopback HTTPS acquisition and installer recovery use the maintained
// native protocol fixtures. Only the selected retry's committed-binding handoff
// is controlled for failure cases; no synthetic native results are supplied.
func TestSkillsRetrySummaryRetainsOutstandingAgents(t *testing.T) {
	for _, scenario := range []string{"subset succeeds", "all recover", "retry fails then declined", "retry fails then canceled"} {
		t.Run(scenario, func(t *testing.T) {
			_, journey, source, _ := managementMutableWebsite(t)
			failRetry := strings.HasPrefix(scenario, "retry fails")
			armed, handoffs := false, 0
			clients, err := journey.cli.app.Detector.Detect(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			fixture, _ := newDependencyHarness(t, "", clients, installer.Config{Runner: journey.runner,
				OnCommittedBinding: func(context.Context, installer.BindingFacts) error {
					if armed && failRetry {
						handoffs++
						return installer.ErrTargetFactsUnavailable
					}
					return nil
				},
			})
			fixture.app.SourceAcquirer = journey.cli.app.SourceAcquirer
			journey.cli = fixture
			plan, err := journey.cli.app.PrepareSkills(t.Context(), SkillsBatchRequest{
				Selections: []SkillsSelection{{Website: source, Name: "pdf", Alias: "pdf"}}, TargetIDs: []string{"codex", "claude"},
			})
			if err != nil {
				t.Fatal(err)
			}
			defer plan.Close()
			// Simulate both clients disappearing after review. SDK admission and
			// apply stay intact; the retry obtains fresh detection authority.
			for _, id := range []domain.ClientID{domain.ClientCodex, domain.ClientClaude} {
				broken := plan.request.detected[id]
				broken.Status = domain.DetectionNotDetected
				plan.request.detected[id] = broken
			}
			cmd, out, errOut := retryTestCommand(t)
			app := withInstallLogDir(journey.cli.app)
			selections, reviewConsents, failureConfirmations := 0, 0, 0
			app.Prompter = fakePrompter{
				selectFn: func(request prompt.TargetSelectionRequest) (prompt.TargetSelectionResult, error) {
					selections++
					if len(request.Choices) != 2 {
						t.Fatalf("expected both original failures: %+v", request)
					}
					out.Reset() // Keep the later attempt visible for independent assertions.
					armed = true
					ids := []domain.ClientID{domain.ClientCodex}
					if scenario == "all recover" {
						ids = request.DefaultIDs
					}
					return prompt.TargetSelectionResult{IDs: ids}, nil
				},
				confirmFn: func() (prompt.ConfirmationResult, error) {
					if handoffs == 0 {
						reviewConsents++
						return prompt.ConfirmationResult{Accepted: true}, nil
					}
					failureConfirmations++
					if scenario == "retry fails then canceled" {
						return prompt.ConfirmationResult{}, prompt.ErrPromptCanceled
					}
					return prompt.ConfirmationResult{Accepted: !failRetry}, nil
				},
			}
			app.Terminal, app.ErrorOutput = true, errOut
			err = applySkillsWithRecovery(cmd, app, &options{format: "human", scope: "user", plain: true}, plan, true)
			if selections != 1 {
				t.Fatalf("unexpected retries: %d %v", selections, err)
			}
			text := out.String()
			if scenario == "all recover" {
				if err != nil || !strings.Contains(text, "Skills installation succeeded\n") || !strings.Contains(text, skillsReadyMessage) || strings.Contains(text, "Still need attention:") {
					t.Fatalf("complete recovery lost established success: %v\n%s", err, text)
				}
				savedJourneyBinding(t, journey.state(t), "claude")
			} else {
				if err == nil || !strings.Contains(text, "Still need attention:") || !strings.Contains(text, "Claude Code") || strings.Contains(text, "Skills installation succeeded\n") || strings.Contains(text, skillsReadyMessage) {
					t.Fatalf("latest attempt hid earlier unresolved Claude: %v\n%s", err, text)
				}
				for _, installation := range journey.state(t).Installations {
					for _, binding := range installation.Clients {
						if binding.ClientID == "claude" {
							t.Fatal("unselected Claude was unexpectedly installed")
						}
					}
				}
			}
			if failRetry {
				if reviewConsents != 1 || failureConfirmations != 1 || handoffs != 1 || !errors.Is(err, installer.ErrTargetFactsUnavailable) || !strings.Contains(text, "OpenAI Codex") {
					t.Fatalf("failed retry did not reach review, handoff and decline/cancel: reviews=%d failure prompts=%d handoffs=%d err=%v\n%s", reviewConsents, failureConfirmations, handoffs, err, text)
				}
			} else {
				savedJourneyBinding(t, journey.state(t), "codex")
				if scenario == "subset succeeds" && (!strings.Contains(err.Error(), "Claude Code still need attention") || !strings.Contains(text, "Installation verified for the selected retry agents.") || !strings.Contains(text, "pdf — installed")) {
					t.Fatalf("subset readiness became whole-operation success or was lost: %v\n%s", err, text)
				}
			}
		})
	}
}

func TestSkillsOutstandingContextPreservesNativeResultAndMachineOutput(t *testing.T) {
	result := SkillsBatchResult{Status: "succeeded", Items: []SkillsBatchItem{{Alias: "pdf", ClientID: "codex", Status: "completed", Client: completedSkillClient()}}}
	before := result
	before.Items = append([]SkillsBatchItem(nil), result.Items...)
	cmd, output, _ := retryTestCommand(t)
	opts := &options{format: "json", scope: "user"}
	if err := renderSkillsResult(cmd, opts, result, ""); err != nil {
		t.Fatal(err)
	}
	control := append([]byte(nil), output.Bytes()...)
	output.Reset()
	if err := renderSkillsResult(cmd, opts, result, "", "Claude Code"); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(control, output.Bytes()) || !reflect.DeepEqual(before, result) {
		t.Fatal("human context changed native facts or public machine bytes", output.String())
	}
	opts.format = "human"
	output.Reset()
	if err := renderSkillsResult(cmd, opts, result, "", "Claude Code"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "Still need attention: Claude Code") || !reflect.DeepEqual(before, result) {
		t.Fatal("human summary lost outstanding context or rewrote native result", output.String())
	}
	cmd.SetOut(alwaysErrorWriter{})
	if err := renderSkillsResult(cmd, opts, result, "", "Claude Code"); err == nil {
		t.Fatal("human retry rendering swallowed output failure")
	}
}
