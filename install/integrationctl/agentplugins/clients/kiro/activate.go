package kiro

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/ports"
)

// AutomaticallyActivates reports that Activate will write managed Kiro native
// objects for this exact request. MCP packages also need a Kiro CLI name.
func (*Adapter) AutomaticallyActivates(_ clients.Env, request domain.ActivationRequest) bool {
	return automaticallyActivates(request)
}

func automaticallyActivates(request domain.ActivationRequest) bool {
	if request.Plan.Scope == domain.ScopeProject {
		return request.Plan.InstallIntent == domain.InstallIntentAutomatic && kiroNativeComponents(request.Plan.Components)
	}
	if request.Plan.InstallIntent != domain.InstallIntentAutomatic {
		return false
	}
	if strings.TrimSpace(request.Client.ConfigRoot) == "" || !kiroNativeComponents(request.Plan.Components) {
		return false
	}
	return !shared.HasSupportedMCP(request.Plan.Components) ||
		(strings.TrimSpace(request.BackendExecutable) != "" && isKiroCLI(request.BackendExecutable))
}

// VerifierAvailable reports that an exact Kiro native/ACP observation can be
// made for this plan. The executable name is part of the evidence: a backend
// that does not look like Kiro cannot prove Kiro state.
func (*Adapter) VerifierAvailable(_ domain.DetectedClient, plan domain.DeliveryPlan, backendExecutable string) bool {
	if plan.Scope == domain.ScopeProject {
		return kiroNativeComponents(plan.Components)
	}
	if strings.TrimSpace(backendExecutable) == "" {
		return false
	}
	if !strings.Contains(strings.ToLower(backendExecutable), "kiro") {
		return false
	}
	return kiroNativeComponents(plan.Components)
}

// PreflightActivation rejects a prepare request that cannot own native objects,
// and rejects automatic MCP activation whose runner cannot speak ACP duplex.
func (*Adapter) PreflightActivation(env clients.Env, request domain.ActivationRequest) error {
	if request.Plan.Scope == domain.ScopeProject || request.Plan.TargetContext.Scope == domain.ScopeProject {
		return preflightKiroProject(env, request)
	}
	if request.Plan.InstallIntent == domain.InstallIntentPrepare {
		if request.Plan.Scope != domain.ScopeUser || strings.TrimSpace(request.Client.ConfigRoot) == "" || !kiroNativeComponents(request.Plan.Components) {
			return kiroErrorf("Kiro preparation requires native configuration and supported components")
		}
		return nil
	}
	if !automaticallyActivates(request) || !shared.HasSupportedMCP(request.Plan.Components) {
		return nil
	}
	if _, ok := env.Runner.(ports.DuplexCapabilityRunner); !ok {
		return fmt.Errorf("manual_activation_required: automatic native Kiro MCP lifecycle requires an ACP duplex process runner with capability preflight")
	}
	return nil
}

// duplexUncontained reports a runner that exists but cannot supervise an ACP
// duplex process safely (for example on macOS). The managed native objects are
// still written; live MCP observation then stays manual.
func duplexUncontained(env clients.Env) bool {
	runner, ok := env.Runner.(ports.DuplexCapabilityRunner)
	return ok && runner.DuplexCapability() != nil
}

// Activate prepares, verifies or installs managed Kiro native objects, then
// observes MCP through ACP when the package selected any.
func (*Adapter) Activate(ctx context.Context, env clients.Env, request domain.ActivationRequest) (domain.ActivationOutcome, error) {
	if request.Plan.Scope == domain.ScopeProject || request.Plan.TargetContext.Scope == domain.ScopeProject {
		return activateKiroProject(ctx, env, request)
	}
	outcome := shared.StartedActivation(request)
	outcome.NativeEffect = domain.NativeEffectUnchanged
	outcome.NativeObjects = append([]domain.NativeObjectOwnership(nil), request.PreviousNativeObjects...)
	if request.VerifyOnly {
		outcome.NativeObjects = append([]domain.NativeObjectOwnership(nil), request.Delivery.NativeObjects...)
	}
	if err := shared.ActivationIdentityMismatch(request); err != nil {
		return outcome, err
	}
	if request.Plan.InstallIntent == domain.InstallIntentPrepare {
		return activatePrepared(ctx, env, request, outcome)
	}
	if !automaticallyActivates(request) {
		return manualKiroInstall(request, outcome), nil
	}
	if shared.HasSupportedMCP(request.Plan.Components) && duplexUncontained(env) {
		return activatePrepared(ctx, env, request, outcome)
	}
	if request.VerifyOnly {
		return verifyKiroInstall(ctx, env, request, outcome)
	}
	return activateAutomatic(ctx, env, request, outcome)
}

