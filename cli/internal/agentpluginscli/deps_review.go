package agentpluginscli

import (
	"slices"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

func (adapter *dependencyInstaller) recordDependencyReview(action dependencyAction, plan installer.Plan) {
	recordSavedAddPlan(adapter.opts, action, plan)
	if adapter.previewWarnings != nil {
		for _, warning := range plan.Delivery.Warnings {
			switch warning {
			case catalogSchemaOnlyWarning, catalogNotTestedWarning, catalogRuntimeNotTestedWarning:
				continue
			}
			message := reviewWarningText(warning)
			if !slices.Contains(*adapter.previewWarnings, message) {
				*adapter.previewWarnings = append(*adapter.previewWarnings, message)
			}
		}
	}
	opts := adapter.opts
	if opts.dependencyComponents == nil {
		opts.dependencyComponents = map[string][]domain.ComponentDecision{}
	}
	components := make([]domain.ComponentDecision, 0, len(plan.Delivery.Components))
	for _, component := range plan.Delivery.Components {
		components = append(components, domain.ComponentDecision{Kind: domain.ComponentKind(component.Kind), Name: component.Name, Support: domain.SupportLevel(component.Support), Reason: component.Reason, Source: component.Source, SourceName: component.SourceName, Detail: component.Detail})
	}
	opts.dependencyComponents[action.Alias+"\x00"+action.ClientID] = components
}
