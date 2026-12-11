package domain

import "strings"

// LifecycleKind is how the installer drives a client's host after a package is
// on disk. It is policy, not a serialized capability: JSON ClientCapabilities
// stay the public compatibility contract.
type LifecycleKind string

const (
	LifecycleCLIRegistry  LifecycleKind = "cli_registry"
	LifecycleNativeConfig LifecycleKind = "native_config"
	LifecycleManual       LifecycleKind = "manual"
	LifecyclePrepared     LifecycleKind = "prepared"
)

// ClientTraits are the declarative installer policies that used to hide behind
// ClientID switches. They are not serialized; a new client is added by filling
// this struct on its ClientDefinition row, not by teaching usecase another id.
type ClientTraits struct {
	// DirectoryOwnGrant authorizes this native client by its own signed grant.
	// Shared-backend ownership and affected-surface accounting remain intact.
	DirectoryOwnGrant bool `json:"-"`
	// SavedDependenciesDeferred records owner qualification scope, not SDK or
	// imperative adapter availability. Existing registered APIs remain usable.
	SavedDependenciesDeferred bool
	// QualifiedLocalInstallerFacade keeps local-file route qualification
	// separate from saved-dependency support; broad registration cannot widen it.
	QualifiedLocalInstallerFacade bool
	// ShowsVerifiedLocalNextAction permits one private optional action after verified installation.
	ShowsVerifiedLocalNextAction      bool
	InstallIntents                    []InstallIntent
	LifecycleKind                     LifecycleKind
	UsesManagedStdioLauncher          bool
	HonorsOpenAIMCPAuthHints          bool
	SupportsPreparedRecovery          bool
	RequiresPersonalMappingForPrepare bool
	ReportsMCPToolNamespaceCollision  bool
	BindsNativeProfileRoot            bool
	TracksNativeEffects               bool
	// RequiresActiveNativeProjection separates native component readback from
	// journal creation for a prepared user host with a separate commit handoff.
	RequiresActiveNativeProjection bool
	// LegacyPreparedProjectPackageReceipt preserves exact package-only project
	// verification for old bindings when this client later gains native components.
	// It never authorizes adopting or mutating mismatched ownership receipts.
	LegacyPreparedProjectPackageReceipt bool
	// RecordsUserProfileOnCreate records a selected user profile only for a new
	// binding. It never adopts a legacy or coalesced binding with missing proof.
	RecordsUserProfileOnCreate bool
	// SavedProjectRepairOnAdd admits a review of exact-owned native setup when
	// an explicitly selected saved project add is confirmed, not deps sync.
	SavedProjectRepairOnAdd bool
	// RecordsSelectedNativeRootOnCreate records a separately selected native
	// user root only on a new binding. Legacy bindings are never migrated.
	RecordsSelectedNativeRootOnCreate bool
	// RequiresPluginData binds native extension runtime locators to an owned data receipt.
	RequiresPluginData bool
	// VerifiesNativeDirectory permits read-only verification of a directly discovered package.
	VerifiesNativeDirectory bool
	// ProtectsModifiedPackage rejects repair over edited discovery code; missing
	// exact-owned directories remain repairable through the normal transaction.
	ProtectsModifiedPackage bool
	// ProtectsModifiedUserRawSkill refuses repair over modified user-scoped
	// Git/HTTPS Skills. Project Skills and ordinary packages retain their policy.
	ProtectsModifiedUserRawSkill bool
	// EnforcesExplicitSkillInvocation means the client has a verified way to
	// keep a skill out of the model's automatic choice, so an explicit-only
	// command can be delivered. The adapter must then implement
	// clients.ExplicitSkillDecorator. Backend siblings must agree.
	EnforcesExplicitSkillInvocation bool
	// DiscoversNativeHooks means staging must carry the package-root hooks/
	// and commands/ surfaces through to the delivered tree: the client
	// discovers them there by convention (Qoder plugin layout) instead of
	// through the portable hooks contract other clients cannot consume.
	DiscoversNativeHooks bool
	// RefusesMCPEnvReferences withholds an MCP server that carries one of the
	// ${NAME} references HasMCPEnvReference finds. Set it for a client that is
	// documented not to expand that syntax, where the reference would reach
	// the server as literal text (an API key that reads "${API_KEY}"), and for
	// a client whose behavior nobody has verified. The planner never rewrites
	// a value into another syntax. The zero value keeps writing the entry
	// verbatim, which is right for a client that expands the reference itself
	// and keeps frozen Visual Studio Code unchanged. Every client is listed in
	// TestMCPEnvReferencePolicyIsDeclaredForEveryClient, so a new one cannot
	// get the zero value by omission. Backend siblings must agree.
	RefusesMCPEnvReferences bool
	// RefusesMCPEnvDefaultReferences withholds default-form references while
	// preserving plain references a client expands itself.
	RefusesMCPEnvDefaultReferences bool
}

