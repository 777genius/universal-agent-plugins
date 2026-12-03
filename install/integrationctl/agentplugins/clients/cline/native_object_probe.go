package cline

import (
	"context"
	"fmt"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

var _ clients.NativeObjectProbe = (*Adapter)(nil)

// ProbesNativeObjects covers the user profile: activation there writes only
// managed skill directories and MCP settings entries, and runs no Cline
// command. Project activation keeps manual recovery.
func (*Adapter) ProbesNativeObjects(scope domain.InstallScope) bool {
	return scope == domain.ScopeUser
}

// ProbeNativeObject reads one Cline skill or MCP object exactly as
// verification does.
func (*Adapter) ProbeNativeObject(ctx context.Context, env clients.Env, request domain.ActivationRequest, object domain.NativeObjectOwnership) (domain.NativeObjectPresence, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if clineProjectSelected(request.Plan) {
		return "", fmt.Errorf("cline native objects are probed in user scope only")
	}
	if err := validateClineObject(request.Client.ConfigRoot, object); err != nil {
		return "", err
	}
	switch object.Kind {
	case ClineSkillObjectKind:
		return shared.ProbeSkillDirectory(object)
	case ClineMCPObjectKind:
		if err := env.NativeConfig.RequireFileIO(); err != nil {
			return "", err
		}
		receipt := clineReceipt(object)
		return shared.ProbeMCPEntry(env.NativeConfig, nativeconfig.Paths{JSON: object.Path}, &receipt)
	default:
		return "", fmt.Errorf("cline cannot probe native object kind %q", object.Kind)
	}
}
