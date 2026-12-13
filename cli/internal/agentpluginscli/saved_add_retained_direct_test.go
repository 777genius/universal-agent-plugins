package agentpluginscli

import (
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/environment"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/sourcespec"
)

func TestPinExistingDirectSourceRetainsExactCoordinates(t *testing.T) {
	sha, checksum := strings.Repeat("a", 40), strings.Repeat("b", 64)
	for _, tc := range []struct {
		name, input string
		recorded    domain.SourceBinding
		wantError   bool
	}{
		{name: "archive moving URL", input: "https://packages.test/demo.zip",
			recorded: domain.SourceBinding{SourceKind: "archive", SourceURL: "https://packages.test/demo.zip", ArchiveSHA256: checksum}},
		{name: "archive different explicit checksum", input: "https://packages.test/demo.zip#sha256=" + strings.Repeat("c", 64), wantError: true,
			recorded: domain.SourceBinding{SourceKind: "archive", SourceURL: "https://packages.test/demo.zip", ArchiveSHA256: checksum}},
		{name: "Git default", input: "https://git.test/demo.git",
			recorded: domain.SourceBinding{SourceKind: "git", SourceURL: "https://git.test/demo.git", ResolvedRevision: sha}},
		{name: "Git discovered path", input: "https://git.test/demo.git#main",
			recorded: domain.SourceBinding{SourceKind: "git", SourceURL: "https://git.test/demo.git", RequestedSource: "https://git.test/demo.git#main", PackageSubpath: "nested/demo", ResolvedRevision: sha}},
		{name: "Git explicit different path", input: "https://git.test/demo.git#main//other", wantError: true,
			recorded: domain.SourceBinding{SourceKind: "git", SourceURL: "https://git.test/demo.git", RequestedSource: "https://git.test/demo.git#main", PackageSubpath: "nested/demo", ResolvedRevision: sha}},
		{name: "Git different explicit commit", input: "https://git.test/demo.git#" + strings.Repeat("c", 40), wantError: true,
			recorded: domain.SourceBinding{SourceKind: "git", SourceURL: "https://git.test/demo.git", ResolvedRevision: sha}},
		{name: "different endpoint", input: "https://other.test/demo.zip", wantError: true,
			recorded: domain.SourceBinding{SourceKind: "archive", SourceURL: "https://packages.test/demo.zip", ArchiveSHA256: checksum}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			spec, err := sourcespec.Parse(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			got, err := pinExistingDirectSource(spec, tc.recorded)
			if tc.wantError {
				if err == nil {
					t.Fatal("different source or immutable revision was accepted")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.Archive != nil && (got.Archive.SHA256 != checksum || got.Archive.URL != spec.Archive.URL || spec.Archive.SHA256 != "") {
				t.Fatal("archive did not preserve exact immutable pin and input ownership")
			}
			if got.Git != nil && (got.Git.Commit != sha || got.Git.Ref != "" || got.Git.URL != spec.Git.URL || got.Git.Path != tc.recorded.PackageSubpath || spec.Git.Commit != "") {
				t.Fatal("Git did not preserve exact immutable pin and input ownership")
			}
		})
	}
}

func TestRetainDirectAddIntentKeepsMovingRequestAndExactPin(t *testing.T) {
	sha, checksum := strings.Repeat("a", 40), strings.Repeat("b", 64)
	old := &domain.Installation{
		Source:  domain.SourceBinding{TreeDigest: "tree"},
		Package: domain.PackageBinding{ManifestDigest: "manifest"},
	}
	for _, raw := range []string{"https://git.test/demo.git", "https://git.test/demo.git#main", "https://packages.test/demo.zip"} {
		t.Run(raw, func(t *testing.T) {
			spec, err := sourcespec.Parse(raw)
			if err != nil {
				t.Fatal(err)
			}
			requested := directRequirement(spec)
			result := directPackage{loaded: loadedPackage{envelope: domain.PackageEnvelope{TreeDigest: "tree", ManifestDigest: "manifest"}}}
			if requested.Git != nil {
				source := *requested.Git
				source.Selector = environment.Selector{Kind: environment.SelectorCommit, Value: sha}
				result.requirement.Git = &source
				result.pin.Source.Git = &environment.LockedGitSource{URL: source.URL, Commit: sha, Requested: source.Selector}
			} else {
				source := *requested.Archive
				source.SHA256 = checksum
				result.requirement.Archive = &source
				result.pin.Source.Archive = &environment.LockedArchiveSource{URL: source.URL, SHA256: checksum, RequestedSHA256: checksum}
			}
			if err := retainDirectAddIntent(&result, requested, old); err != nil {
				t.Fatal(err)
			}
			if requested.RequestedSelector() != result.requirement.RequestedSelector() {
				t.Fatal("requested intent was silently pinned")
			}
			if pin := result.pin.Source.Git; pin != nil && (pin.Commit != sha || pin.Requested != requested.Git.Selector) {
				t.Fatal("Git pin or requested selector changed")
			}
			if pin := result.pin.Source.Archive; pin != nil && (pin.SHA256 != checksum || pin.RequestedSHA256 != requested.Archive.SHA256) {
				t.Fatal("archive pin or requested checksum changed")
			}
			result.loaded.envelope.TreeDigest = "changed"
			if err := retainDirectAddIntent(&result, requested, old); err == nil {
				t.Fatal("different acquired bytes were accepted")
			}
		})
	}
}