func activatePrepared(ctx context.Context, env clients.Env, request domain.ActivationRequest, outcome domain.ActivationOutcome) (domain.ActivationOutcome, error) {
	var err error
	if request.VerifyOnly {
		err = VerifyNativeObjects(request.Client.ConfigRoot, request.Delivery.NativeObjects, false)
	} else {
		outcome, err = activateKiroNativeEffect(ctx, env, request, outcome)
	}
	if err != nil {
		return shared.FailedActivation(outcome, "repair the managed Kiro native configuration", err)
	}
	outcome.Activation = domain.ActivationPrepared
	outcome.UserActions = append(outcome.UserActions, request.Plan.UserActions...)
	return outcome, nil
}

func manualKiroInstall(request domain.ActivationRequest, outcome domain.ActivationOutcome) domain.ActivationOutcome {
	outcome.Activation = domain.ActivationManual
	outcome.UserActions = append(outcome.UserActions, "install a current Kiro CLI and rerun add to register the package's skills and MCP servers")
	outcome.LocalActions = append(outcome.LocalActions, fmt.Sprintf("Kiro native installation requires a writable config root and, for MCP packages, a complete Kiro CLI distribution at %s", request.Delivery.ActivePath))
	return outcome
}

func verifyKiroInstall(ctx context.Context, env clients.Env, request domain.ActivationRequest, outcome domain.ActivationOutcome) (domain.ActivationOutcome, error) {
	if err := VerifyNativeObjects(request.Client.ConfigRoot, request.Delivery.NativeObjects, false); err != nil {
		return shared.FailedActivation(outcome, "repair the managed Kiro skills and MCP configuration", err)
	}
	if err := verifyKiroMCP(ctx, env, request); err != nil {
		return kiroACPFailure(outcome, request, err, "rerun structured Kiro ACP verification with `%s acp --agent-engine v3 --auth-method cli`")
	}
	outcome.Activation = domain.ActivationActive
	outcome.Verification = domain.VerificationInstalled
	return outcome, nil
}

func activateAutomatic(ctx context.Context, env clients.Env, request domain.ActivationRequest, outcome domain.ActivationOutcome) (domain.ActivationOutcome, error) {
	if err := (*Adapter)(nil).PreflightActivation(env, request); err != nil {
		return outcome, err
	}
	var err error
	outcome, err = activateKiroNativeEffect(ctx, env, request, outcome)
	if err != nil {
		return shared.FailedActivation(outcome, "retry the managed Kiro native installation", err)
	}
	if err := verifyKiroMCP(ctx, env, request); err != nil {
		return kiroACPFailure(outcome, request, err, "retry structured Kiro ACP verification with `%s acp --agent-engine v3 --auth-method cli`")
	}
	outcome.Activation = domain.ActivationActive
	outcome.Verification = domain.VerificationInstalled
	return outcome, nil
}

func kiroACPFailure(outcome domain.ActivationOutcome, request domain.ActivationRequest, err error, next string) (domain.ActivationOutcome, error) {
	if err == nil {
		return outcome, nil
	}
	if errors.Is(err, ErrACPContractUnknown) {
		return manualKiroVerification(outcome, request), nil
	}
	return shared.FailedActivation(outcome, fmt.Sprintf(next, request.BackendExecutable), err)
}

func verifyKiroMCP(ctx context.Context, env clients.Env, request domain.ActivationRequest) error {
	if !shared.HasSupportedMCP(request.Plan.Components) {
		return nil
	}
	runner, ok := env.Runner.(ports.DuplexCommandRunner)
	if !ok {
		return fmt.Errorf("%w: the process runner does not support an ACP duplex exchange", ErrACPContractUnknown)
	}
	return VerifyACP(ctx, runner, request.BackendExecutable, request.Delivery.ActivePath, shared.SupportedMCPNames(request.Plan))
}

