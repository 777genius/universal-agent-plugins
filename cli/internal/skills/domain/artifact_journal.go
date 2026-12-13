package domain

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

const ArtifactStagePrefix = ".uap-skills-stage-"
const MaxArtifactJournalBytes = 4 << 20

// ArtifactJournal is the immutable prepared file-move intent. Its authenticated
// reference and the commit/rollback decision belong to the separate durable
// state authority. The journal cannot grant itself authority or select commit.
// Parent directories must have been admitted by the directory transaction.
type ArtifactJournal struct {
	Version   int                  `json:"schema_version"`
	RootID    string               `json:"root_id"`
	StageName string               `json:"stage_name"`
	StageID   string               `json:"stage_id"`
	Entries   []ArtifactTransition `json:"entries"`
}

func (journal ArtifactJournal) Validate() error {
	if journal.Version != 1 || !artifactIdentity(journal.RootID) || !artifactIdentity(journal.StageID) || journal.StageID == journal.RootID || !validArtifactStageName(journal.StageName) {
		return fmt.Errorf("invalid artifact journal authority")
	}
	if len(journal.Entries) == 0 || len(journal.Entries) > maxArtifactReceiptEntries {
		return fmt.Errorf("invalid artifact journal entry count")
	}
	paths := make(map[string]string, len(journal.Entries))
	objects := make(map[string]string, len(journal.Entries)*2)
	for index, entry := range journal.Entries {
		if entry.RootID != journal.RootID || entry.ParentID == journal.StageID || index > 0 && journal.Entries[index-1].Path >= entry.Path {
			return fmt.Errorf("artifact journal path order or parent authority differs")
		}
		if err := entry.Validate(); err != nil {
			return err
		}
		if err := claimArtifactPath(paths, entry.Path); err != nil {
			return err
		}
		for _, object := range []*ArtifactObject{entry.Before, entry.After} {
			if object == nil {
				continue
			}
			if previous, exists := objects[object.FileID]; exists {
				return fmt.Errorf("artifact journal objects %q and %q alias", previous, entry.Path)
			}
			objects[object.FileID] = entry.Path
		}
	}
	return nil
}

func validArtifactStageName(name string) bool {
	if !strings.HasPrefix(name, ArtifactStagePrefix) {
		return false
	}
	suffix := strings.TrimPrefix(name, ArtifactStagePrefix)
	if len(suffix) != 32 {
		return false
	}
	value, err := hex.DecodeString(suffix)
	return err == nil && hex.EncodeToString(value) == suffix
}

func EncodeArtifactJournal(journal ArtifactJournal) ([]byte, string, error) {
	if err := journal.Validate(); err != nil {
		return nil, "", err
	}
	body, err := json.Marshal(journal)
	if err != nil {
		return nil, "", err
	}
	if len(body) > MaxArtifactJournalBytes {
		return nil, "", fmt.Errorf("artifact journal byte limit exceeded")
	}
	return body, fmt.Sprintf("%x", sha256.Sum256(body)), nil
}

func DecodeArtifactJournal(body []byte, rootID, expectedDigest string) (ArtifactJournal, error) {
	if len(body) == 0 || len(body) > MaxArtifactJournalBytes || expectedDigest != fmt.Sprintf("%x", sha256.Sum256(body)) {
		return ArtifactJournal{}, fmt.Errorf("artifact journal sealed digest or byte limit differs")
	}
	var journal ArtifactJournal
	if err := json.Unmarshal(body, &journal); err != nil {
		return ArtifactJournal{}, err
	}
	if journal.RootID != rootID {
		return ArtifactJournal{}, fmt.Errorf("artifact journal belongs to another root")
	}
	canonical, _, err := EncodeArtifactJournal(journal)
	if err != nil {
		return ArtifactJournal{}, err
	}
	if !bytes.Equal(body, canonical) {
		return ArtifactJournal{}, fmt.Errorf("artifact journal encoding is not canonical")
	}
	return journal, nil
}
