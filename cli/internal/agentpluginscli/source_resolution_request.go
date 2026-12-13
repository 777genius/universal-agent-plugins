package agentpluginscli

import "github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"

type packageResolutionRequest struct {
	StandardOnly           bool
	Targets                []domain.ClientID
	Operation              domain.DirectoryOperation
	Recorded               *domain.RecordedDirectoryRelease
	Clients                map[domain.ClientID]domain.DetectedClient
	RetainRecorded         bool
	RetainSavedLive        bool
	Selector               string
	RequestedSelector      string
	DirectBinding          *domain.SourceBinding
	DesiredReleaseSequence uint64
}
