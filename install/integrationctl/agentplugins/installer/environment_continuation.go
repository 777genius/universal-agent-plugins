package installer

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"sync"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/packagedigest"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/processlock"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/statev2"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/transaction"
)

// ContinuationRequest identifies a single existing UAP installation at an
// exact acquired pin. Targets is the complete accepted portable assignment,
// including all existing bindings. No arbitrary state or native paths enter
// this boundary.
type ContinuationRequest struct {
	EnvironmentID, Alias, SourceKey, InstallationID string
	Targets                                         []string
	PackageRoot                                     string
	Acquired                                        domain.AcquiredSnapshot
	Assessment                                      *Assessment
	GitPinned, ArchivePinned                        *bool
}

// ContinuationDisposition is the installer boundary's existing durable state decision.
type ContinuationDisposition = domain.StateDecisionDisposition

// ContinuationDesired identifies the confirmed new ownership state.
const ContinuationDesired = domain.StateDecisionDesired

// PreparedContinuation owns an inert metadata decision and a sealed package.
// It never exposes the projected engine or a raw state store to its caller.
type PreparedContinuation struct {
	mu                sync.Mutex
	engine, projected *Engine
	request           ContinuationRequest
	before, desired   domain.StateFileV2
	snapshot          domain.PackageSnapshot
	envelope          domain.PackageEnvelope
	policyFingerprint string
	closed            bool
}

// PrepareContinuation proves the complete current installation before
// constructing a read-only prospective owner view. It does not publish intent,
// record ownership, execute clients, or change native configuration.
func (e *Engine) PrepareContinuation(ctx context.Context, req ContinuationRequest) (_ *PreparedContinuation, err error) {
	if ctx == nil || req.EnvironmentID == "" || req.Alias == "" || req.SourceKey == "" || req.InstallationID == "" || len(req.Targets) == 0 {
		return nil, ErrInvalidRequest
	}
	if req.Assessment == nil && e.cfg.Assess == nil {
		return nil, fmt.Errorf("%w: a remote continuation requires a digest-bound assessment", ErrAssessmentRejected)
	}
	request := clonePrepareRequest(Request{PackageRoot: req.PackageRoot, AcquiredSnapshot: &req.Acquired, Assessment: req.Assessment,
		GitPinned: req.GitPinned, ArchivePinned: req.ArchivePinned,
		EnvironmentAuthority: &domain.EnvironmentAuthority{SourceKey: req.SourceKey}})
	req.Acquired, req.Assessment = *request.AcquiredSnapshot, request.Assessment
	req.GitPinned, req.ArchivePinned = request.GitPinned, request.ArchivePinned
	req.Targets = append([]string(nil), req.Targets...)
	sort.Strings(req.Targets)
	if err := e.validatePackageRoots(request); err != nil {
		return nil, err
	}
	before, err := e.continuationState(ctx)
	if err != nil {
		return nil, err
	}
	// Do not create a persistent installer directory just to refuse a proof.
	// The snapshot builder owns a private, disposable directory in either root.
	tempRoot := e.cfg.TempRoot
	if _, err := os.Stat(tempRoot); os.IsNotExist(err) {
		tempRoot = os.TempDir()
	} else if err != nil {
		return nil, err
	}
	snapshot, err := snapshotRequestPackage(ctx, tempRoot, request)
	if err != nil {
		return nil, err
	}
	p := &PreparedContinuation{engine: e, request: req, before: before, snapshot: snapshot}
	defer func() {
		if err != nil {
			err = errors.Join(err, p.Close())
		}
	}()
	if err := p.loadPackage(ctx); err != nil {
		return nil, err
	}
	if err := p.prepareState(ctx); err != nil {
		return nil, err
	}
	return p, nil
}

func (p *PreparedContinuation) loadPackage(ctx context.Context) error {
	if err := p.engine.assessSnapshot(ctx, p.snapshot, p.request.Assessment); err != nil {
		return err
	}
	ldr, err := newLoader()
	if err != nil {
		return err
	}
	p.envelope, err = ldr.Load(ctx, domain.LoadInput{SnapshotRoot: p.snapshot.Root, TreeDigest: p.snapshot.TreeDigest,
		ExecutableFiles: p.snapshot.ExecutableFiles, Source: p.snapshot.Source})
	if err != nil {
		return err
	}
	if p.envelope.LoaderKind != domain.LoaderKindAgentPlugins || p.envelope.FormatID != domain.FormatIDAgentPluginsV1 ||
		p.envelope.Source.Skill != nil || p.envelope.Source.WebSkill != nil || p.envelope.Source.StableSourceKey != "" {
		return fmt.Errorf("%w: continuation requires a standard remote package", ErrInvalidRequest)
	}
	p.policyFingerprint, err = p.checkPolicy(ctx)
	return err
}

