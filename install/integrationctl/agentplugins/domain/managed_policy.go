package domain

import (
	"slices"
	"strings"
)

// ManagedPolicyEffect is what the installer concluded from one setting of an
// administrator policy that a client reads from a machine-level location.
type ManagedPolicyEffect string

const (
	// ManagedPolicyBlocks means the setting was understood and the components
	// it selects do not load in the client, whatever the installer writes.
	ManagedPolicyBlocks ManagedPolicyEffect = "blocks"
	// ManagedPolicyNotEvaluated means a policy that can restrict the client is
	// present, but the installer cannot tell what it does to this package: the
	// file is unreadable or malformed, the rule matches on something the
	// installer does not compare, or a source the installer cannot read may
	// take precedence over it. It is reported and never used to block.
	ManagedPolicyNotEvaluated ManagedPolicyEffect = "not_evaluated"
)

// ManagedPolicyFinding is read-only evidence from one administrator policy
// document of a detected client. It is observed during detection, travels with
// the DetectedClient of that request and is never persisted.
type ManagedPolicyFinding struct {
	Path    string
	Setting string
	Effect  ManagedPolicyEffect
	// Component limits the finding to one component kind; empty means all.
	Component ComponentKind
	// Scopes limits the finding to these install scopes; empty means all.
	Scopes []InstallScope
	// Names selects components by their native name, and Except turns the
	// selection into an allowlist. With no names and no Except the finding
	// selects every component it applies to. FoldCase compares names without
	// regard to letter case, as the client does.
	Names    []string
	Except   bool
	FoldCase bool
	Message  string
	// Action is what the user can do about a blocked component. Empty means
	// asking the administrator who manages Path.
	Action string
}

// AppliesTo reports whether the finding concerns a component of this kind
// installed in this scope. An empty kind asks about the package as a whole.
func (finding ManagedPolicyFinding) AppliesTo(scope InstallScope, kind ComponentKind) bool {
	if len(finding.Scopes) > 0 && !slices.Contains(finding.Scopes, scope) {
		return false
	}
	return finding.Component == "" || kind == "" || finding.Component == kind
}

// Selects reports whether the finding concerns this component, whatever its
// effect: it applies to the kind and scope, and its names select the name.
func (finding ManagedPolicyFinding) Selects(scope InstallScope, kind ComponentKind, name string) bool {
	if kind == "" || !finding.AppliesTo(scope, kind) {
		return false
	}
	if len(finding.Names) == 0 && !finding.Except {
		return true
	}
	named := slices.ContainsFunc(finding.Names, func(candidate string) bool {
		return candidate == name || finding.FoldCase && strings.EqualFold(candidate, name)
	})
	return named != finding.Except
}

// Blocks reports whether an understood policy keeps this component from
// loading. A finding that was not evaluated never blocks.
func (finding ManagedPolicyFinding) Blocks(scope InstallScope, kind ComponentKind, name string) bool {
	return finding.Effect == ManagedPolicyBlocks && finding.Selects(scope, kind, name)
}
