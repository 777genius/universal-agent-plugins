package agentpluginscli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"sort"

	"github.com/777genius/plugin-kit-ai/cli/internal/agentpluginscli/manifestedit"

	"github.com/spf13/cobra"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/atomicfile"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environmentapp"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/installer"
)

const dependencyMismatch = "uap.toml and uap.lock disagree (including an interrupted write); run agentplugins deps lock (without changing agents) or agentplugins deps sync, then retry"

type environmentSnapshot struct {
	Requirements             environment.Requirements
	Lock                     environment.Lock
	ManifestPath, LockPath   string
	ManifestBytes, LockBytes []byte
	continuation             *domain.Installation
}

func snapshotEnvironment(cmd *cobra.Command, app App, verifyPrevious ...bool) (environmentSnapshot, error) {
	return snapshotEnvironmentContext(cmd.Context(), app, verifyPrevious...)
}

func snapshotEnvironmentContext(ctx context.Context, app App, verifyPrevious ...bool) (environmentSnapshot, error) {
	s := environmentSnapshot{}
	if err := requireDependencyMutationReady(app); err != nil {
		return s, err
	}
	if app.Installer == nil {
		return s, errors.New("typed SDK installer is unavailable")
	}
	view, err := app.Installer.Inspect(ctx)
	if err != nil {
		return s, err
	}
	if view.Recovery.Required {
		return s, installer.ErrRecoveryRequired
	}
	s.ManifestPath, s.LockPath = app.dependencyPaths()
	s.ManifestBytes, err = readDependencyDocument(s.ManifestPath, maxDependencyManifestBytes)
	if os.IsNotExist(err) {
		s.ManifestBytes = nil
		s.Requirements = environment.Requirements{SchemaVersion: 1, Dependencies: map[string]environment.Requirement{}, Targets: map[string][]string{}}
	} else if err != nil {
		return s, err
	} else {
		s.Requirements, err = readDependencyManifestBytes(s.ManifestPath, s.ManifestBytes)
		if err != nil {
			return s, err
		}
	}
	s.LockBytes, err = readDependencyDocument(s.LockPath, maxDependencyLockBytes)
	if os.IsNotExist(err) {
		s.LockBytes = nil
		if len(s.Requirements.Dependencies) > 0 {
			return s, errors.New(dependencyMismatch)
		}
		return s, nil
	}
	if err != nil {
		return s, err
	}
	if s.ManifestBytes == nil {
		_, err = decodeDependencyLockBytes(s.LockBytes, s.Requirements, true)
		return s, err
	}
	s.Lock, err = decodeDependencyLockBytes(s.LockBytes, s.Requirements, false)
	if err != nil {
		return s, fmt.Errorf("%s: %w", dependencyMismatch, err)
	}
	if err := canonicalizeRequirementsFromLock(&s.Requirements, s.Lock); err != nil {
		return s, err
	}
	if len(verifyPrevious) == 0 || verifyPrevious[0] {
		if err := verifyDependencyDeclarations(ctx, app, s.Lock); err != nil {
			return s, err
		}
	}
	return s, nil
}

// runSavedEnvironment shares preflight, confirmation and publication with deps sync.
// The candidate is fully validated before either intent file is published.
func runSavedEnvironment(cmd *cobra.Command, app App, opts *options, snapshot environmentSnapshot, requirements environment.Requirements, locked environment.Lock, manifest []byte, aliases []string, attest *environment.Attestation, targets []string) error {
	stop := startCommandActivity(cmd, app, opts, "Preparing saved dependency review")
	request, err := prepareSavedSync(cmd, stopPluginActivityOnWrite(app, stop), opts, snapshot, requirements, locked, manifest, aliases, attest, targets)
	stop()
	if err != nil {
		if opts.environmentOutput != nil {
			return earlyForeignBinding(app, err)
		}
		return err
	}
	if request.continuation != nil {
		defer func() { _ = request.continuation.Close() }()
	}
	if opts.dryRun {
		return renderDependencySync(cmd, opts, request.prepared, true)
	}
	return applyDependencySync(cmd, app, opts, request, mutationConfirmed(app, opts))
}

