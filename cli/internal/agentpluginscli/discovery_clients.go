package agentpluginscli

import (
	"slices"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// The signed Discovery schema can name only these clients, and released CLIs
// reject any other value, so the publisher cannot list the rest.
var discoveryVocabulary = []domain.ClientID{"codex", "cursor", "copilot", "vscode", "kiro"}

// discoveryAllows treats a portable record as open to clients the feed cannot
// name; the planner then decides which components each of them receives.
func discoveryAllows(listed []string, client domain.ClientID) bool {
	if slices.Contains(listed, string(client)) {
		return true
	}
	return len(listed) > 0 && !slices.Contains(discoveryVocabulary, client)
}
