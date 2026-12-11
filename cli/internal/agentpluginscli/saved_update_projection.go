package agentpluginscli

import (
	"github.com/spf13/cobra"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

// Saved pins can be current while their native materialization uses obsolete
// installer rules. Only explicit update reviews those intact owned projections.
func reviewedSavedUpdateProjections(cmd *cobra.Command, app App, view installer.Inspection, actions []dependencyAction) []dependencyAction {
	if cmd.Name() != "update" {
		return actions
	}
	for i, action := range actions {
		if action.Action != environment.ActionUnchanged || action.Authority == nil || action.Authority.ReceiptID == "" {
			continue
		}
		observer, ok := clients.As[clients.NativeProjectionRefreshObserver](app.ClientRegistry, domain.ClientID(action.ClientID))
		if !ok {
			continue
		}
		binding, ok := verifiedSavedUpdateBinding(view, action)
		if !ok || !observer.RequiresProjectionRefresh(domain.InstallScope(binding.Scope), binding.TargetPath) {
			continue
		}
		action.Action, action.Reason = environment.ActionUpdate, "installed native projection requires refresh"
		authority := *action.Authority
		authority.ExpectedAction = string(environment.ActionUpdate)
		action.Authority = &authority
		actions[i] = action
	}
	return actions
}

func verifiedSavedUpdateBinding(view installer.Inspection, action dependencyAction) (installer.InspectedBinding, bool) {
	for _, installation := range view.Installations {
		if installation.InstallationID != action.InstallationID {
			continue
		}
		for _, binding := range installation.Bindings {
			if binding.BindingID == action.BindingID && binding.ClientID == action.ClientID {
				return binding, binding.ProjectionStatus == "" && binding.ProjectionDigest != ""
			}
		}
	}
	return installer.InspectedBinding{}, false
}
