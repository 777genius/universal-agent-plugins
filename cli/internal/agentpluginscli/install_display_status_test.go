package agentpluginscli

import (
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/usecase"
)

func TestInstallationDisplayEvidence(t *testing.T) {
	for _, tc := range []struct {
		name         string
		activation   domain.ActivationState
		verification domain.VerificationState
		auth         domain.AuthenticationState
		attested     bool
		want         string
	}{
		{"confirmed without auth check", domain.ActivationActive, domain.VerificationInstalled, domain.AuthenticationNotChecked, false, "installed"},
		{"confirmed with sign-in pending", domain.ActivationActive, domain.VerificationInstalled, domain.AuthenticationPending, false, "installed"},
		{"codex prepared", domain.ActivationPrepared, domain.VerificationInstalled, domain.AuthenticationNotChecked, false, "prepared"},
		{"kiro prepared", domain.ActivationPrepared, domain.VerificationPackageValid, domain.AuthenticationNotChecked, false, "prepared"},
		{"unobserved attestation", domain.ActivationActive, domain.VerificationInstalled, domain.AuthenticationNotChecked, true, "prepared"},
		{"fully attested activation", domain.ActivationActive, domain.VerificationInstalled, domain.AuthenticationNotRequired, true, "user-attested"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := installer.ClientResult{Materialization: string(domain.MaterializationMaterialized), Activation: string(tc.activation), Verification: string(tc.verification), Authentication: string(tc.auth), ActivationAttested: tc.attested}
			item := SkillsBatchItem{Status: string(installer.OutcomeCompleted), Client: c}
			if got := skillsItemDisplayPresentation(item); got != tc.want {
				t.Fatalf("display = %q, want %q", got, tc.want)
			}
			if tc.auth == domain.AuthenticationNotChecked && fullyInstalled(domain.ActivationOutcome{Activation: tc.activation, Verification: tc.verification, Authentication: tc.auth}) {
				t.Fatal("display must not relax readiness")
			}
		})
	}
	failed := SkillsBatchItem{Status: string(installer.OutcomeCompleted), Client: installer.ClientResult{GroupPhase: string(usecase.GroupTargetExternalFailed)}}
	if got := skillsItemDisplayPresentation(failed); got != "failed" {
		t.Fatalf("failed display = %q", got)
	}
}

func TestBatchDisplayKeepsDeferredAndFailuresDistinct(t *testing.T) {
	cases := []struct {
		name   string
		target addTargetResult
		want   batchPresentationKind
	}{
		{"deferred without files", addTargetResult{Status: "action_required"}, batchPresentationSetupRequired},
		{"failure", addTargetResult{Output: addResultData{Result: usecase.AddResult{GroupPhase: usecase.GroupTargetExternalFailed}}}, batchPresentationFailed},
		{"prepared", addTargetResult{Output: addResultData{Result: usecase.AddResult{GroupPhase: usecase.GroupTargetExternalCompleted, Activation: domain.ActivationOutcome{Activation: domain.ActivationPrepared, Verification: domain.VerificationInstalled, Authentication: domain.AuthenticationNotChecked}}}}, batchPresentationKind("Prepared")},
		{"confirmed even when auth pending", addTargetResult{Output: addResultData{Result: usecase.AddResult{GroupPhase: usecase.GroupTargetExternalCompleted, Activation: domain.ActivationOutcome{Activation: domain.ActivationActive, Verification: domain.VerificationInstalled, Authentication: domain.AuthenticationPending}}}}, batchPresentationInstalled},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := batchDisplayPresentation(tc.target); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
