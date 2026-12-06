package agentpluginscli

import (
	"errors"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

const reasonAmpSettingsRelocated = "Amp settings are relocated; Skills require HOME/.config/amp. Unset AMP_SETTINGS_FILE and unset XDG_CONFIG_HOME or set it to HOME/.config, then retry."

// detectionFailureReason exposes only a closed, installer-owned explanation.
// Provider errors and environment values remain private, including wrapped text.
func detectionFailureReason(client domain.DetectedClient, fallback string) string {
	if client.ClientID == domain.ClientAmp && errors.Is(client.DetectionError, domain.ErrClientSettingsRelocated) {
		return reasonAmpSettingsRelocated
	}
	return fallback
}
