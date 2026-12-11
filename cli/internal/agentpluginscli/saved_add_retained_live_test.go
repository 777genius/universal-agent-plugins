package agentpluginscli

import (
	"reflect"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
)

// Existing public imperative installation is the seed. The directory bundle
// and agent detection are deterministic fixtures, not live vendor evidence.
func TestSavedAddResolvesLiveDirectoryPinBeforeNewerRelease(t *testing.T) {
	targets := []domain.ClientID{domain.ClientGemini}
	rollout := newRolloutDirectoryFixture(t, targets, targets)
	dependencyRun(t, rollout.cli, "add", "rollout-demo", "--no-save", "--target", "gemini", "--format", "json")
	before, err := rollout.cli.store.Load()
	if err != nil || len(before.Installations) != 1 || len(before.EnvironmentReceipts) != 0 {
		t.Fatalf("invalid imperative seed: %+v %v", before, err)
	}
	rollout.publishV2()
	rollout.directory.bundle.Snapshot.Sequence++
	rollout.acquirer.revisionCalls = map[string]int{}
	loaded, err := loadSavedAddPackage(t.Context(), rollout.cli.app, "rollout-demo", targets, nil, environment.Requirement{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := loaded.cleanup(); err != nil {
			t.Error(err)
		}
	}()
	if loaded.directorySelection == nil || loaded.directorySelection.ReleaseSequence != 1 ||
		loaded.envelope.Source.ResolvedRevision != rollout.v1.revision || loaded.envelope.TreeDigest != rollout.v1.tree ||
		rollout.acquirer.revisionCalls[rollout.v2.revision] != 0 {
		t.Fatal("saved add selected a different Directory release")
	}
	after, err := rollout.cli.store.Load()
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("pin resolution changed installed state")
	}
}

func TestSavedLiveDirectorySelectionLeavesUnprovedStateToExistingGuards(t *testing.T) {
	targets := []domain.ClientID{domain.ClientGemini}
	rollout := newRolloutDirectoryFixture(t, targets, targets)
	dependencyRun(t, rollout.cli, "add", "rollout-demo", "--no-save", "--target", "gemini", "--format", "json")
	state, err := rollout.cli.store.Load()
	if err != nil || len(state.Installations) != 1 {
		t.Fatalf("invalid imperative seed: %+v %v", state, err)
	}
	installation := state.Installations[0]
	request := packageResolutionRequest{Operation: domain.DirectoryInstall, RetainSavedLive: true, Targets: targets}
	snapshot := rollout.directory.bundle.Snapshot
	feed := directoryFeedForClient(rollout.cli.app.DirectoryClient)
	for _, tc := range []struct {
		name, selector, feed string
		scope                domain.InstallScope
		owner                bool
	}{
		{name: "current owner", selector: "rollout-demo", feed: feed, scope: domain.ScopeUser, owner: true},
		{name: "different scope", selector: "rollout-demo", feed: feed, scope: domain.ScopeProject},
		{name: "different feed", selector: "rollout-demo", feed: "other-feed", scope: domain.ScopeUser},
		{name: "unknown source", selector: "missing", feed: feed, scope: domain.ScopeUser},
	} {
		t.Run(tc.name, func(t *testing.T) {
			copyState := state
			if tc.owner {
				copyState.EnvironmentReceipts = []domain.EnvironmentReceipt{{InstallationID: installation.InstallationID, EnvironmentID: "another-environment"}}
			}
			got, err := retainSavedLiveDirectoryRelease(snapshot, copyState, tc.selector, tc.scope, tc.feed, request)
			if err != nil || got.Recorded != nil || got.Operation != domain.DirectoryInstall {
				t.Fatalf("unproved source became a retained candidate: %+v %v", got, err)
			}
		})
	}
}
