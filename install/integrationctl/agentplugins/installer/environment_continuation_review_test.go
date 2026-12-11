package installer

import (
	"errors"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

func TestContinuationReviewRejectsDifferentAuthority(t *testing.T) {
	engine := &Engine{}
	handle := &PreparedContinuation{
		engine: engine, projected: &Engine{},
		request: ContinuationRequest{EnvironmentID: "user-default", Alias: "demo", SourceKey: "directory:demo", Targets: []string{"claude", "codex", "cursor"}},
		snapshot: domain.PackageSnapshot{
			TreeDigest: "tree",
			Source:     domain.SourceIdentity{ResolvedRevision: "commit"},
			Directory:  &domain.DirectoryOrigin{ProductID: "demo", DistributionID: "demo", FeedID: "feed", DesiredReleaseSequence: 1},
		},
		envelope: domain.PackageEnvelope{ManifestDigest: "manifest"},
	}
	review := ContinuationReview{
		EnvironmentID: "user-default", Alias: "demo", SourceKey: "directory:demo",
		TreeDigest: "tree", ManifestDigest: "manifest", Revision: "commit",
		ProductID: "demo", DistributionID: "demo", FeedID: "feed", ReleaseSequence: 1,
		Targets: []string{"cursor", "codex", "claude"},
	}
	if err := engine.ValidateContinuationReview(handle, review); err != nil {
		t.Fatalf("exact review refused: %v", err)
	}
	for name, change := range map[string]func(*ContinuationReview){
		"environment":  func(r *ContinuationReview) { r.EnvironmentID = "other" },
		"alias":        func(r *ContinuationReview) { r.Alias = "other" },
		"source":       func(r *ContinuationReview) { r.SourceKey = "directory:other" },
		"tree":         func(r *ContinuationReview) { r.TreeDigest = "other" },
		"manifest":     func(r *ContinuationReview) { r.ManifestDigest = "other" },
		"revision":     func(r *ContinuationReview) { r.Revision = "other" },
		"feed":         func(r *ContinuationReview) { r.FeedID = "other" },
		"product":      func(r *ContinuationReview) { r.ProductID = "other" },
		"distribution": func(r *ContinuationReview) { r.DistributionID = "other" },
		"release":      func(r *ContinuationReview) { r.ReleaseSequence++ },
		"targets":      func(r *ContinuationReview) { r.Targets = []string{"claude", "codex"} },
	} {
		t.Run(name, func(t *testing.T) {
			other := review
			change(&other)
			if err := engine.ValidateContinuationReview(handle, other); !errors.Is(err, ErrPlanChanged) {
				t.Fatalf("different review accepted: %v", err)
			}
		})
	}
	if err := (&Engine{}).ValidateContinuationReview(handle, review); !errors.Is(err, ErrInvalidHandle) {
		t.Fatalf("foreign engine accepted: %v", err)
	}
	handle.closed = true
	if err := engine.ValidateContinuationReview(handle, review); !errors.Is(err, ErrInvalidHandle) {
		t.Fatalf("closed handle accepted: %v", err)
	}
}
