package clients

import (
	"strings"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// ManagedPolicySource is implemented by a client whose vendor documents a
// machine-level policy file that an administrator deploys and that overrides
// or ignores what users and projects configure. The adapter only describes
// where the documents live and which settings matter. One shared reader
// (adapters/managedpolicy) reads and evaluates them, strictly read-only.
type ManagedPolicySource interface {
	ManagedPolicyDocuments(host Host) []ManagedPolicyDocument
}

// ManagedPolicyReader is the read-only port the detector reads those
// documents through. A nil reader means policy is not observed.
type ManagedPolicyReader interface {
	ReadManagedPolicy(documents []ManagedPolicyDocument) []domain.ManagedPolicyFinding
}

// ManagedPolicyFormat is the syntax of a policy document.
type ManagedPolicyFormat string

const (
	ManagedPolicyJSON ManagedPolicyFormat = "json"
	ManagedPolicyTOML ManagedPolicyFormat = "toml"
)

// ManagedPolicyDocument is one documented policy location for the host's OS.
type ManagedPolicyDocument struct {
	// Path is absolute. An absent file means no policy.
	Path   string
	Format ManagedPolicyFormat
	// DropIns is an optional directory whose *.json files the client merges
	// over Path in name order: objects merge by key, lists combine, and later
	// scalar values win. Hidden files are ignored.
	DropIns string
	Rules   []ManagedPolicyRule
}

// ManagedPolicyCondition says which value of a setting restricts the client.
type ManagedPolicyCondition string

const (
	// PolicyDocumentPresent: the document itself, once it parses.
	PolicyDocumentPresent ManagedPolicyCondition = "document_present"
	// PolicySettingPresent: any value other than null.
	PolicySettingPresent ManagedPolicyCondition = "setting_present"
	// PolicySettingEnabled: true, or a non-empty list or table.
	PolicySettingEnabled ManagedPolicyCondition = "setting_enabled"
	// PolicySettingFalse: false.
	PolicySettingFalse ManagedPolicyCondition = "setting_false"
	// PolicyListEmpty: an empty list or table. A non-empty one is reported
	// as not evaluated, because its entries match on more than a name.
	PolicyListEmpty ManagedPolicyCondition = "list_empty"
	// PolicyListOmits: a list or table that does not name the component
	// (or the rule's Value) is a restriction.
	PolicyListOmits ManagedPolicyCondition = "list_omits"
	// PolicyListNames: a list or table that names the component (or the
	// rule's Value) is a restriction. A table is read by its keys.
	PolicyListNames ManagedPolicyCondition = "list_names"
)

// ManagedPolicyRule maps one setting to what it does to installed packages.
type ManagedPolicyRule struct {
	// Setting is a dotted key path. It is empty for PolicyDocumentPresent.
	Setting string
	When    ManagedPolicyCondition
	// Value replaces component names in a list condition with one fixed
	// entry, such as a marketplace source kind. Field reads that entry from
	// object members of the list instead of from plain strings.
	Value  string
	Field  string
	Effect domain.ManagedPolicyEffect
	// Component and Scopes narrow what the restriction applies to; empty
	// means every component kind and every scope.
	Component domain.ComponentKind
	Scopes    []domain.InstallScope
	// Message is what the setting does, in the client's own terms.
	Message string
}

// ManagedPolicyPath joins a documented location with the separator of the
// host's OS, so a description does not depend on the OS running the installer.
func ManagedPolicyPath(host Host, base string, elems ...string) string {
	separator := "/"
	if host.GOOS() == "windows" {
		separator = `\`
	}
	return strings.Join(append([]string{strings.TrimRight(base, `\/`)}, elems...), separator)
}

// ManagedPolicyWindowsDir returns a Windows known folder (for example
// ProgramData) from the host environment, or the documented default when the
// variable is unset or not an absolute drive path.
func ManagedPolicyWindowsDir(host Host, variable, documented string) string {
	if value := strings.TrimSpace(host.Env(variable)); managedPolicyAbsolute("windows", value) {
		return value
	}
	return documented
}

// ManagedPolicyEnvPath returns the policy path a client reads from an
// environment variable it documents, or the default when it is unset or not
// absolute.
func ManagedPolicyEnvPath(host Host, variable, fallback string) string {
	if value := strings.TrimSpace(host.Env(variable)); managedPolicyAbsolute(host.GOOS(), value) {
		return value
	}
	return fallback
}

func managedPolicyAbsolute(goos, value string) bool {
	if goos != "windows" {
		return strings.HasPrefix(value, "/")
	}
	return len(value) >= 3 && value[1] == ':' && (value[2] == '\\' || value[2] == '/') &&
		((value[0] >= 'A' && value[0] <= 'Z') || (value[0] >= 'a' && value[0] <= 'z'))
}
