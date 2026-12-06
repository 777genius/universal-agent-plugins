package installer

import (
	"fmt"
	"slices"
	"sort"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

func (e *Engine) knownTargetIndex(operation Operation, facts []TargetFacts) (map[string]TargetFacts, error) {
	indexed := make(map[string]TargetFacts, len(facts))
	for _, fact := range facts {
		if !e.SupportsClient(fact.ClientID) {
			return nil, fmt.Errorf("%w: client %q is not supported", ErrTargetFactsUnavailable, fact.ClientID)
		}
		if fact.BindingID == "" {
			return nil, fmt.Errorf("%w: BindingID is required for %s", ErrTargetFactsUnavailable, fact.ClientID)
		}
		nativeOnlyUser := fact.ConfigRoot == "" && e.scope() == domain.ScopeUser && fact.NativeConfigRoot != ""
		if !validRoot(fact.ConfigRoot) && !nativeOnlyUser {
			return nil, fmt.Errorf("%w: ConfigRoot must be an explicit absolute clean path for %s", ErrTargetFactsUnavailable, fact.ClientID)
		}
		if fact.Executable != "" && !validRoot(fact.Executable) {
			return nil, fmt.Errorf("%w: Executable must be an explicit absolute clean path for %s", ErrTargetFactsUnavailable, fact.ClientID)
		}
		if operation != OpRemove && requiresExecutable(e.cfg.Registry, domain.ClientID(fact.ClientID), e.scope()) && fact.Executable == "" {
			return nil, missingExecutableError(ErrTargetFactsUnavailable, domain.ClientID(fact.ClientID))
		}
		// Empty legacy roots still require the same opted-in, explicitly selected
		// native User authority as a primary request.
		if _, err := e.detectedClient(fact.clientRequest(operation)); err != nil {
			return nil, fmt.Errorf("%w: %w", ErrTargetFactsUnavailable, err)
		}
		if _, exists := indexed[fact.ClientID]; exists {
			return nil, fmt.Errorf("%w: duplicate facts for %s", ErrTargetFactsUnavailable, fact.ClientID)
		}
		indexed[fact.ClientID] = fact
	}
	return indexed, nil
}

func (e *Engine) detectedClients(req Request) (map[domain.ClientID]domain.DetectedClient, error) {
	detected := map[domain.ClientID]domain.DetectedClient{}
	if len(req.Targets) == 0 {
		client, err := e.detectedClient(req)
		if err != nil {
			return nil, err
		}
		if err := addDetectedClient(detected, client); err != nil {
			return nil, err
		}
	} else {
		for _, target := range req.Targets {
			client, err := e.detectedClient(Request{
				Operation: req.Operation, ClientID: target.ClientID,
				ClientConfigRoot: target.ClientConfigRoot, ClientSurfaces: target.ClientSurfaces, ClientManagedPolicy: target.ClientManagedPolicy,
				ClientExecutable: firstNonEmpty(target.ClientExecutable, req.ClientExecutable),
			})
			if err != nil {
				return nil, err
			}
			if err := addDetectedClient(detected, client); err != nil {
				return nil, err
			}
		}
	}
	known, err := e.knownTargetIndex(req.Operation, req.KnownTargets)
	if err != nil {
		return nil, err
	}
	for _, fact := range known {
		client, err := e.detectedClient(fact.clientRequest(req.Operation))
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrTargetFactsUnavailable, err)
		}
		if err := addDetectedClient(detected, client); err != nil {
			return nil, err
		}
	}
	return detected, nil
}

func (fact TargetFacts) clientRequest(operation Operation) Request {
	return Request{
		Operation: operation, ClientID: fact.ClientID,
		ClientConfigRoot: fact.ConfigRoot, ClientNativeConfigRoot: fact.NativeConfigRoot,
		ClientExecutable: fact.Executable, ClientVersion: fact.Version, ClientSurfaces: fact.Surfaces,
		ClientManagedPolicy: fact.ManagedPolicy,
	}
}

func addDetectedClient(detected map[domain.ClientID]domain.DetectedClient, client domain.DetectedClient) error {
	if current, exists := detected[client.ClientID]; exists {
		if current.ConfigRoot != client.ConfigRoot || current.NativeConfigRoot != client.NativeConfigRoot || current.ExecutablePath != client.ExecutablePath || current.Version != client.Version || !slices.Equal(current.Surfaces, client.Surfaces) {
			return fmt.Errorf("%w: conflicting paths for %s", ErrTargetFactsUnavailable, client.ClientID)
		}
		return nil
	}
	detected[client.ClientID] = client
	return nil
}

// inspectedManagedPaths projects existing native ownership receipts for hosts
// protecting local editors. The lock-owning mutation path must still recheck.
func inspectedManagedPaths(binding domain.ClientBinding) []string {
	paths := []string{}
	if binding.TargetLocator != "" {
		paths = append(paths, binding.TargetLocator)
	}
	for _, object := range binding.NativeObjects {
		if object.Path != "" && object.ProtectionClass == "managed" {
			paths = append(paths, object.Path)
		}
	}
	sort.Strings(paths)
	out := paths[:0]
	for _, path := range paths {
		if len(out) == 0 || out[len(out)-1] != path {
			out = append(out, path)
		}
	}
	return out
}
