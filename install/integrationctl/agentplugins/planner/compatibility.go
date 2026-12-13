package planner

import (
	"errors"
	"sort"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// ErrUnknownCompatibilityClient is deliberately independent of the supplied
// target text, which may contain secrets or an arbitrarily large string.
var ErrUnknownCompatibilityClient = errors.New("unknown compatibility client")

// ComponentCompatibility describes static adapter support, never activation.
// Index is one-based within Kind, ordered by Source (authored components
// first) and then by the input's component map keys (including invalid
// inventory entries). Names are intentionally not returned: even malformed
// component keys and diagnostic items can contain secrets/paths.
type ComponentCompatibility struct {
	Kind        domain.ComponentKind `json:"kind"`
	Index       int                  `json:"index"`
	Source      string               `json:"source,omitempty"`
	Support     domain.SupportLevel  `json:"support"`
	Limitations []string             `json:"limitations,omitempty"`
}

// ClientCompatibility separates registry metadata from conservative decisions
// about this envelope. Capabilities are an independent copy of the registry;
// its generic extension support does not establish any namespace's semantics.
// Limitations are fixed codes, never raw diagnostics or configuration data.
type ClientCompatibility struct {
	ClientID     domain.ClientID           `json:"client_id"`
	Capabilities domain.ClientCapabilities `json:"capabilities"`
	Components   []ComponentCompatibility  `json:"components"`
	Limitations  []string                  `json:"limitations"`
}

// Compatibility evaluates explicitly requested clients without host discovery,
// I/O, lifecycle planning, or catalog/trust evaluation. Duplicate targets are
// collapsed and results sorted by ClientID; an empty list returns an empty
// result. Any unknown target fails the whole request with a fixed error.
//
// The envelope is already interpreted input, not a request to decode or validate
// a package. Component-only envelopes are accepted. Known component errors are
// retained without suppressing valid siblings. Neither a support level nor
// registry activation metadata is evidence of installation, authentication,
// OAuth, runtime readiness, client version compatibility, or publication.
func Compatibility(registry *clients.Registry, envelope domain.PackageEnvelope, targetIDs []domain.ClientID) ([]ClientCompatibility, error) {
	if registry == nil {
		return nil, clients.ErrRegistryRequired
	}
	targets := make(map[domain.ClientID]domain.ClientDefinition)
	for _, id := range targetIDs {
		if _, exists := targets[id]; exists {
			continue
		}
		definition, ok := domain.ClientDefinitionFor(id)
		if !ok {
			return nil, ErrUnknownCompatibilityClient
		}
		targets[id] = definition
	}
	result := make([]ClientCompatibility, 0, len(targets))
	ids := make([]domain.ClientID, 0, len(targets))
	for id := range targets {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		limiter, _ := clients.As[clients.CompatibilityLimiter](registry, id)
		interpreter, _ := clients.As[clients.ExtensionInterpreter](registry, id)
		result = append(result, compatibilityFor(envelope, targets[id], limiter, interpreter))
	}
	return result, nil
}

func compatibilityFor(envelope domain.PackageEnvelope, definition domain.ClientDefinition, limiter clients.CompatibilityLimiter, interpreters ...clients.ExtensionInterpreter) ClientCompatibility {
	capabilities := definition.Capabilities
	result := newClientCompatibility(capabilities)
	if capabilities.ActivationMode == domain.ActivationByUser {
		result.Limitations = append(result.Limitations, "manual_activation_required")
	}
	if limiter != nil {
		result.Limitations = append(result.Limitations, limiter.ClientLimitations(envelope)...)
	}
	// Reuse lifecycle component choices, then apply authoring-only uncertainty
	// bounds. No detected client or DeliveryPlan is constructed.
	decisions, invalid, invalidKind := compatibilityInventory(envelope, capabilities, definition.Traits)
	result.Limitations = applyErrorDiagnostics(envelope, invalid, invalidKind, result.Limitations)
	includeMissingInvalid(&decisions, invalid)
	decisions = append(decisions, commandCompatibility(envelope, definition)...)
	sortCompatibilityDecisions(decisions)
	result.Components = compatibilityComponents(envelope, limiter, decisions, invalid, invalidKind, interpreters...)
	sort.Strings(result.Limitations)
	return result
}

func newClientCompatibility(capabilities domain.ClientCapabilities) ClientCompatibility {
	return ClientCompatibility{
		ClientID: capabilities.ClientID, Capabilities: capabilities,
		Components:  make([]ComponentCompatibility, 0),
		Limitations: []string{"static_adapter_support_only", "installation_not_checked", "authentication_not_checked", "runtime_not_checked", "client_version_not_checked", "catalog_publication_not_checked"},
	}
}

func compatibilityInventory(envelope domain.PackageEnvelope, capabilities domain.ClientCapabilities, traits domain.ClientTraits) ([]domain.ComponentDecision, map[domain.ComponentKind]map[string]bool, map[domain.ComponentKind]bool) {
	invalid, invalidKind := collectInvalidComponents(envelope)
	return componentDecisions(envelope, capabilities, traits), invalid, invalidKind
}

func collectInvalidComponents(envelope domain.PackageEnvelope) (map[domain.ComponentKind]map[string]bool, map[domain.ComponentKind]bool) {
	invalid := make(map[domain.ComponentKind]map[string]bool)
	// Empty names are exact item identities, never a kind-wide sentinel.
	invalidKind := map[domain.ComponentKind]bool{
		domain.ComponentSkill: envelope.Inventory.InvalidSkillsRoot,
	}
	for name := range envelope.MCP.InvalidServer {
		markInvalidComponent(invalid, domain.ComponentMCPServer, name)
	}
	for _, name := range envelope.Inventory.InvalidMCPServer {
		markInvalidComponent(invalid, domain.ComponentMCPServer, name)
	}
	for _, name := range envelope.Inventory.InvalidSkills {
		markInvalidComponent(invalid, domain.ComponentSkill, name)
	}
	return invalid, invalidKind
}

func markInvalidComponent(invalid map[domain.ComponentKind]map[string]bool, kind domain.ComponentKind, name string) {
	if invalid[kind] == nil {
		invalid[kind] = make(map[string]bool)
	}
	invalid[kind][name] = true
}

func applyErrorDiagnostics(envelope domain.PackageEnvelope, invalid map[domain.ComponentKind]map[string]bool, invalidKind map[domain.ComponentKind]bool, limitations []string) []string {
	for _, diagnostic := range envelope.Diagnostics {
		if diagnostic.Severity != domain.SeverityError {
			continue
		}
		limitations = appendUnique(limitations, "input_has_errors")
		kind, kindWide := compatibilityDiagnosticKind(diagnostic.Boundary)
		if kindWide {
			invalidKind[domain.ComponentMCPServer] = true
			continue
		}
		if kind != "" {
			markInvalidComponent(invalid, kind, diagnostic.Item)
		}
	}
	return limitations
}

func sortCompatibilityDecisions(decisions []domain.ComponentDecision) {
	sort.Slice(decisions, func(i, j int) bool {
		if decisions[i].Kind != decisions[j].Kind {
			return decisions[i].Kind < decisions[j].Kind
		}
		if decisions[i].Source != decisions[j].Source {
			return decisions[i].Source < decisions[j].Source
		}
		return decisions[i].Name < decisions[j].Name
	})
}

func compatibilityDiagnosticKind(boundary domain.FailureBoundary) (domain.ComponentKind, bool) {
	switch boundary {
	case domain.BoundarySkill:
		return domain.ComponentSkill, false
	case domain.BoundaryMCP:
		// This boundary describes the MCP document, not a server key.
		return "", true
	case domain.BoundaryMCPServer:
		return domain.ComponentMCPServer, false
	case domain.BoundaryApp:
		return domain.ComponentApp, false
	case domain.BoundaryExtension:
		return domain.ComponentExtension, false
	}
	return "", false
}

func includeMissingInvalid(decisions *[]domain.ComponentDecision, invalid map[domain.ComponentKind]map[string]bool) {
	for kind, names := range invalid {
		for name := range names {
			found := false
			for _, item := range *decisions {
				if item.Kind == kind && item.Name == name {
					found = true
					break
				}
			}
			if !found {
				*decisions = append(*decisions, decision(kind, name, domain.SupportUnsupported))
			}
		}
	}
}

func compatibilityComponents(envelope domain.PackageEnvelope, limiter clients.CompatibilityLimiter, decisions []domain.ComponentDecision, invalid map[domain.ComponentKind]map[string]bool, invalidKind map[domain.ComponentKind]bool, interpreters ...clients.ExtensionInterpreter) []ComponentCompatibility {
	counts := make(map[domain.ComponentKind]int)
	components := make([]ComponentCompatibility, 0, len(decisions))
	for _, item := range decisions {
		components = append(components, refineComponentCompatibility(envelope, limiter, item, invalid, invalidKind, counts, interpreters...))
	}
	return components
}

func refineComponentCompatibility(envelope domain.PackageEnvelope, limiter clients.CompatibilityLimiter, item domain.ComponentDecision, invalid map[domain.ComponentKind]map[string]bool, invalidKind map[domain.ComponentKind]bool, counts map[domain.ComponentKind]int, interpreters ...clients.ExtensionInterpreter) ComponentCompatibility {
	counts[item.Kind]++
	component := ComponentCompatibility{Kind: item.Kind, Index: counts[item.Kind], Source: item.Source, Support: item.Support}
	reject := func(code string) {
		component.Support = domain.SupportUnsupported
		component.Limitations = appendUnique(component.Limitations, code)
	}
	if item.Reason != "" {
		component.Limitations = append(component.Limitations, item.Reason)
	}
	switch {
	case item.Source == domain.ComponentSourceCommand:
		// A command row is judged by its own entry, never by the skills root.
		if item.Reason == invalidComponent {
			for _, code := range commandErrorCodes(envelope, item.SourceName) {
				reject(code)
			}
		}
	case invalid[item.Kind][item.Name] || invalidKind[item.Kind]:
		reject(invalidComponent)
	}
	applyKindCompatibility(envelope, item, reject, interpreters...)
	if limiter != nil {
		rejected, notes := limiter.ComponentLimitations(envelope, item)
		for _, code := range rejected {
			reject(code)
		}
		component.Limitations = append(component.Limitations, notes...)
	}
	return component
}

func applyKindCompatibility(envelope domain.PackageEnvelope, item domain.ComponentDecision, reject func(string), interpreters ...clients.ExtensionInterpreter) {
	switch item.Kind {
	case domain.ComponentExtension:
		if len(interpreters) == 0 || interpreters[0] == nil {
			reject("extension_semantics_not_established")
		} else if support, reason := interpreters[0].InterpretExtension(item.Name, envelope.Manifest.Extensions[item.Name]); support == domain.SupportUnsupported {
			reject(reason)
		}
	case domain.ComponentMCPServer:
		if envelope.MCP.Present && !envelope.MCP.Enabled {
			reject("component_disabled")
		}
	case domain.ComponentApp:
		if !envelope.App.Enabled || envelope.App.Bindings[item.Name].ID == "" {
			reject(invalidComponent)
		}
	}
}

func hasComponents(decisions []domain.ComponentDecision) bool {
	return len(decisions) > 0
}

func hasSupportedComponent(decisions []domain.ComponentDecision) bool {
	for _, item := range decisions {
		if item.Support != domain.SupportUnsupported {
			return true
		}
	}
	return false
}
