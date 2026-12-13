package agentpluginscli

import "github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"

const managedPolicyRecovery = "agentplugins only reads this policy and never changes it; ask the administrator who manages it, or install for another client"

// doctorManagedPolicyFindings reports the administrator policies detection
// found for each client in the requested scope. A policy that withholds a
// whole component kind degrades the client; one that names entries or could
// not be evaluated is reported without a verdict, because doctor does not
// know which plugin the user is about to install.
func doctorManagedPolicyFindings(detected []domain.DetectedClient, scope domain.InstallScope) []doctorFinding {
	var findings []doctorFinding
	for _, client := range detected {
		for _, policy := range client.ManagedPolicy {
			if !policy.AppliesTo(scope, "") {
				continue
			}
			status, code := "unknown", "managed_policy_not_evaluated"
			if policy.Effect == domain.ManagedPolicyBlocks {
				code = "managed_policy_restricts_client"
				if len(policy.Names) == 0 && !policy.Except {
					status = "degraded"
				}
			}
			findings = append(findings, doctorFinding{
				Status: status, Code: code, Subject: policy.Path, ClientID: string(client.ClientID),
				Message: policy.Message + " (" + policy.Path + ")", RecoveryAction: managedPolicyRecovery,
			})
		}
	}
	return findings
}