func prepareSavedSync(cmd *cobra.Command, app App, opts *options, snapshot environmentSnapshot, requirements environment.Requirements, locked environment.Lock, manifest []byte, aliases []string, attest *environment.Attestation, targets []string) (request dependencySyncRequest, err error) {
	aliases, err = validateSavedSyncCandidate(cmd, app, snapshot, requirements, locked, aliases)
	if err != nil {
		return request, err
	}
	consent := map[string]bool{}
	continuation, err := prepareSavedContinuation(cmd, app, opts, locked, aliases, snapshot.continuation, consent)
	if err != nil {
		return request, err
	}
	if continuation != nil {
		defer func() {
			if err != nil {
				err = errors.Join(err, continuation.Close())
			}
		}()
		app.continuationPreview = continuation
	}
	view, err := app.inspectDependencyInstaller(cmd.Context())
	if err != nil {
		return request, err
	}
	observed, err := environment.ObserveForEnvironment(view, app.environmentID())
	if err != nil {
		return request, err
	}
	prepared, err := (environment.Coordinator{EnvironmentID: app.environmentID()}).PrepareSyncForTargets(requirements, locked, observed, aliases, attest, targets)
	if err != nil {
		return request, err
	}
	if err := renderSavedTargetNotice(cmd, opts, locked, aliases, targets); err != nil {
		return request, err
	}
	app, stop := continueSavedTargetActivity(cmd, app, opts, locked, aliases, targets)
	defer stop()
	prepared.Bindings, err = reviewedSavedAddActions(cmd, app, opts, targets, reviewedSavedUpdateProjections(cmd, app, view, prepared.Bindings))
	if err != nil {
		return request, err
	}
	detected, err := detectDependencyClients(cmd.Context(), app)
	if err != nil {
		return request, err
	}
	actions, err := preflightDependencyActions(cmd, app, opts, prepared.Bindings, detected, consent)
	if err != nil {
		return request, err
	}
	intent, err := savedSyncIntent(snapshot, requirements, locked, manifest)
	if err != nil {
		return request, err
	}
	request = dependencySyncRequest{targets: targets, requirements: requirements, lock: locked, intent: intent, prepared: actions, detected: detected, consent: consent, aliases: aliases, attestation: attest, removalOnly: cmd.Name() == "remove", continuation: continuation}
	return request, nil
}

func validateSavedSyncCandidate(cmd *cobra.Command, app App, snapshot environmentSnapshot, requirements environment.Requirements, locked environment.Lock, aliases []string) ([]string, error) {
	if err := validateDependencyTargets(app, requirements); err != nil {
		return nil, err
	}
	if err := locked.Validate(requirements); err != nil {
		return nil, err
	}
	if err := verifySelectedPolicyDeclarations(cmd.Context(), app, locked, aliases, cmd.Name() == "remove"); err != nil {
		return nil, err
	}
	aliases = savedClosureAliases(snapshot.Lock, locked, aliases)
	if err := verifyUnselectedPins(snapshot.Lock, locked, aliases); err != nil {
		return nil, err
	}
	return aliases, nil
}

func savedSyncIntent(snapshot environmentSnapshot, requirements environment.Requirements, locked environment.Lock, manifest []byte) (environmentapp.Intent, error) {
	body, err := snapshot.candidateLockBytes(requirements, locked)
	if err != nil {
		return environmentapp.Intent{}, err
	}
	if err := validateDependencyCandidateFiles(manifest, body); err != nil {
		return environmentapp.Intent{}, err
	}
	return snapshot.intent(manifest, body), nil
}

func (snapshot environmentSnapshot) candidateLockBytes(requirements environment.Requirements, locked environment.Lock) ([]byte, error) {
	body, err := json.MarshalIndent(locked, "", "  ")
	if err != nil {
		return nil, err
	}
	body = append(body, '\n')
	if equalDependencyLock(snapshot.Lock, locked) || (snapshot.Lock.LockVersion == 0 && len(requirements.Dependencies) == 0) {
		body = snapshot.LockBytes
	}
	return body, nil
}

// Replaced only by disposable failure-injection tests.
var publishEnvironmentFile = func(path string, body []byte) error {
	mode := os.FileMode(0o600)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	return atomicfile.Write(path, body, mode)
}

func (snapshot environmentSnapshot) intent(manifest, lock []byte) environmentapp.Intent {
	return environmentapp.Intent{ManifestPath: snapshot.ManifestPath, LockPath: snapshot.LockPath,
		ManifestBytes: snapshot.ManifestBytes, LockBytes: snapshot.LockBytes,
		CandidateManifest: manifest, CandidateLock: lock}
}

func editEnvironmentIntent(snapshot environmentSnapshot, wanted environment.Requirements) ([]byte, error) {
	if reflect.DeepEqual(snapshot.Requirements, wanted) {
		return snapshot.ManifestBytes, nil
	}
	changes := manifestedit.Changes{Dependencies: dependencyIntentEdits(snapshot.Requirements, wanted), Targets: targetIntentEdits(snapshot.Requirements, wanted)}
	body := snapshot.ManifestBytes
	if body == nil {
		body = initialDependencyManifest()
	}
	edited, err := manifestedit.Apply(body, changes)
	if err != nil {
		return nil, err
	}
	actual, err := readDependencyManifestBytes(snapshot.ManifestPath, edited)
	if err != nil {
		return nil, err
	}
	if err := canonicalizeRequirementsFromLock(&actual, snapshot.Lock); err != nil {
		return nil, err
	}
	if !reflect.DeepEqual(actual, wanted) {
		return nil, errors.New("edited manifest does not match intended requirements")
	}
	return edited, nil
}

