package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ArtifactFacts records the independent identities and content of one
// artifact. The filesystem adapter must establish these facts from held,
// verified objects. Decoding a receipt is not an ownership observation.
type ArtifactFacts struct {
	Path     string `json:"path"`
	RootID   string `json:"root_id"`
	ParentID string `json:"parent_id"`
	FileID   string `json:"file_id"`
	SHA256   string `json:"sha256"`
}

type ArtifactMutation string

const (
	ArtifactUnchanged ArtifactMutation = "unchanged"
	ArtifactCreate    ArtifactMutation = "create"
	ArtifactReplace   ArtifactMutation = "replace"
	ArtifactRemove    ArtifactMutation = "remove"
)

// DecideArtifactMutation is the receipt-based decision for one validated
// destination. A nil observation means the adapter established absence; an
// unknown or failed observation must not be represented as absence. A nil
// desired artifact means stale. An unchanged foreign file never grants custody.
// This policy does not acquire locks, pin paths, or authorize a filesystem effect.
func DecideArtifactMutation(rel string, desired *Artifact, recorded, observed *ArtifactFacts) (ArtifactMutation, error) {
	canonical, err := CanonicalArtifactPath(rel)
	if err != nil {
		return "", err
	}
	if err := validateArtifactFacts(canonical, recorded); err != nil {
		return "", err
	}
	if err := validateArtifactFacts(canonical, observed); err != nil {
		return "", err
	}
	var digest string
	if desired != nil {
		path, err := CanonicalArtifactPath(desired.RelPath)
		if err != nil || path != canonical {
			return "", fmt.Errorf("desired artifact path differs from %q", canonical)
		}
		digest = fmt.Sprintf("%x", sha256.Sum256(desired.Content))
	}
	if recorded != nil {
		if observed == nil || *recorded != *observed {
			return "", fmt.Errorf("recorded artifact authority changed: %q", canonical)
		}
		if desired == nil {
			return ArtifactRemove, nil
		}
		if observed.SHA256 != digest {
			return ArtifactReplace, nil
		}
		return ArtifactUnchanged, nil
	}
	if desired == nil {
		return ArtifactUnchanged, nil
	}
	if observed == nil {
		return ArtifactCreate, nil
	}
	if observed.SHA256 == digest {
		return ArtifactUnchanged, nil
	}
	return "", fmt.Errorf("refusing to replace unowned artifact %q", canonical)
}

func validateArtifactFacts(canonical string, facts *ArtifactFacts) error {
	if facts == nil {
		return nil
	}
	if facts.Path != canonical || !artifactIdentity(facts.RootID) || !artifactIdentity(facts.ParentID) || !artifactIdentity(facts.FileID) {
		return fmt.Errorf("invalid artifact identity for %q", canonical)
	}
	if len(facts.SHA256) != sha256.Size*2 {
		return fmt.Errorf("invalid artifact content digest for %q", canonical)
	}
	digest, err := hex.DecodeString(facts.SHA256)
	if err != nil || len(digest) != sha256.Size || facts.SHA256 != hex.EncodeToString(digest) {
		return fmt.Errorf("invalid artifact content digest for %q", canonical)
	}
	return nil
}

func artifactIdentity(id string) bool {
	return len(id) > 0 && len(id) <= 256 && strings.TrimSpace(id) == id && utf8.ValidString(id) && strings.IndexFunc(id, unicode.IsControl) < 0
}
