package domain

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sort"
)

const (
	MaxArtifactReceiptBytes   = 2 << 20
	maxArtifactReceiptEntries = 1024
	maxArtifactReceiptPath    = 4096
	artifactReceiptVersion    = 1
)

type artifactReceiptDocument struct {
	Version int             `json:"schema_version"`
	RootID  string          `json:"root_id"`
	Entries []ArtifactFacts `json:"entries"`
}

// ValidateArtifactInventory rejects inconsistent ownership records even when
// a particular target is unselected. Receipt facts are not a filesystem proof.
func ValidateArtifactInventory(rootID string, records map[string]ArtifactFacts) error {
	if !artifactIdentity(rootID) || len(records) > maxArtifactReceiptEntries {
		return fmt.Errorf("invalid artifact receipt root or inventory size")
	}
	paths := make(map[string]string, len(records))
	objects := make(map[string]string, len(records))
	for path, facts := range records {
		if err := validateArtifactReceipt(rootID, path, facts, paths, objects); err != nil {
			return err
		}
	}
	return nil
}

func validateArtifactReceipt(rootID, path string, facts ArtifactFacts, paths, objects map[string]string) error {
	canonical, err := CanonicalArtifactPath(path)
	if err != nil || canonical != path || len(path) > maxArtifactReceiptPath || facts.RootID != rootID {
		return fmt.Errorf("artifact receipt path or root differs from its inventory")
	}
	if err := validateArtifactFacts(canonical, &facts); err != nil {
		return err
	}
	if err := claimArtifactPath(paths, canonical); err != nil {
		return err
	}
	if previous, found := objects[facts.FileID]; found {
		return fmt.Errorf("artifact receipts %q and %q share a physical object", previous, canonical)
	}
	objects[facts.FileID] = canonical
	return nil
}

// EncodeArtifactInventory returns the sole canonical v1 representation and
// its independent content digest. The caller must durably anchor that digest
// and the original receipt file identity before publishing a state decision.
func EncodeArtifactInventory(rootID string, records map[string]ArtifactFacts) ([]byte, string, error) {
	if err := ValidateArtifactInventory(rootID, records); err != nil {
		return nil, "", err
	}
	entries := make([]ArtifactFacts, 0, len(records))
	for _, facts := range records {
		entries = append(entries, facts)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Path < entries[j].Path })
	body, err := json.Marshal(artifactReceiptDocument{Version: artifactReceiptVersion, RootID: rootID, Entries: entries})
	if err != nil {
		return nil, "", err
	}
	if len(body) > MaxArtifactReceiptBytes {
		return nil, "", fmt.Errorf("artifact receipt byte limit exceeded")
	}
	return body, fmt.Sprintf("%x", sha256.Sum256(body)), nil
}

// DecodeArtifactInventory requires an expected digest supplied by independently
// retained state, never a digest calculated from the receipt being admitted.
// A canonical round trip rejects duplicate/unknown fields, order aliases,
// invalid UTF-8 repairs, trailing data, and noncanonical encodings.
func DecodeArtifactInventory(body []byte, rootID, expectedDigest string) (map[string]ArtifactFacts, error) {
	if len(body) == 0 || len(body) > MaxArtifactReceiptBytes || expectedDigest != fmt.Sprintf("%x", sha256.Sum256(body)) {
		return nil, fmt.Errorf("artifact receipt byte limit or sealed digest differs")
	}
	var document artifactReceiptDocument
	if err := json.Unmarshal(body, &document); err != nil {
		return nil, err
	}
	if document.Version != artifactReceiptVersion || document.RootID != rootID || len(document.Entries) > maxArtifactReceiptEntries {
		return nil, fmt.Errorf("artifact receipt schema, root or inventory size differs")
	}
	records := make(map[string]ArtifactFacts, len(document.Entries))
	for _, facts := range document.Entries {
		if _, found := records[facts.Path]; found {
			return nil, fmt.Errorf("duplicate artifact receipt %q", facts.Path)
		}
		records[facts.Path] = facts
	}
	canonical, _, err := EncodeArtifactInventory(rootID, records)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(body, canonical) {
		return nil, fmt.Errorf("artifact receipt is not in canonical form")
	}
	return records, nil
}
