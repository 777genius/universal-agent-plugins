package agentpluginscli

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/usecase"
)

type installResultBrokenWriter struct{ err error }

func (w installResultBrokenWriter) Write([]byte) (int, error) { return 0, w.err }

func TestHumanInstallOutcomeRetainsWriteError(t *testing.T) {
	cause := errors.New("fixture output unavailable")
	for _, auth := range []domain.AuthenticationState{domain.AuthenticationNotChecked, domain.AuthenticationPending, domain.AuthenticationNotRequired} {
		result := usecase.AddResult{Mutated: true, Activation: domain.ActivationOutcome{
			Activation: domain.ActivationActive, Verification: domain.VerificationInstalled, Authentication: auth,
		}}
		if err := renderHumanAddOutcome(installResultBrokenWriter{cause}, result); !errors.Is(err, cause) {
			t.Fatalf("authentication %s lost output error: %v", auth, err)
		}
	}
}

func TestHumanUnchangedAttestationDoesNotClaimObservation(t *testing.T) {
	result := usecase.AddResult{NoChange: true, Activation: domain.ActivationOutcome{
		Activation: domain.ActivationActive, Verification: domain.VerificationInstalled,
		Authentication: domain.AuthenticationNotRequired, ActivationAttested: true,
	}}
	var out bytes.Buffer
	if err := renderHumanAddOutcome(&out, result); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "user-attested") || !strings.Contains(out.String(), "No changes made") ||
		strings.Contains(out.String(), "verification is complete") {
		t.Fatalf("attested result claimed observed verification: %s", out.String())
	}
}

func TestDependencyProgressWriteErrorKeepsFinalSummary(t *testing.T) {
	cause := errors.New("fixture output unavailable")
	var out bytes.Buffer
	board := newGroupProgressBoard(&out, []domain.DetectedClient{{ClientID: domain.ClientCodex}})
	progress := &dependencyProgress{skillsProgressBoard: &skillsProgressBoard{board: board}}
	writer := dependencyProgressWriter{installResultBrokenWriter{cause}, progress}
	if _, err := writer.Write([]byte("diagnostic")); !errors.Is(err, cause) {
		t.Fatalf("output error lost: %v", err)
	}
	if !board.outputFailed {
		t.Fatal("failed progress write could suppress the final summary")
	}
}

func TestHumanInstallOutputDistinguishesRegistrationEvidence(t *testing.T) {
	for _, auth := range []domain.AuthenticationState{domain.AuthenticationNotChecked, domain.AuthenticationPending} {
		t.Run(string(auth), func(t *testing.T) {
			result := usecase.AddResult{Mutated: true, Activation: domain.ActivationOutcome{
				Activation: domain.ActivationActive, Verification: domain.VerificationPackageValid, Authentication: auth,
			}}
			var out bytes.Buffer
			if err := renderAddResult(&out, "human", domain.PackageEnvelope{}, result, false); err != nil {
				t.Fatal(err)
			}
			body := out.String()
			if !strings.Contains(body, "Package prepared") || !strings.Contains(body, "client registration is not confirmed") ||
				strings.Contains(body, "activation verified") || strings.Contains(body, "activation completed") ||
				strings.Contains(body, "Installed:") {
				t.Fatalf("unconfirmed registration displayed as observed: %s", body)
			}
			result.Mutated, result.NoChange = false, true
			result.Activation.Verification = domain.VerificationInstalled
			out.Reset()
			if err := renderAddResult(&out, "human", domain.PackageEnvelope{}, result, false); err != nil {
				t.Fatal(err)
			}
			body = out.String()
			if !strings.Contains(body, "Installed: client registration confirmed.") || !strings.Contains(body, "No changes made.") {
				t.Fatalf("unchanged registration lost its evidence or no-change status: %s", body)
			}
		})
	}
}
