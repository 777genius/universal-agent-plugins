package agentpluginscli

import (
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

func TestDiscoveryAllowsClientsTheFeedCannotName(t *testing.T) {
	listed := []string{"codex", "cursor"}
	for client, want := range map[domain.ClientID]bool{
		"codex": true, "claude": true, "gemini": true, "opencode": true, "kiro": false,
	} {
		if got := discoveryAllows(listed, client); got != want {
			t.Errorf("discoveryAllows(%s) = %v, want %v", client, got, want)
		}
	}
	if discoveryAllows(nil, "claude") {
		t.Error("a package without portable components must stay closed")
	}
}
