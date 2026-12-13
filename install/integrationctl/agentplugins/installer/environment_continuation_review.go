package installer

import "slices"

// ContinuationReview contains the portable identity selected by the reviewed
// environment change. It conveys no state, filesystem or mutation authority.
type ContinuationReview struct {
	EnvironmentID, Alias, SourceKey      string
	TreeDigest, ManifestDigest, Revision string
	ProductID, DistributionID, FeedID    string
	ReleaseSequence                      uint64
	Targets                              []string
}

// ValidateContinuationReview binds a sealed handle to the exact reviewed
// environment and immutable pin before the host publishes its intent.
func (e *Engine) ValidateContinuationReview(p *PreparedContinuation, review ContinuationReview) error {
	if p == nil || p.engine != e || e == nil {
		return ErrInvalidHandle
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed || p.projected == nil {
		return ErrInvalidHandle
	}
	targets := slices.Clone(review.Targets)
	slices.Sort(targets)
	if review.EnvironmentID != p.request.EnvironmentID || review.Alias != p.request.Alias ||
		review.SourceKey != p.request.SourceKey || review.TreeDigest != p.snapshot.TreeDigest ||
		review.ManifestDigest != p.envelope.ManifestDigest || review.Revision != p.snapshot.Source.ResolvedRevision ||
		!slices.Equal(targets, p.request.Targets) || !p.matchesReviewedDirectory(review) {
		return ErrPlanChanged
	}
	return nil
}

func (p *PreparedContinuation) matchesReviewedDirectory(review ContinuationReview) bool {
	directory := p.snapshot.Directory
	if directory == nil {
		return review.ProductID == "" && review.DistributionID == "" && review.FeedID == "" && review.ReleaseSequence == 0
	}
	return review.ProductID == directory.ProductID && review.DistributionID == directory.DistributionID &&
		review.FeedID == directory.FeedID && review.ReleaseSequence == directory.DesiredReleaseSequence
}
