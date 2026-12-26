package agentpluginscli

import (
	"context"
	"io"
	"strings"

	"github.com/777genius/plugin-kit-ai/cli/internal/agentpluginscli/management"
	"github.com/777genius/plugin-kit-ai/cli/internal/agentpluginscli/prompt"
	"github.com/777genius/plugin-kit-ai/cli/internal/terminaltheme"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/directoryv1"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/discoveryv1"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/enterprisepolicy"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/statemigration"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/ports"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/transaction"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/usecase"
)

type DirectoryClient interface {
	Load(context.Context, uint64) (directoryv1.VerifiedBundle, error)
}

type DiscoveryClient interface {
	Load(context.Context, uint64) (discoveryv1.VerifiedBundle, error)
}

type SecurityIndex interface {
	Lookup(context.Context, domain.SecuritySubject) (*domain.SecurityAssessment, error)
}

type SourceAcquirer interface {
	AcquireLocal(context.Context, string) (domain.PackageSnapshot, error)
	DiscoverGitHubPackages(context.Context, string, string) ([]string, error)
	AcquireGitHub(context.Context, string, string, string) (domain.PackageSnapshot, error)
	AcquireGitHubVerified(context.Context, string, string, string, string) (domain.PackageSnapshot, error)
}

type App struct {
	InstallationPolicy ports.InstallationPolicy
	PolicyFiles        *enterprisepolicy.Files
	// Explicit selected-client startup is distinct from install/activation.
	SessionEnv         clients.Env
	StartNativeSession func(context.Context, clients.SessionPlan, []string) error
	ManagementFactory  func(management.Startup) (App, error)
	// ForScope composes an isolated runtime after command flags select its context.
	ForScope           func(domain.InstallScope, string) (App, error) `json:"-"`
	Scope              domain.InstallScope                            `json:"-"`
	ProjectRoot        string                                         `json:"-"`
	chatGPTPreparation bool
	chatGPTAppID       string
	Prompter           prompt.Prompter
	PromptFactory      func(io.Reader, io.Writer, io.Writer, bool, bool) (prompt.Prompter, io.Writer, error)
	reviewOutput       io.Writer

	dependencySnapshots *dependencySnapshotCache
	continuationPreview *installer.PreparedContinuation

	// InstallLogDir receives technical install logs. It is always a per-user
	// location: a project root belongs to the repository and never holds logs.
	InstallLogDir string

	Version              string
	UserHome             string
	ManagedRoot          string
	DependenciesRoot     string
	EnvironmentStoreRoot string
	EnvironmentLockPath  string
	StateStore           transaction.StateStore
	Detector             ports.ClientDetector
	// ClientRegistry is the set of client adapters this binary knows about. The
	// composition root decides it; CLI commands receive the already-built planner
	// and never reconstruct one.
	ClientRegistry             *clients.Registry
	Planner                    ports.DeliveryPlanner
	Targets                    ports.DeliveryTargetResolver
	DirectoryClient            DirectoryClient
	DirectoryClientForDryRun   func(string) (DirectoryClient, error)
	CommitDirectoryPreview     func(DirectoryClient) error
	DiscoveryClient            DiscoveryClient
	SourceAcquirer             SourceAcquirer
	PackageLoader              ports.PackageLoader
	NativePackageLoader        ports.PackageLoader
	SecurityIndex              SecurityIndex
	SecurityEvaluator          ports.PackageSecurityEvaluator
	SecurityEvaluatorForDryRun func(string) ports.PackageSecurityEvaluator
	SourceAcquirerForDryRun    func(string) SourceAcquirer
	// Installer is the public facade used by the qualified explicit local
	// package path. Other CLI acquisition and lifecycle paths remain on the
	// existing service until their contracts are qualified separately.
	Installer       *installer.Engine
	Lifecycle       usecase.Service
	StateMigrator   *statemigration.Migrator
	LegacyLifecycle ports.LegacyLifecycle
	LegacyStateLock ports.MutationLock
	Input           io.Reader
	Output          io.Writer
	ErrorOutput     io.Writer
	Terminal        bool
}

type options struct {
	installSelection     *installSelection
	dependencyComponents map[string][]domain.ComponentDecision
	dependencySkipsShown map[string]bool
	dependencyReviews    map[string]savedDependencyReview
	environmentOutput    map[string]any
	noSave               bool
	alias                string
	environmentReason    string
	chatGPTAppID         string
	installIntents       map[domain.ClientID]domain.InstallIntent
	color                terminaltheme.Policy
	target               string
	targetInput          string
	projectRoot          string
	scope                string
	dryRun               bool
	yes                  bool
	confirmPluginEnable  bool
	scopeInferred        bool
	format               string
	plain                bool
	externalUninstalled  bool
	purgeData            bool
	acceptSecurityRisk   bool
	securityDetails      bool
	dependencyPolicyFile string
	// installResult is the last apply's per-agent outcome; retryAttempt counts
	// interactive retries of the same command.
	installResult *installOutcome
	retryAttempt  int
	// Successful declared repairs join the final JSON result of this attempt.
	declaredRepairs *declaredRepairPresentation
	// unresolved names agents from earlier attempts that still need attention.
	unresolved []string
	// firstTreeDigest is the package digest of the first attempt; a retry must
	// install exactly that package or ask for a new review.
	firstTreeDigest string
	// finishedInterrupted records that this command completed an earlier
	// run's interrupted transaction before planning its own change.
	finishedInterrupted bool
	// The interactive progress board already displays per-client outcomes.
	dependencyProgressShown bool
	groupProgressShown      bool
}

func (app App) input() io.Reader {
	if app.Input != nil {
		return app.Input
	}
	return strings.NewReader("")
}

func (app App) output() io.Writer {
	if app.Output != nil {
		return app.Output
	}
	return io.Discard
}

func (app App) errorOutput() io.Writer {
	if app.ErrorOutput != nil {
		return app.ErrorOutput
	}
	return io.Discard
}
