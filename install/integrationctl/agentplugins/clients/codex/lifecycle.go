package codex

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

const codexCLIName = "Codex CLI"

var (
	_ clients.Lifecycle          = (*Adapter)(nil)
	_ clients.AutomaticActivator = (*Adapter)(nil)
	_ clients.ReadOnlyVerifier   = (*Adapter)(nil)
)

// AutomaticallyActivates reports that Activate will drive the Codex CLI.
func (*Adapter) AutomaticallyActivates(env clients.Env, request domain.ActivationRequest) bool {
	if request.Plan.Scope == domain.ScopeProject {
		return request.Plan.InstallIntent == domain.InstallIntentAutomatic && shared.OnlyNativeComponents(request.Plan.Components)
	}
	return shared.HasClientCLI(env, request.BackendExecutable)
}

// VerifierAvailable reports that an exact Codex listing can be observed.
func (*Adapter) VerifierAvailable(_ domain.DetectedClient, plan domain.DeliveryPlan, backendExecutable string) bool {
	if plan.Scope == domain.ScopeProject {
		return shared.OnlyNativeComponents(plan.Components)
	}
	return shared.HasListingCLI(backendExecutable)
}

// Activate registers the managed marketplace and plugin through the Codex CLI,
// or leaves a manual follow-up when that CLI is missing.
func (*Adapter) Activate(ctx context.Context, env clients.Env, request domain.ActivationRequest) (domain.ActivationOutcome, error) {
	if err := shared.ActivationIdentityMismatch(request); err != nil {
		return domain.ActivationOutcome{}, err
	}
	if request.Plan.Scope == domain.ScopeProject || request.Plan.TargetContext.Scope == domain.ScopeProject {
		return activateCodexProject(ctx, env, request)
	}
	profileRoot := request.Client.ConfigRoot
	if profileRoot == "" {
		profileRoot = request.Plan.NativeRegistryRoot
	}
	if err := validateProfile(profileRoot, request.Plan.NativeRegistryRoot); err != nil {
		return domain.ActivationOutcome{}, err
	}
	outcome := shared.StartedActivation(request)
	if !shared.HasClientCLI(env, request.BackendExecutable) {
		outcome.Activation = domain.ActivationManual
		outcome.UserActions = append(outcome.UserActions, "install the prepared plugin in Codex Plugins, then verify it appears in Plugins > Personal")
		outcome.LocalActions = append(outcome.LocalActions, fmt.Sprintf("in Codex, install %s from %s, then verify it appears in Plugins > Personal", request.DeclaredName, request.Delivery.ActivePath))
		if handoff := desktopPluginHandoff(request.Delivery.ActivePath, request.DeclaredName, request.Plan.PhysicalArtifactID, false, profileRoot); handoff != "" {
			// The CLI displays only the first local next action. Never clip a URI.
			fullAction := outcome.LocalActions[0] + "; " + handoff
			shortAction := "in Codex, install " + request.DeclaredName + "; " + handoff
			switch {
			case len([]rune(fullAction)) <= 500:
				outcome.LocalActions[0] = fullAction
			case len([]rune(shortAction)) <= 500:
				outcome.LocalActions[0] = shortAction
			default:
				outcome.LocalActions[0] = "open Codex Plugins to finish the prepared local package; then open ChatGPT Desktop directly and enable it in Plugins > Personal (local path exceeds terminal display limit)"
			}
		}
		return outcome, nil
	}

	if !request.VerifyOnly {
		if err := os.MkdirAll(profileRoot, 0700); err != nil && !os.IsExist(err) {
			return domain.ActivationOutcome{}, fmt.Errorf("create Codex profile: %w", err)
		}
		if err := validateProfile(profileRoot, request.Plan.NativeRegistryRoot); err != nil {
			return domain.ActivationOutcome{}, err
		}
	}
	request.Client.ConfigRoot = profileRoot
	return completeCodexActivation(ctx, env, request, outcome)
}

// completeCodexActivation drives native Codex verification and adds only optional Desktop guidance.
func completeCodexActivation(ctx context.Context, env clients.Env, request domain.ActivationRequest, outcome domain.ActivationOutcome) (domain.ActivationOutcome, error) {
	var err error
	if request.VerifyOnly {
		err = verifyCodexPlugin(ctx, env, request)
	} else {
		err = activateCodexPlugin(ctx, env, request)
	}
	if err == nil {
		outcome.Activation = domain.ActivationActive
		outcome.Verification = domain.VerificationInstalled
		outcome, err = completeCodexUserDiscovery(ctx, env, request, outcome)
		if err != nil {
			return outcome, err
		}
		if err := ctx.Err(); err != nil {
			return outcome, err
		}
		if handoff := desktopPluginHandoff(request.Delivery.ActivePath, request.DeclaredName, request.Plan.PhysicalArtifactID, true, request.Client.ConfigRoot); handoff != "" {
			outcome.LocalActions = append(outcome.LocalActions, "start a new Codex session; "+handoff)
		}
		return outcome, nil
	}
	if domain.IsUnclosedClientProbe(err) {
		outcome.NativeEffect = domain.NativeEffectUncertain
		return outcome, err
	}
	if errors.Is(err, ErrListContractUnknown) {
		return manualCodexVerification(outcome, request), nil
	}
	next := fmt.Sprintf("verify with `%s plugin list --json`", request.BackendExecutable)
	if !request.VerifyOnly {
		next = fmt.Sprintf("run Codex activation again for the prepared package at %s, then verify with `%s plugin list --json`", request.Delivery.ActivePath, request.BackendExecutable)
	}
	return shared.FailedActivation(outcome, next, err)
}

