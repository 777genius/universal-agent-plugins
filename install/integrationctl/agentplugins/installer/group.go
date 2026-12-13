package installer

import (
	"context"
	"fmt"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/usecase"
)

func (e *Engine) prepareGroup(ctx context.Context, req Request) (*PreparedOperation, error) {
	if err := e.validateGroupTargets(req); err != nil {
		return nil, err
	}
	switch req.Operation {
	case OpInstall, OpUpdate, OpRepair:
		return e.prepareMutatingGroup(ctx, req)
	case OpRemove:
		return e.prepareRemoveGroup(ctx, req)
	default:
		return nil, fmt.Errorf("%w: unknown operation", ErrInvalidRequest)
	}
}

func (e *Engine) validateGroupTargets(req Request) error {
	targets := req.Targets
	if len(targets) != 2 {
		return fmt.Errorf("%w: group operations accept exactly two targets", ErrInvalidRequest)
	}
	seen := map[string]struct{}{}
	for _, target := range targets {
		if !e.SupportsClient(target.ClientID) {
			return fmt.Errorf("%w: client %q is not in this beta", ErrUnsupported, target.ClientID)
		}
		if req.Operation == OpInstall || req.Operation == OpUpdate || req.Operation == OpRepair {
			consumer, ok := clients.As[clients.OpenCodeHostProfileConsumer](e.cfg.Registry, domain.ClientID(target.ClientID))
			if ok && consumer.UsesOpenCodeHostProfile() {
				// Group handles do not yet retain per-target native host snapshots.
				return fmt.Errorf("%w: grouped native host authority is unavailable for %s", ErrUnsupported, target.ClientID)
			}
		}
		if _, ok := seen[target.ClientID]; ok {
			return fmt.Errorf("%w: duplicate client %s", ErrInvalidRequest, target.ClientID)
		}
		seen[target.ClientID] = struct{}{}
	}
	return nil
}

func (e *Engine) previewGroup(ctx context.Context, svc usecase.Service, req Request, inputs []usecase.AddInput) (usecase.GroupResult, error) {
	checks, err := e.groupCompatibilityChecks(req, inputs)
	if err != nil {
		return usecase.GroupResult{}, err
	}
	group := usecase.GroupInput{
		Targets: inputs, CompatibilityChecks: checks, OperationGroupID: firstNonEmpty(req.OperationID, "group"),
		DryRun: true, OnlinePreview: req.OnlinePreview, Confirmed: false, Repair: req.Operation == OpRepair,
	}
	switch req.Operation {
	case OpUpdate:
		return svc.UpdateGroup(ctx, group)
	case OpRepair:
		return svc.RepairGroup(ctx, group)
	default:
		return svc.AddGroup(ctx, group)
	}
}

func groupPreviewUnchanged(preview usecase.GroupResult) bool {
	if len(preview.Targets) == 0 {
		return false
	}
	for _, target := range preview.Targets {
		if !target.NoChange {
			return false
		}
	}
	return true
}

func (e *Engine) groupAddInputs(req Request, envelopes []domain.PackageEnvelope, dry, confirmed bool) ([]usecase.AddInput, []domain.DetectedClient, error) {
	if len(envelopes) != len(req.Targets) {
		return nil, nil, fmt.Errorf("%w: group envelope count", ErrInvalidRequest)
	}
	var inputs []usecase.AddInput
	var clients []domain.DetectedClient
	for i, target := range req.Targets {
		client, err := e.detectedClient(Request{
			Operation: req.Operation, ClientID: target.ClientID,
			ClientConfigRoot: target.ClientConfigRoot, ClientExecutable: firstNonEmpty(target.ClientExecutable, req.ClientExecutable), ClientSurfaces: target.ClientSurfaces,
			ClientManagedPolicy: target.ClientManagedPolicy,
		})
		if err != nil {
			return nil, nil, err
		}
		gitPinned, archivePinned := targetPolicyPins(req, target)
		inputs = append(inputs, usecase.AddInput{
			Envelope: envelopes[i], Client: client, Scope: e.scope(), DryRun: dry, Confirmed: confirmed,
			OriginMode: domain.OriginModeDirect,
			GitPinned:  gitPinned, ArchivePinned: archivePinned,
			PersistAuthoritativeObservations: e.persistObservations,
			InstallationID:                   req.InstallationID, OperationID: req.OperationID,
			BackendExecutable: client.ExecutablePath,
		})
		clients = append(clients, client)
	}
	return inputs, clients, nil
}
