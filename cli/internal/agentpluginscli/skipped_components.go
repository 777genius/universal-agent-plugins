package agentpluginscli

import (
	"fmt"
	"io"

	"github.com/777genius/plugin-kit-ai/cli/internal/agentpluginscli/prompt"
	"github.com/777genius/plugin-kit-ai/cli/internal/terminaltheme"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// An install that omits a component must say so, with the cause the planner
// recorded: a missing local runtime is not a client limitation.
func skippedComponentLine(component domain.ComponentDecision, client domain.ClientID, detail string) string {
	reason := detail
	if reason == "" {
		switch component.Reason {
		case "", "component_not_supported_by_client":
			reason = "not supported by " + string(client)
		case "declared_sse_not_supported_by_client":
			reason = "declared SSE transport is not supported by " + string(client)
		case "stdio_runtime_unavailable":
			reason = "its command or working directory is not available on this machine"
		default:
			reason = component.Reason
		}
	}
	return prompt.SafeText(fmt.Sprintf("  Skipped %s %s for %s: %s", component.Kind, component.Name, client, reason))
}

func skippedComponentLines(plan domain.DeliveryPlan) []string {
	details := map[string]string{}
	for _, diagnostic := range plan.Diagnostics {
		if diagnostic.Boundary == domain.BoundaryMCPServer {
			details[diagnostic.Item+"\x00"+diagnostic.Code] = diagnostic.Message
		}
	}
	lines := []string{}
	for _, component := range plan.Components {
		if component.Support != domain.SupportUnsupported {
			continue
		}
		detail := ""
		if component.Kind == domain.ComponentMCPServer {
			detail = details[component.Name+"\x00"+component.Reason]
		}
		lines = append(lines, skippedComponentLine(component, plan.ClientID, detail))
	}
	return lines
}

func renderSkippedComponents(writer io.Writer, plan domain.DeliveryPlan) error {
	for _, line := range skippedComponentLines(plan) {
		if _, err := fmt.Fprintln(writer, line); err != nil {
			return err
		}
	}
	return nil
}

// renderBatchNotices closes a batch summary: omitted components, then targets
// that still need attention.
func renderBatchNotices(writer io.Writer, result addMultiResult, attention []addTargetResult, theme terminaltheme.Theme) error {
	for _, target := range result.Targets {
		if target.failure != nil {
			continue
		}
		if err := renderSkippedComponents(writer, target.Output.Result.Plan); err != nil {
			return err
		}
	}
	return renderBatchAttention(writer, attention, theme, result.DryRun)
}