func (p *PreparedContinuation) prepareState(ctx context.Context) error {
	installation, err := p.existingInstallation(p.before)
	if err != nil {
		return err
	}
	if err := p.verifyBindings(ctx, installation); err != nil {
		return err
	}
	live, err := p.engine.continuationState(ctx)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(live, p.before) {
		return ErrPlanChanged
	}
	p.desired, err = p.ownerState(installation)
	if err != nil {
		return err
	}
	projected := *p.engine
	projected.cfg.TempRoot = filepath.Dir(p.snapshot.Root)
	// This directory is owned by the sealed snapshot, not the project namespace.
	// Like WithTemporaryRoot, permit only this disposable preparation root.
	projected.cfg.temporaryRoot = true
	projected.store = projectedPinStore{state: p.desired}
	projected.persistObservations = false
	p.projected = &projected
	return nil
}

func (e *Engine) continuationState(ctx context.Context) (domain.StateFileV2, error) {
	if err := ctx.Err(); err != nil {
		return domain.StateFileV2{}, err
	}
	if guard, ok := e.store.(interface{ RequireMutationReady() error }); ok {
		if err := guard.RequireMutationReady(); err != nil {
			return domain.StateFileV2{}, err
		}
	}
	view, err := e.observe()
	if err != nil {
		return domain.StateFileV2{}, err
	}
	if view.Recovery.Required {
		return domain.StateFileV2{}, ErrRecoveryRequired
	}
	state, err := e.store.Load()
	if err != nil {
		return state, err
	}
	digest, err := recoveryStateDigest(state)
	if err != nil {
		return state, err
	}
	if digest != view.Recovery.StateDigest {
		return state, ErrPlanChanged
	}
	return state, e.prevalidatePhysical(ctx)
}

func (p *PreparedContinuation) checkPolicy(ctx context.Context) (string, error) {
	if p.engine.cfg.InstallationPolicy == nil {
		return "", nil
	}
	targets := make([]domain.ClientID, 0, len(p.request.Targets))
	for _, target := range p.request.Targets {
		targets = append(targets, domain.ClientID(target))
	}
	return p.engine.cfg.InstallationPolicy.Check(ctx, domain.InstallPolicyRequest{
		Source: p.envelope.Source, Envelope: &p.envelope, OriginMode: p.snapshot.OriginMode,
		Scope: p.engine.scope(), Targets: targets, GitPinned: p.request.GitPinned, ArchivePinned: p.request.ArchivePinned,
	})
}

// PreviewInspection and PreviewPrepare retain the existing planner and receipt
// guards over the prospective state. A returned operation belongs only to the
// unexported projected engine; the live Engine.Apply rejects it.
func (p *PreparedContinuation) PreviewInspection(ctx context.Context) (Inspection, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed || p.projected == nil {
		return Inspection{}, ErrInvalidHandle
	}
	return p.projected.Inspect(ctx)
}

func (p *PreparedContinuation) PreviewPrepare(ctx context.Context, req Request) (*PreparedOperation, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed || p.projected == nil {
		return nil, ErrInvalidHandle
	}
	return p.projected.Prepare(ctx, req)
}

// PreviewInstallAfterUpdate keeps both prepared operations on the same
// read-only engine when an existing selected target needs ordinary completion.
func (p *PreparedContinuation) PreviewInstallAfterUpdate(ctx context.Context, req Request, update *PreparedOperation) (*PreparedOperation, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed || p.projected == nil {
		return nil, ErrInvalidHandle
	}
	return p.projected.PreviewInstallAfterUpdate(ctx, req, update)
}

func (p *PreparedContinuation) VerifyPreviewProjection(ctx context.Context, prepared *PreparedOperation) (bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed || p.projected == nil {
		return false, ErrInvalidHandle
	}
	return p.projected.VerifyPreparedProjection(ctx, prepared)
}

