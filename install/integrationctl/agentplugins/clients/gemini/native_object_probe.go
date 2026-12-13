package gemini

import (
	"context"
	"fmt"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

var _ clients.NativeObjectProbe = (*Adapter)(nil)

// ProbesNativeObjects covers the user profile: activation there writes only
// managed skill directories and settings.json MCP entries, and runs no Gemini
// CLI command. Project activation also observes trust and effective settings,
// so it stays with manual recovery.
func (*Adapter) ProbesNativeObjects(scope domain.InstallScope) bool {
	return scope == domain.ScopeUser
}

// ProbeNativeObject reads one Gemini skill or MCP object under the selected
// profile, exactly as verification does.
func (*Adapter) ProbeNativeObject(ctx context.Context, env clients.Env, request domain.ActivationRequest, object domain.NativeObjectOwnership) (domain.NativeObjectPresence, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if request.Plan.Scope != domain.ScopeUser {
		return "", fmt.Errorf("gemini native objects are probed in user scope only")
	}
	root, err := geminiPlanRoot(request.Client, request.Plan)
	if err != nil {
		return "", err
	}
	if err := validateGeminiObject(root, object); err != nil {
		return "", err
	}
	switch object.Kind {
	case GeminiSkillObjectKind:
		return shared.ProbeSkillDirectory(object)
	case GeminiMCPObjectKind:
		if err := env.NativeConfig.RequireFileIO(); err != nil {
			return "", err
		}
		return shared.ProbeMCPEntry(env.NativeConfig, GeminiConfigPaths(root), GeminiReceipt(object))
	default:
		return "", fmt.Errorf("gemini cannot probe native object kind %q", object.Kind)
	}
}
