package agentpluginscli

import (
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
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
			if got.Git != nil && (got.Git.Commit != sha || got.Git.Ref != "" || got.Git.URL != spec.Git.URL || spec.Git.Commit != "") {
				t.Fatal("Git did not preserve exact immutable pin and input ownership")
			}
		})
	}
}
