package agentpluginscli

import (
	"fmt"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/usecase"
)

func unresolvedNativeAttemptFinding(app App, installation domain.Installation, binding domain.ClientBinding) doctorFinding {
	confirmation := app.Lifecycle.InterruptedAttemptConfirmation(installation.InstallationID, binding)
	if confirmation == usecase.AttemptPlanMissing {
		return scopedFinding("degraded", "native_attempt_unresolved", installation, binding.ClientID,
			fmt.Sprintf("an interrupted client change (native attempt %s) was not confirmed and has no usable recorded plan; add, update, repair and remove refuse this target", binding.NativeActivationAttempt),
			"this attempt is an interrupted removal, was started by an older agentplugins, or was killed before its plan was saved, so agentplugins will not settle it by guessing; compare the client's own skills and MCP servers with this target, then keep state-v2.json for manual recovery")
	}
	if confirmation == usecase.AttemptConfirmable {
		command := fmt.Sprintf("%s --target %s%s", installation.InstallationID, publicCLITargetName(domain.ClientID(binding.ClientID)), doctorScopeFlag(binding))
		return scopedFinding("degraded", "native_attempt_unresolved", installation, binding.ClientID,
			fmt.Sprintf("an interrupted client change (native attempt %s) was not confirmed; add and update refuse this target until repair or remove confirms it", binding.NativeActivationAttempt),
			fmt.Sprintf("run `agentplugins repair %s --yes` to confirm the change from the client's current state and finish the installation, or `agentplugins remove %s --yes` to finish a removal; --dry-run instead of --yes previews the check, which refuses while a client command of the interrupted run is still running", command, command))
	}
	return scopedFinding("degraded", "native_attempt_unresolved", installation, binding.ClientID,
		fmt.Sprintf("an interrupted client change (native attempt %s) was not confirmed; add, update, repair and remove refuse this target", binding.NativeActivationAttempt),
		"make sure no client command from the interrupted run is still running, then compare the client's own plugin list with this target; agentplugins cannot confirm this attempt automatically, so keep state-v2.json for manual recovery")
}