// ClientTraitsFor returns the declared traits for a known client. Unknown ids
// yield the zero value, which admits no prepare intent and no native lifecycle.
func ClientTraitsFor(id ClientID) ClientTraits {
	definition, ok := ClientDefinitionFor(id)
	if !ok {
		return ClientTraits{}
	}
	return definition.Traits
}

// RequiresNativeProjector reports whether staging this client must produce
// native object ownership through a Projector. A missing projector is
// fail-closed: empty native objects would look like a successful stage.
func RequiresNativeProjector(id ClientID) bool {
	definition, ok := ClientDefinitionFor(id)
	if !ok {
		return false
	}
	if definition.Capabilities.PackageMode == PackageNative || definition.Traits.LifecycleKind == LifecycleNativeConfig {
		return true
	}
	return id == ClientVSCode
}

func RequiresNativeProjectorForScope(id ClientID, scope InstallScope) bool {
	if scope != ScopeProject {
		return RequiresNativeProjector(id)
	}
	definition, ok := ClientDefinitionFor(id)
	return ok && definition.ProjectPolicy.Valid()
}

// Allows reports whether this client's table lists the intent. Validate still
// accepts historical empty automatic intent even when the slice omits it;
// callers that need that exception must go through Validate.
func (traits ClientTraits) Allows(intent InstallIntent) bool {
	for _, allowed := range traits.InstallIntents {
		if allowed == intent {
			return true
		}
	}
	return false
}

// SharesBackend is the two-argument form of a shared physical backend. Copilot
// and VS Code are the only pair today; callers should not name them.
func SharesBackend(first, second ClientID) bool {
	return SameClientBackend(first, second)
}

// ShouldReadOnlyVerify reports whether verify-only Activate is meaningful for
// this client given the host executable and install intent. The branches are
// the declared traits, not a ClientID list: native-config always, CLI-registry
// hosts that expose a managed launcher or OpenAI auth hints or a sibling
// backend when an executable is present, and prepare-capable hosts that are
// not ChatGPT-style personal mapping when the intent is prepare or the
// executable names the client.
func ShouldReadOnlyVerify(id ClientID, executable string, intent InstallIntent) bool {
	return ShouldReadOnlyVerifyForScope(id, ScopeUser, executable, intent)
}

func ShouldReadOnlyVerifyForScope(id ClientID, scope InstallScope, executable string, intent InstallIntent) bool {
	traits := (SelectedDelivery{}).EffectiveTraitsForScope(id, scope)
	switch {
	case traits.VerifiesNativeDirectory:
		return true
	case traits.LifecycleKind == LifecycleNativeConfig:
		return true
	case traits.LifecycleKind == LifecycleCLIRegistry && traits.UsesManagedStdioLauncher:
		return strings.TrimSpace(executable) != ""
	case traits.HonorsOpenAIMCPAuthHints:
		return strings.TrimSpace(executable) != ""
	case len(BackendSiblingsForScope(id, scope)) > 0:
		return strings.TrimSpace(executable) != ""
	case traits.Allows(InstallIntentPrepare) && !traits.RequiresPersonalMappingForPrepare:
		if intent == InstallIntentPrepare {
			return true
		}
		return strings.Contains(strings.ToLower(executable), string(id))
	default:
		return false
	}
}
