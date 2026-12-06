package amp

import (
	"errors"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

var _ clients.DetectionFailureAdvisor = (*Adapter)(nil)

func (*Adapter) DetectionFailureAdvice(err error) clients.DetectionAdvice {
	if errors.Is(err, domain.ErrClientSettingsRelocated) {
		return clients.DetectionAdviceAmpSettingsRelocated
	}
	return clients.DetectionAdviceNone
}
