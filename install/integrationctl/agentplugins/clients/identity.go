package clients

import (
	"context"
	"time"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// RegistryFinding is what an identity inspection concluded about a native
// client registry. Indeterminate is not a failure: it means the observation
// could not be trusted, and the caller must not turn it into evidence of
// absence.
type RegistryFinding uint8

const (
	// RegistryClear means no competing package claims this identity.
	RegistryClear RegistryFinding = iota
	// RegistryExpected means the identity is claimed by the managed package.
	RegistryExpected
	// RegistryCollision means a foreign package already claims the identity.
	RegistryCollision
	// RegistryIndeterminate means the registry could not be observed.
	RegistryIndeterminate
)

// RegistryInspector reads the client's own registry to decide whether the
// managed package identity is free, already ours, or taken.
type RegistryInspector interface {
	InspectNativeRegistry(ctx context.Context, env Env, client domain.DetectedClient, plan domain.DeliveryPlan, managed *domain.ClientBinding) (RegistryFinding, error)
	// UsesNativeRegistryExecutable reports whether the inspection runs the
	// client executable. Only those clients count as having attempted a native
	// observation when the executable is missing.
	UsesNativeRegistryExecutable() bool
}

// RecordedRegistryInspector proves the exact recorded native registration
// without launching a client or inspecting unrelated registry entries.
// It is narrower than collision discovery and is used for metadata-only
// continuation of an already owned package.
type RecordedRegistryInspector interface {
	InspectRecordedRegistry(context.Context, domain.DetectedClient, domain.DeliveryPlan, domain.ClientBinding) (RegistryFinding, error)
}

// RecordedComponentVerifier checks every recorded, owned native component
// without writing or launching a client. Collision inspection deliberately
// remains tolerant of absent components for ordinary repair.
type RecordedComponentVerifier interface {
	VerifyRecordedComponents(context.Context, domain.DetectedClient, domain.DeliveryPlan, domain.ClientBinding) error
}

// RecordedProfileResolver reconstructs an existing prepared package's exact
// profile from its recorded artifact locator, without ambient detection.
// Implementations must reject native registrations or unproven layouts.
type RecordedProfileResolver interface {
	RecordedProfileRoot(domain.ClientBinding) (string, error)
}

// PreparedRegistryInspector overrides how the prepared package directory is
// inspected. Without it the generic default shared.InspectUnqualifiedPluginRoot
// applies.
type PreparedRegistryInspector interface {
	InspectPreparedRegistry(plan domain.DeliveryPlan, name string, owned bool) (RegistryFinding, error)
}

// SelectionLayout says where the managed MCP selection document lives inside a
// delivered package and whether its servers sit under an "mcpServers" member.
type SelectionLayout struct {
	File   string
	Nested bool
	// ServersMemberOptional marks a selection document that declares its
	// "mcpServers" member only when servers were selected: a projected plugin
	// manifest. For those, a verified document without the member is a proven
	// empty selection. Dedicated selection documents keep failing closed on a
	// missing member, because unrecognizable shape is never evidence.
	ServersMemberOptional bool
}

// DefaultSelectionLayout is the managed MCP selection document every client
// uses unless it implements SelectionReader.
var DefaultSelectionLayout = SelectionLayout{File: "mcp.json", Nested: true}

// SelectionReader overrides the managed MCP selection layout. Without it the
// generic default is DefaultSelectionLayout.
type SelectionReader interface {
	ManagedMCPSelection() SelectionLayout
}

// ScopedSelectionReader chooses the managed selection layout for an explicit
// installation scope. It does not infer scope from artifact or native files.
// Adapters without this policy retain their existing SelectionReader layout.
type ScopedSelectionReader interface {
	ManagedMCPSelectionForScope(domain.InstallScope) (SelectionLayout, error)
}

// ArtifactSelectionReader recognizes an owned projection format inside a
// digest-verified artifact. The caller verifies the digest before and after
// reading selection; adapters must refuse unrecognized or contradictory formats.
type ArtifactSelectionReader interface {
	ManagedMCPSelectionForArtifact(domain.InstallScope, string) (SelectionLayout, error)
}

// NativeDiscoveryPolicy supplies an adapter's bounded CLI registry budget.
// The observer's explicit timeout remains authoritative when supplied.
type NativeDiscoveryPolicy interface {
	NativeDiscoveryTimeout() time.Duration
}
