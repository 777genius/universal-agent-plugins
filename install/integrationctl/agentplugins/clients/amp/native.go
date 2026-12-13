package amp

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
	reloadAction = "start a new Amp thread, or reload MCP and Skills in a running one, to load the installed Skills and MCP servers"
	// Amp reads the nearest .amp/settings.json from the working directory up
	// to the Git root, and only the working directory outside a Git repository.
	projectAction = "project MCP servers are written to .amp/settings.json in the selected project; " +
		"Amp reads it when it runs in that project (outside a Git repository, only from that directory itself)"
	// Amp lists a new workspace server as "awaiting approval" and records the
	// approval, bound to the entry's hash, in the user settings. It stays with
	// the user, and every changed entry asks again.
	projectMCPApprovalAction = "approve the project MCP servers in Amp: run `amp mcp approve <name>` " +
		"in the project, or accept them when Amp asks"
)

// settings is the shared Skills and settings.json body of the adapter. Amp
// reads settings.json or settings.jsonc, Project Skills only from directories
// other clients own here, and ignores a stdio cwd.
var settings = shared.SettingsClient{
	Client: domain.ClientAmp, Name: "Amp", Tag: "amp", ConfigDir: configDirName,
	Codec: nativeconfig.CodecAmp, Spelling: rootSpelling,
	UserSkillKind: userSkillKind, UserMCPKind: userMCPKind, ProjectSkillKind: projectSkillKind, ProjectMCPKind: projectMCPKind,
	ReadsJSONC: true, StdioViaLauncher: true,
	ReloadAction: reloadAction, ProjectAction: projectAction, ProjectApprovalAction: projectMCPApprovalAction,
}

// Project writes the selected servers into the staged mcp.json with stdio
// entries bound to the managed launcher and the future package and data
// roots, then records the exact native objects activation will own. It writes
// nothing outside the staging tree.
func (adapter *Adapter) Project(ctx context.Context, in clients.ProjectionInput) ([]domain.NativeObjectOwnership, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := shared.DeliverManagedStdio(in.DeliverLauncher(), in.StagingPath, in.Envelope, in.Plan); err != nil {
		return nil, err
	}
	if err := shared.ProjectMCPServers(shared.MCPProjection{
		Root: in.StagingPath, Envelope: in.Envelope, Names: shared.SupportedMCPNames(in.Plan),
		Dialect: shared.MCPDialectKiro, PluginRoot: in.Plan.ActivePath, DataPath: in.PluginDataPath,
	}); err != nil {
		return nil, err
	}
	if err := bindStagedStdio(in); err != nil {
		return nil, err
	}
	return adapter.NativeObjects(ctx, in.StagingPath, in.Envelope, in.Plan)
}
