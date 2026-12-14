package agentpluginscli

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/usecase"
)

func TestGroupProgressKeepsOpenCodeNamespaceNotice(t *testing.T) {
	for _, auth := range []domain.AuthenticationState{domain.AuthenticationNotRequired, domain.AuthenticationPending} {
		t.Run(string(auth), func(t *testing.T) {
			result := usecase.AddResult{
				GroupPhase: usecase.GroupTargetExternalCompleted,
				Plan: domain.DeliveryPlan{ClientID: domain.ClientOpenCode, Diagnostics: []domain.Diagnostic{
					{Severity: domain.SeverityInfo, Code: openCodeNamespaceNotice, Message: "project and live tools were not checked"},
				}},
				Activation: domain.ActivationOutcome{Activation: domain.ActivationActive, Verification: domain.VerificationInstalled, Authentication: auth},
			}
			batch := addMultiResult{Succeeded: 1, Targets: []addTargetResult{
				{Target: "opencode", Status: string(usecase.GroupTargetExternalCompleted), Output: addResultData{Result: result}},
			}}
			var output bytes.Buffer
			cmd := &cobra.Command{}
			cmd.SetOut(&output)
			if err := renderAddMultiResult(cmd, &options{format: "human", groupProgressShown: true}, batch, domain.PackageEnvelope{}); err != nil {
				t.Fatal(err)
			}
			got := output.String()
			if strings.Count(got, openCodeNamespaceNotice) != 1 || !strings.Contains(got, "project and live tools were not checked") || strings.Contains(got, "Client  Result") {
				t.Fatalf("progress suppressed or duplicated diagnostic: %q", got)
			}
		})
	}
}

type progressFrameWriter struct {
	output bytes.Buffer
	fail   bool
}

func (w *progressFrameWriter) Write(p []byte) (int, error) {
	if w.fail {
		return 0, io.ErrShortWrite
	}
	return w.output.Write(p)
}

func TestGroupProgressRetriesPlainRowsAfterFrameFailure(t *testing.T) {
	writer := &progressFrameWriter{}
	board := newGroupProgressBoard(writer, []domain.DetectedClient{{ClientID: domain.ClientCodex, DisplayName: "OpenAI Codex"}})
	writer.fail = true
	board.observe(usecase.GroupProgressEvent{ClientID: domain.ClientCodex, Phase: usecase.GroupProgressPreparing})
	if !board.outputFailed || strings.Contains(writer.output.String(), "● preparing") {
		t.Fatal("failed frame was incorrectly recorded as displayed")
	}
	writer.fail = false
	board.redrawLocked()
	if !strings.Contains(writer.output.String(), "● preparing") || !board.outputFailed {
		t.Fatalf("failed frame was not restored, or final summary fallback lost: %q", writer.output.String())
	}
}