func verifyUnselectedPins(previous, locked environment.Lock, aliases []string) error {
	for _, old := range previous.Packages {
		selected := false
		for _, alias := range aliases {
			if old.Alias == alias {
				selected = true
			}
		}
		if selected {
			continue
		}
		found := false
		for _, pkg := range locked.Packages {
			if old.Alias == pkg.Alias {
				// The strict loader can hydrate metadata absent from a legacy flat
				// pin. Every recorded source coordinate and digest must still match.
				if old.Version == "" {
					old.Version = pkg.Version
				}
				found = environment.SamePin(old, pkg)
			}
		}
		if !found {
			return errors.New("internal error: unselected dependency pin changed")
		}
	}

	return nil
}

func manifestDependencyGroup(dev bool) string {
	if dev {
		return "dev-dependencies"
	}
	return "dependencies"
}

func dependencyIntentEdits(previous, wanted environment.Requirements) []manifestedit.DependencyEdit {
	var edits []manifestedit.DependencyEdit
	aliases := map[string]bool{}
	for alias := range previous.Dependencies {
		aliases[alias] = true
	}
	for alias := range wanted.Dependencies {
		aliases[alias] = true
	}
	names := make([]string, 0, len(aliases))
	for alias := range aliases {
		names = append(names, alias)
	}
	sort.Strings(names)
	for _, alias := range names {
		old, oldOK := previous.Dependencies[alias]
		value, ok := wanted.Dependencies[alias]
		oldDev, newDev := previous.Development[alias], wanted.Development[alias]
		if ok && oldOK && reflect.DeepEqual(old, value) && oldDev == newDev {
			continue
		}
		if oldOK && ok && oldDev != newDev {
			// A group move is remove+add, not a rewrite of unrelated data.
			edits = append(edits, manifestedit.DependencyEdit{Alias: alias, Group: manifestDependencyGroup(oldDev)})
		}
		edit := manifestedit.DependencyEdit{Alias: alias, Group: manifestDependencyGroup(newDev)}
		if !ok {
			edit.Group = manifestDependencyGroup(oldDev)
		}
		if ok {
			edit.Value = manifestDependencyValue(value)
		}
		edits = append(edits, edit)
	}

	return edits
}

// manifestDependencyValue maps one validated requirement to its TOML edit.
// It keeps source-specific serialization separate from intent diffing.
func manifestDependencyValue(value environment.Requirement) *manifestedit.Dependency {
	v := &manifestedit.Dependency{}
	if value.Local != nil {
		v.Local, v.Kind, v.Skill = value.Local.Path, environment.SkillKind, value.Local.Skill
	} else if value.Web != nil {
		v.Website, v.Kind, v.Skill = value.Web.URL, environment.SkillKind, value.Web.Skill
	} else if value.Git != nil {
		v.Git = value.Git.Endpoint()
		v.Path = value.Git.Path
		v.Kind, v.Skill = value.Git.Kind, value.Git.Skill
		switch value.Git.Selector.Kind {
		case environment.SelectorCommit:
			v.Commit = value.Git.Selector.Value
		case environment.SelectorRef:
			v.Ref = value.Git.Selector.Value
		}
	} else if value.Archive != nil {
		v.Archive = value.Archive.URL
		v.SHA256 = value.Archive.SHA256
		v.Path = value.Archive.Path
	} else {
		v.Registry = "uap"
		v.Distribution = value.Registry.Distribution
		if value.Registry.Selector.Kind == environment.SelectorVersion || value.Registry.Selector.Kind == environment.SelectorRange {
			v.Version = value.Registry.Selector.Value
			v.Registry, v.Distribution = "", ""
		} else {
			v.Release = value.Registry.Selector.Value
		}
	}
	return v
}

func targetIntentEdits(previous, wanted environment.Requirements) []manifestedit.TargetEdit {
	var edits []manifestedit.TargetEdit
	targets := map[string]bool{}
	for target := range previous.Targets {
		targets[target] = true
	}
	for target := range wanted.Targets {
		targets[target] = true
	}
	names := make([]string, 0, len(targets))
	for target := range targets {
		names = append(names, target)
	}
	sort.Strings(names)
	for _, target := range names {
		old, oldOK := previous.Targets[target]
		value, ok := wanted.Targets[target]
		if oldOK && ok && reflect.DeepEqual(old, value) {
			continue
		}
		edits = append(edits, manifestedit.TargetEdit{Name: target, Aliases: value, Remove: !ok})
	}

	return edits
}
