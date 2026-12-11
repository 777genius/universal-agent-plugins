package agentpluginscli

import (
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

const reasonAmpSettingsRelocated = "Amp settings are relocated; Skills require HOME/.config/amp. Unset AMP_SETTINGS_FILE and unset XDG_CONFIG_HOME or set it to HOME/.config, then retry."

// detectionFailureReason renders only a closed, adapter-selected explanation.
// Provider errors and environment values remain private, including wrapped text.
func (app App) detectionFailureReason(client domain.DetectedClient, fallback string) string {
	if client.DetectionError == nil {
		return fallback
	}
	advisor, ok := clients.As[clients.DetectionFailureAdvisor](app.ClientRegistry, client.ClientID)
	if !ok {
		return fallback
	}
	switch advisor.DetectionFailureAdvice(client.DetectionError) {
	case clients.DetectionAdviceAmpSettingsRelocated:
		return reasonAmpSettingsRelocated
	default:
		return fallback
	}
}
