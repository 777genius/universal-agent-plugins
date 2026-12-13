package ports

import (
	"context"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// The interfaces below are optional capabilities of a required port. The use
// case discovers them with a type assertion, the same way the standard library
// discovers io.WriterTo, and falls back to the base contract when a provider
// does not implement one. Declaring them here keeps the contract readable in a
// single place instead of hiding it in unexported use case declarations.

// PhysicalProfileAuthority is explicitly implemented only by opted-in adapters.
// Capture is for a new owner; revalidation never discovers or recaptures a root.
type PhysicalProfileAuthority interface {
	CaptureProfileAuthority(context.Context, domain.DetectedClient) (domain.ProfileAuthority, error)
	RevalidateProfileAuthority(context.Context, domain.ClientID, domain.ProfileAuthority) error
}

// ActivationPreflighter lets an activator reject a request before any client or
// managed file is touched.
type ActivationPreflighter interface {
	PreflightActivation(domain.ActivationRequest) error
}

// InterruptedAttemptConfirmer settles a native attempt whose agentplugins
// process ended without recording the client effect (a killed CLI). The
// request is the exact installed delivery with its recorded ownership. The
// confirmer proves that no client command that could still change the client
// is running and reads the client's own state once, read-only. A certain
// effect is returned only for an exactly recognized state; client
// configuration is never changed.
type InterruptedAttemptConfirmer interface {
	ConfirmsInterruptedAttempt(domain.ClientID, domain.InstallScope) bool
	ConfirmInterruptedAttempt(context.Context, domain.ActivationRequest) (domain.ActivationOutcome, error)
}

// NativeObjectProber is the read-only half of plan-based recovery. A client
// whose interrupted attempts RecoversFromAttemptPlan is settled by the shared
// confirmer from a recorded NativeAttemptPlan, never from identical bytes
// alone. ProbeNativeObject reports what exists at one object's location and
// fails for a kind the client cannot probe exactly.
type NativeObjectProber interface {
	RecoversFromAttemptPlan(domain.ClientID, domain.InstallScope) bool
	ProbeNativeObject(context.Context, domain.ActivationRequest, domain.NativeObjectOwnership) (domain.NativeObjectPresence, error)
}

// NativeAttemptPlans keeps the plan of a bare native attempt next to the state
// file rather than inside it, so a binary that predates plans still reads the
// state. A missing plan is reported as not found, never as an empty plan.
type NativeAttemptPlans interface {
	SaveAttemptPlan(domain.NativeAttemptPlan) error
	LoadAttemptPlan(attemptID string) (domain.NativeAttemptPlan, bool, error)
	DeleteAttemptPlan(attemptID string) error
}

// AutomaticActivationClassifier reports that activation completes without a
// user step, so no manual follow-up action is recorded.
type AutomaticActivationClassifier interface {
	AutomaticallyActivates(domain.ActivationRequest) bool
}

// ActivationVerifierClassifier reports whether an exact client-side verifier
// can observe this plan, which decides if prior activation evidence may be
// retained instead of re-derived.
type ActivationVerifierClassifier interface {
	VerifierAvailable(client domain.DetectedClient, plan domain.DeliveryPlan, backendExecutable string) bool
}

// PreparedMaterializationVerifier classifies a freshly completed VerifyOnly
// observation after the core has proved the complete owned projection. The
// selected adapter predicate is pure; wrappers may revalidate existing profile
// authority around it. No materialization or activation mutation is permitted.
// Success proves materialization, never activation. The caller supplies only
// the current attempt's outcome, not stored guidance.
type PreparedMaterializationVerifier interface {
	// Availability is a pure selected-adapter membership check. It must not
	// inspect profiles/state or borrow a setup-completion capability.
	PreparedMaterializationVerifierAvailable(domain.DetectedClient) bool
	PreparedMaterializationVerified(domain.ActivationRequest, domain.ActivationOutcome) bool
}

// ActivationReadinessInspector observes required native configuration without
// mutating it. An absent capability preserves projection-only completeness.
type ActivationReadinessInspector interface {
	RequiresActivation(context.Context, domain.DetectedClient, domain.DeliveryPlan) (bool, error)
}

// ManagedStdioPreflighter resolves a declared stdio helper against the managed
// runtime before the plan promises to deliver it.
type ManagedStdioPreflighter interface {
	PreflightManagedStdio(command string) error
}

// DataPathPreflighter reports the effective plugin data path for a component
// and whether it is available on this host.
type DataPathPreflighter interface {
	PreflightDataPath(path string) (string, bool, error)
}

// PluginDataAwareStager stages a package that also owns a plugin data
// directory, so staging and data provisioning commit as one unit.
type PluginDataAwareStager interface {
	StageWithPluginData(context.Context, domain.PackageEnvelope, domain.DeliveryPlan, string, domain.CompatibilityHints, string) (domain.StagedDelivery, error)
}

// CommandSkillVerifier compares the command skills of an installed tree with
// what the current rules render for plan, without writing anything. A tree
// that differs fails with domain.ErrProjectionRefreshRequired.
type CommandSkillVerifier interface {
	VerifyCommandSkills(ctx context.Context, root string, envelope domain.PackageEnvelope, plan domain.DeliveryPlan) error
}

// ActiveNativeProjector computes native delivery from a digest-verified active
// package. It must not write to the package or inspect external client state.
type ActiveNativeProjector interface {
	ProjectActiveNative(context.Context, domain.PackageEnvelope, domain.DeliveryPlan, string, string) ([]domain.NativeObjectOwnership, error)
}