func activateCodexPlugin(ctx context.Context, env clients.Env, request domain.ActivationRequest) error {
	marketplace := shared.ManagedMarketplaceName(request.Plan.PhysicalArtifactID)
	if err := registerCodexMarketplace(ctx, env, request, marketplace); err != nil {
		return err
	}
	pluginSpec := request.DeclaredName + "@" + marketplace
	if _, err := runCodex(ctx, env, request.Client.ConfigRoot, request.BackendExecutable, "plugin", "add", pluginSpec, "--json"); err != nil {
		if !request.Replacing && !domain.IsUnclosedClientProbe(err) {
			_, cleanupErr := runCodex(ctx, env, request.Client.ConfigRoot, request.BackendExecutable, "plugin", "marketplace", "remove", marketplace, "--json")
			if domain.IsUnclosedClientProbe(cleanupErr) {
				return fmt.Errorf("activate Codex plugin: %w; rollback: %w", err, cleanupErr)
			}
		}
		return fmt.Errorf("activate Codex plugin: %w", err)
	}
	return verifyCodexPlugin(ctx, env, request)
}

func registerCodexMarketplace(ctx context.Context, env clients.Env, request domain.ActivationRequest, marketplace string) error {
	if request.Replacing {
		if _, err := runCodex(ctx, env, request.Client.ConfigRoot, request.BackendExecutable, "plugin", "marketplace", "update", marketplace, "--json"); err != nil {
			if domain.IsUnclosedClientProbe(err) {
				return err
			}
			if _, fallbackErr := runCodex(ctx, env, request.Client.ConfigRoot, request.BackendExecutable, "plugin", "marketplace", "add", request.Delivery.ActivePath, "--json"); fallbackErr != nil {
				return fmt.Errorf("refresh Codex marketplace: %w; fallback registration: %w", err, fallbackErr)
			}
		}
		return nil
	}
	if _, err := runCodex(ctx, env, request.Client.ConfigRoot, request.BackendExecutable, "plugin", "marketplace", "add", request.Delivery.ActivePath, "--json"); err != nil {
		return fmt.Errorf("register Codex marketplace: %w", err)
	}
	return nil
}

func verifyCodexPlugin(ctx context.Context, env clients.Env, request domain.ActivationRequest) error {
	marketplace := shared.ManagedMarketplaceName(request.Plan.PhysicalArtifactID)
	pluginSpec := request.DeclaredName + "@" + marketplace
	listed, err := runCodexPluginList(ctx, env, request.Client.ConfigRoot, request.BackendExecutable, marketplace)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			err = errors.Join(domain.ErrClientVerificationTimeout, err)
		}
		return fmt.Errorf("verify Codex plugin listing: %w", shared.CompletionProbeFailure(err))
	}
	switch PluginStatusFromList(listed.Stdout, request.DeclaredName, marketplace) {
	case StatusInstalled:
		return nil
	case StatusAbsent:
		return fmt.Errorf("%w: verify Codex plugin listing: %s is not installed and enabled", shared.ErrRecognizedNegativeEvidence, pluginSpec)
	default:
		return fmt.Errorf("%w: verify Codex plugin listing", ErrListContractUnknown)
	}
}

func manualCodexVerification(outcome domain.ActivationOutcome, request domain.ActivationRequest) domain.ActivationOutcome {
	if attested, ok := shared.AttestedUnknownVerification(outcome, request); ok {
		return attested
	}
	outcome.Activation = domain.ActivationManual
	outcome.UserActions = []string{"confirm the managed plugin is installed and enabled in Codex"}
	outcome.LocalActions = []string{fmt.Sprintf("the `%s plugin list --json` output contract was not recognized; inspect %s manually", request.BackendExecutable, request.DeclaredName)}
	return outcome
}

// SupportsIndependentActivation limits effect-only execution to the adapter's
// user CLI flow. Project and selected native-config delivery keep serial custody.
func (*Adapter) SupportsIndependentActivation(request domain.ActivationRequest) bool {
	return request.Plan.Scope == domain.ScopeUser && request.Plan.SelectedDelivery.IsZero()
}
