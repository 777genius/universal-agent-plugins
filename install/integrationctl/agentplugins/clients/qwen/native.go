package qwen

import (
	"context"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

const (
	// reloadAction is both the plan notice and the completed-activation step,
	// so an installation reports it once.
	reloadAction  = "restart Qwen Code, or run /mcp in a running session, to load the installed Skills and MCP servers"
	projectAction = "project Skills and MCP settings are written to .qwen in the selected project; " +
		"Qwen Code loads workspace settings only for trusted folders when folder trust is enabled"
	// Qwen Code 0.29.3 lists a new project MCP server as "Pending approval"
	// and stores the decision in its own home. Approval stays with the user.
	projectMCPApprovalAction = "approve the project MCP servers in Qwen Code: run `qwen mcp approve <name>` " +
		"in the project, or accept them in the next interactive session"
)

// settings is the shared Skills and settings.json body of the adapter.
var settings = shared.SettingsClient{
	Client: domain.ClientQwen, Name: "Qwen Code", Tag: "qwen code", ConfigDir: configDirName,
	Codec: nativeconfig.CodecQwen, Spelling: profileSpelling,
	UserSkillKind: userSkillKind, UserMCPKind: userMCPKind, ProjectSkillKind: projectSkillKind, ProjectMCPKind: projectMCPKind,
	ProjectSkills: true, ReloadAction: reloadAction, ProjectAction: projectAction, ProjectApprovalAction: projectMCPApprovalAction,
}

// Project binds the selected stdio servers to the future package and data
// roots in the staged mcp.json, then records the exact native objects that
// activation will own. It writes nothing outside the staging tree.
func (adapter *Adapter) Project(ctx context.Context, in clients.ProjectionInput) ([]domain.NativeObjectOwnership, error) {
	if err := shared.ProjectMCPServers(shared.MCPProjection{
		Root: in.StagingPath, Envelope: in.Envelope, Names: shared.SupportedMCPNames(in.Plan),
		Dialect: shared.MCPDialectKiro, PluginRoot: in.Plan.ActivePath, DataPath: in.PluginDataPath,
	}); err != nil {
		return nil, err
	}
	return adapter.NativeObjects(ctx, in.StagingPath, in.Envelope, in.Plan)
}