// Recheck runs the same read-only proof before reviewing projected actions.
func (p *PreparedContinuation) Recheck(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed || p.projected == nil {
		return ErrInvalidHandle
	}
	return p.recheckForCommit(ctx, func() error { return nil })
}

// RetainsBinding identifies only a binding in the sealed, proven installation.
func (p *PreparedContinuation) RetainsBinding(installationID, bindingID string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed || installationID != p.request.InstallationID {
		return false
	}
	item, ok := findInstall(p.before, installationID)
	if !ok {
		return false
	}
	_, ok = item.Clients[bindingID]
	return ok
}

func (p *PreparedContinuation) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closed = true
	if err := packagedigest.Remove(p.snapshot); err != nil {
		return err
	}
	p.snapshot = domain.PackageSnapshot{}
	return nil
}

// ApplyContinuation writes only environment receipts using the existing
// durable state decision. The host holds its existing environment lock and
// supplies the published-intent guard. No native recovery is performed here.
func (e *Engine) ApplyContinuation(ctx context.Context, p *PreparedContinuation, decision Decision, checkInputs func() error) (domain.StateDecisionDisposition, error) {
	if p == nil || p.engine != e || ctx == nil || checkInputs == nil {
		return domain.StateDecisionUnknown, ErrInvalidHandle
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed || p.projected == nil {
		return domain.StateDecisionUnknown, ErrInvalidHandle
	}
	if !decision.Confirmed {
		return domain.StateDecisionOld, ErrCancelled
	}
	unlock, err := (processlock.Lock{Path: e.cfg.LockFile}).Acquire(ctx)
	if err != nil {
		return domain.StateDecisionUnknown, err
	}
	defer func() { _ = unlock() }()
	if err := p.recheckForCommit(ctx, checkInputs); err != nil {
		// No state write was attempted. Report the old decision only if it
		// is still authoritative under the mutation lock.
		live, stateErr := e.continuationState(ctx)
		if stateErr == nil && reflect.DeepEqual(live, p.before) {
			return domain.StateDecisionOld, err
		}
		return domain.StateDecisionUnknown, fmt.Errorf("ownership commit not attempted: %w", err)
	}
	return e.lifecycle(nil, BindingFacts{}, nil).Kernel.PersistStateDecisionWithDisposition(p.before, p.desired)
}

func (p *PreparedContinuation) recheckForCommit(ctx context.Context, checkInputs func() error) error {
	live, err := p.engine.continuationState(ctx)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(live, p.before) {
		return ErrPlanChanged
	}
	installation, err := p.existingInstallation(live)
	if err != nil {
		return err
	}
	fingerprint, err := p.checkPolicy(ctx)
	if err != nil {
		return err
	}
	if fingerprint != p.policyFingerprint {
		return domain.ErrInstallPolicyChanged
	}
	if err := checkInputs(); err != nil {
		return err
	}
	final, err := p.engine.continuationState(ctx)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(final, p.before) {
		return ErrPlanChanged
	}
	// Callbacks may observe mutable external config. Prove it again after
	// those callbacks and as close as possible to the state decision.
	if err := p.verifyBindings(ctx, installation); err != nil {
		return err
	}
	// The native proof may take long enough for a non-cooperating editor to
	// change the published manifest or lock. Re-run the host guard after that
	// proof, then re-read state immediately before the durable decision.
	if err := checkInputs(); err != nil {
		return err
	}
	final, err = p.engine.continuationState(ctx)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(final, p.before) {
		return ErrPlanChanged
	}
	return ctx.Err()
}

func (p *PreparedContinuation) ownerState(installation domain.Installation) (domain.StateFileV2, error) {
	desired, err := (projectedPinStore{state: p.before}).Load()
	if err != nil {
		return desired, err
	}
	keys := make([]string, 0, len(installation.Clients))
	for key := range installation.Clients {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		binding := installation.Clients[key]
		authority := &domain.EnvironmentAuthority{EnvironmentID: p.request.EnvironmentID, Alias: p.request.Alias,
			ClientID: binding.ClientID, SourceKey: p.request.SourceKey, ExpectedAction: "install"}
		if err := transaction.UpsertEnvironmentReceipt(&desired, authority, installation.InstallationID,
			key, p.request.SourceKey, installation.Source.TreeDigest, binding.ProfileAuthority, transaction.ReceiptPhaseCommitted); err != nil {
			return desired, err
		}
	}
	return desired, statev2.Validate(desired)
}
