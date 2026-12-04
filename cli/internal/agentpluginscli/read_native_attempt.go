package agentpluginscli

import (
	"fmt"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/usecase"
)

func unresolvedNativeAttemptFinding(app App, installation domain.Installation, binding domain.ClientBinding) doctorFinding {
	command := fmt.Sprintf("%s --target %s%s", installation.InstallationID, publicCLITargetName(domain.ClientID(binding.ClientID)), doctorScopeFlag(binding))
	switch app.Lifecycle.InterruptedAttemptConfirmation(installation.InstallationID, binding) {
	case usecase.AttemptPlanMissing:
		return scopedFinding("degraded", "native_attempt_unresolved", installation, binding.ClientID,
			fmt.Sprintf("an interrupted client change (native attempt %s) was not confirmed and has no usable recorded plan; add, update, repair and remove refuse this target", binding.NativeActivationAttempt),
			fmt.Sprintf("this attempt is %s, so agentplugins will not settle it by guessing; compare the client's own skills and MCP servers with this target, then keep state-v2.json for manual recovery", domain.NativeAttemptPlanMissingCauses))
	case usecase.AttemptPlanRecorded:
		// A plan is recorded only by an install, update or repair, so there is
		// no interrupted removal to finish here.
		return scopedFinding("degraded", "native_attempt_unresolved", installation, binding.ClientID,
			fmt.Sprintf("an interrupted install, update or repair (native attempt %s) was not confirmed; add and update refuse this target until repair or remove confirms it", binding.NativeActivationAttempt),
			fmt.Sprintf("run `agentplugins repair %s --yes` to settle the change from its recorded plan and the client's files and finish the installation; --dry-run instead of --yes previews the check. If repair refuses an object, it says why: move aside or delete a copy that existed before the run or was edited (keep anything you need), or remove the installation that already owns it, then run the repair again", command))
	case usecase.AttemptConfirmable:
		return scopedFinding("degraded", "native_attempt_unresolved", installation, binding.ClientID,
			fmt.Sprintf("an interrupted client change (native attempt %s) was not confirmed; add and update refuse this target until repair or remove confirms it", binding.NativeActivationAttempt),
			fmt.Sprintf("run `agentplugins repair %s --yes` to confirm the change from the client's current state and finish the installation, or `agentplugins remove %s --yes` to finish a removal; --dry-run instead of --yes previews the check, which refuses while a client command of the interrupted run is still running", command, command))
	}
	return scopedFinding("degraded", "native_attempt_unresolved", installation, binding.ClientID,
		fmt.Sprintf("an interrupted client change (native attempt %s) was not confirmed; add, update, repair and remove refuse this target", binding.NativeActivationAttempt),
		"make sure no client command from the interrupted run is still running, then compare the client's own plugin list with this target; agentplugins cannot confirm this attempt automatically, so keep state-v2.json for manual recovery")
}
