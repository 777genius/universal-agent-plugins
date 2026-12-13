package agentpluginscli

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/processlock"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environmentapp"
)

type dependencyApplicationResult = environmentapp.Result

// applyPreparedDependencies maps CLI, picker and management preparation to the
// transport-independent application service. The caller owns acceptance.
func applyPreparedDependencies(ctx context.Context, app App, request *dependencySyncRequest, adapter *dependencyInstaller, check func(context.Context) error) (dependencyApplicationResult, error) {
	if err := checkEnterprisePreparedPolicy(ctx, app, request); err != nil {
		return dependencyApplicationResult{}, err
	}
	// The service invokes this same guard before publication and before every
	// binding Prepare/Apply. Retain custom guards such as the Skills context check
	// while avoiding a second invocation inside the concrete installer adapter.
	original := adapter.beforeApply
	guard := enterprisePolicyApplyGuard(ctx, app, request, original)
	adapter.beforeApply = nil
	defer func() { adapter.beforeApply = original }()
	return (environmentapp.Service{
		Readiness: dependencyMutationReadiness{app: app},
		Lock:      dependencyEnvironmentLock{path: app.EnvironmentLockPath},
		Packages:  dependencyPackageMaterializer{app: app},
		Files:     dependencyIntentFiles{},
		Mutator:   adapter,
		Installer: app.Installer,
	}).Apply(ctx, environmentapp.Change{
		Intent: &request.intent,
		Continuation: request.continuation,
		Plan: environment.PreparedSync{EnvironmentID: app.environmentID(),
			ManifestDigest: request.lock.ManifestDigest, Bindings: request.prepared},
		Lock: request.lock, Aliases: request.aliases, RepairOnly: request.repairOnly,
		Recheck: adapter.removalVersionRecheck(check, request.prepared), CheckInputs: guard,
	})
}

type dependencyMutationReadiness struct{ app App }

func (gate dependencyMutationReadiness) RequireMutationReady() error {
	return requireDependencyMutationReady(gate.app)
}

type dependencyPackageMaterializer struct{ app App }

func (materializer dependencyPackageMaterializer) Ensure(ctx context.Context, lock environment.Lock) error {
	return ensureDependencyStore(ctx, materializer.app, lock)
}

type dependencyEnvironmentLock struct{ path string }

func (lock dependencyEnvironmentLock) Acquire(ctx context.Context) (func() error, error) {
	unlock, err := (processlock.Lock{Path: lock.path}).Acquire(ctx)
	return unlock, err
}

type dependencyIntentFiles struct{}

func (dependencyIntentFiles) Read(path string) ([]byte, error) {
	limit, err := dependencyDocumentLimit(path)
	if err != nil {
		return nil, err
	}
	return readDependencyDocument(path, limit)
}
func (dependencyIntentFiles) Write(path string, body []byte) error {
	limit, err := dependencyDocumentLimit(path)
	if err != nil {
		return err
	}
	if int64(len(body)) > limit {
		return fmt.Errorf("%s exceeds %d bytes", filepath.Base(path), limit)
	}
	return publishEnvironmentFile(path, body)
}