func manualKiroVerification(outcome domain.ActivationOutcome, request domain.ActivationRequest) domain.ActivationOutcome {
	if attested, ok := shared.AttestedUnknownVerification(outcome, request); ok {
		return attested
	}
	outcome.Activation = domain.ActivationManual
	outcome.UserActions = []string{"confirm each imported MCP server is connected in Kiro"}
	outcome.LocalActions = []string{fmt.Sprintf("Kiro structured ACP verification via `%s acp --agent-engine v3 --auth-method cli` was unavailable or unrecognized; ensure the companion kiro-cli-chat is installed, then inspect each imported server manually", request.BackendExecutable)}
	return outcome
}

// Deactivate removes managed Kiro native objects, or asks the operator to
// finish a leftover custom Power first.
func (adapter *Adapter) Deactivate(ctx context.Context, env clients.Env, request domain.DeactivationRequest) (domain.DeactivationOutcome, error) {
	if request.TargetContext.Scope == domain.ScopeProject {
		return deactivateKiroProject(ctx, env, request)
	}
	outcome := shared.StartedDeactivation()
	if adapter.RequiresExternalUninstalled(env, request) {
		return shared.RequireExternalUninstall(outcome, request.ExternalUninstalled, "remove the legacy custom Power in Kiro, then rerun remove with `--external-uninstalled`"), nil
	}
	if !request.Confirmed {
		outcome.UserActions = append(outcome.UserActions, "agentplugins will remove its managed Kiro skills and MCP entries automatically")
		return outcome, nil
	}
	if err := ctx.Err(); err != nil {
		return outcome, err
	}
	if _, err := applyKiroNativeMutationWithKernelAndOps(request.Client.ConfigRoot, "", request.NativeObjects, nil, kiroNativeKernel(env), shared.RenameDirectoryExclusive, os.RemoveAll); err != nil {
		return outcome, err
	}
	outcome.ExternalRemovalComplete = true
	return outcome, nil
}

func isKiroCLI(executable string) bool {
	base := strings.ToLower(filepath.Base(strings.TrimSpace(executable)))
	return base == "kiro-cli" || base == "kiro-cli.exe" || base == "kiro" || base == "kiro.exe"
}

// Preserve the public native helpers' default while honoring an injected file
// boundary in adapter calls (including post-write failures and readback).
func kiroNativeKernel(env clients.Env) nativeconfig.Kernel {
	if env.NativeConfig.RequireFileIO() != nil {
		return nativeconfig.New()
	}
	return env.NativeConfig
}

func activateKiroNativeEffect(ctx context.Context, env clients.Env, request domain.ActivationRequest, outcome domain.ActivationOutcome) (domain.ActivationOutcome, error) {
	if err := ctx.Err(); err != nil {
		return outcome, err
	}
	effect, err := applyKiroNativeMutationWithKernelAndOps(request.Client.ConfigRoot, request.Delivery.ActivePath, request.PreviousNativeObjects, request.Delivery.NativeObjects, kiroNativeKernel(env), shared.RenameDirectoryExclusive, os.RemoveAll)
	outcome.NativeEffect = effect
	switch effect {
	case domain.NativeEffectCommitted:
		outcome.NativeObjects = append([]domain.NativeObjectOwnership(nil), request.Delivery.NativeObjects...)
	case domain.NativeEffectUnchanged:
		outcome.NativeObjects = append([]domain.NativeObjectOwnership(nil), request.PreviousNativeObjects...)
	case domain.NativeEffectUncertain:
		// A matching desired digest does not prove we wrote it. A rejected CAS
		// can leave a foreign, desired-identical server in place. Only earlier
		// confirmed ownership receipts may survive an uncertain mutation.
		outcome.NativeObjects = nil
		for _, object := range NativeObjects(request.PreviousNativeObjects) {
			if VerifyNativeObjects(request.Client.ConfigRoot, []domain.NativeObjectOwnership{object}, false) == nil {
				outcome.NativeObjects = append(outcome.NativeObjects, object)
			}
		}
	}
	return outcome, err
}
