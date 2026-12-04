package clients

import (
	"strconv"
	"strings"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// ManagedPolicySource is implemented by a client whose vendor documents a
// machine-level policy file that an administrator deploys and that overrides
// or ignores what users and projects configure. The adapter only describes
// where the documents live and which settings matter. One shared reader
// (adapters/managedpolicy) reads and evaluates them, strictly read-only.
//
// A wrong block is worse than a missed one: a rule blocks only when the
// client's documented behavior makes the outcome certain from what the reader
// sees. When a source the reader cannot see (server-managed settings, an MDM
// profile, a lower settings layer that widens a list) can change the outcome,
// the rule is ManagedPolicyNotEvaluated.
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
	// ManagedPolicyOpaque is a file that is never parsed, such as an MDM
	// property list. Only PolicyDocumentPresent rules apply to it.
	ManagedPolicyOpaque ManagedPolicyFormat = "opaque"
	// ManagedPolicyRegistry is a Windows registry key, such as
	// HKLM\SOFTWARE\Policies\Vendor. It is present when the key exists and is
	// never parsed, so only PolicyDocumentPresent rules apply to it.
	ManagedPolicyRegistry ManagedPolicyFormat = "registry"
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
	// Unresolved says why the location the client would read cannot be
	// resolved here, for example a relative path in an environment variable
	// that the client resolves from whatever directory it starts in. Path
	// then names the variable; nothing is read and the document is reported
	// as not evaluated.
	Unresolved string
	// AdminOwned means the client rejects the file unless it is a regular
	// file owned by root that group and other users cannot write, and not a
	// link. A file that fails this is reported as not evaluated.
	AdminOwned bool
	Rules      []ManagedPolicyRule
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
	// PolicyListOmits: a list that does not name the component (or none of
	// the rule's Values) is a restriction.
	PolicyListOmits ManagedPolicyCondition = "list_omits"
	// PolicyListNames: a list that names the component (or one of the rule's
	// Values) is a restriction.
	PolicyListNames ManagedPolicyCondition = "list_names"
	// PolicyLockList: true, or a list naming one of the rule's Values, is a
	// restriction; false and a list naming none of them are not. A list that
	// names only entries outside Values is not evaluated, because a newer
	// client may know them.
	PolicyLockList ManagedPolicyCondition = "lock_list"
)

// ManagedPolicyRule maps one setting to what it does to installed packages.
type ManagedPolicyRule struct {
	// Setting is a dotted key path. It is empty for PolicyDocumentPresent.
	// Alias is an alternative spelling the client reads only when Setting is
	// absent from the document.
	Setting string
	Alias   string
	// FlatKey means Setting and Alias are each one top-level key that
	// contains dots, as in Amp's "amp.mcpServers", not a path.
	FlatKey bool
	When    ManagedPolicyCondition
	// Values replaces component names in a list condition with fixed entries,
	// such as a marketplace source kind. Field reads the entries from that
	// member of object entries instead of from plain strings.
	Values []string
	Field  string
	// Table means the client documents the setting as a table or object
	// keyed by name, which list conditions read by its keys. Without it a
	// table where a list is documented is not evaluated.
	Table bool
	// EmptyUnrestricted means an empty list restricts nothing, as if the
	// setting were absent.
	EmptyUnrestricted bool
	// FoldCase compares component names without regard to letter case.
	FoldCase bool
	Effect   domain.ManagedPolicyEffect
	// Component and Scopes narrow what the restriction applies to; empty
	// means every component kind and every scope.
	Component domain.ComponentKind
	Scopes    []domain.InstallScope
	// Message is what the setting does, in the client's own terms.
	Message string
	// Action replaces asking the administrator as the advice for a blocked
	// component, when that is not what helps.
	Action string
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

// ManagedPolicyEnvDocument points document at the file named by an
// environment variable the client documents, when it is set. The client reads
// a set value as is, so a value that is not an absolute local path (relative,
// drive-relative or a network share) leaves the document unresolved instead
// of falling back to the default the client would not read.
func ManagedPolicyEnvDocument(host Host, variable string, document ManagedPolicyDocument) ManagedPolicyDocument {
	value := host.Env(variable)
	switch {
	case value == "":
	case managedPolicyAbsolute(host.GOOS(), value):
		document.Path = value
	default:
		document.Path, document.DropIns = variable, ""
		document.Unresolved = variable + " is set to " + strconv.Quote(value) +
			", which is not an absolute local path, so which file the client reads depends on the directory it starts in"
	}
	return document
}

func managedPolicyAbsolute(goos, value string) bool {
	if goos != "windows" {
		return strings.HasPrefix(value, "/")
	}
	return len(value) >= 3 && value[1] == ':' && (value[2] == '\\' || value[2] == '/') &&
		((value[0] >= 'A' && value[0] <= 'Z') || (value[0] >= 'a' && value[0] <= 'z'))
}
