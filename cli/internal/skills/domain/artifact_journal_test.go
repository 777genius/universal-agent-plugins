package domain

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestArtifactJournalRequiresOriginalSeal(t *testing.T) {
	object := &ArtifactObject{FileID: "file-1", SHA256: strings.Repeat("a", 64)}
	journal := ArtifactJournal{Version: 1, RootID: "root", StageName: ArtifactStagePrefix + strings.Repeat("a", 32), StageID: "stage", Entries: []ArtifactTransition{
		{Path: "commands/demo.md", RootID: "root", ParentID: "parent", After: object},
	}}
	body, seal, err := EncodeArtifactJournal(journal)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeArtifactJournal(body, journal.RootID, seal)
	if err != nil || !reflect.DeepEqual(decoded, journal) {
		t.Fatalf("round trip: %+v %v", decoded, err)
	}
	for _, tc := range []struct {
		name         string
		body         []byte
		root, digest string
	}{
		{"changed bytes", bytes.Replace(body, []byte("file-1"), []byte("file-2"), 1), journal.RootID, seal},
		{"wrong root", body, "other", seal},
		{"missing seal", body, journal.RootID, ""},
		{"oversized", make([]byte, MaxArtifactJournalBytes+1), journal.RootID, seal},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := DecodeArtifactJournal(tc.body, tc.root, tc.digest); err == nil {
				t.Fatal("detached journal accepted")
			}
		})
	}
	duplicate := bytes.Replace(body, []byte(`"schema_version":1`), []byte(`"schema_version":1,"schema_version":1`), 1)
	if _, err := DecodeArtifactJournal(duplicate, journal.RootID, fmt.Sprintf("%x", sha256.Sum256(duplicate))); err == nil {
		t.Fatal("noncanonical journal accepted")
	}
}

func TestArtifactJournalRefusesAliasedAuthority(t *testing.T) {
	object := &ArtifactObject{FileID: "file-1", SHA256: strings.Repeat("a", 64)}
	original := ArtifactTransition{Path: "commands/demo.md", RootID: "root", ParentID: "parent", After: object}
	for _, tc := range []struct {
		name   string
		mutate func(*ArtifactJournal)
	}{
		{"wrong stage name", func(j *ArtifactJournal) { j.StageName = "commands" }},
		{"stage is root", func(j *ArtifactJournal) { j.StageID = j.RootID }},
		{"stage is parent", func(j *ArtifactJournal) { j.StageID = j.Entries[0].ParentID }},
		{"different root", func(j *ArtifactJournal) { j.Entries[0].RootID = "other" }},
		{"object alias", func(j *ArtifactJournal) {
			other := original
			other.Path = "commands/other.md"
			j.Entries = append(j.Entries, other)
		}},
		{"case alias", func(j *ArtifactJournal) {
			other := original
			other.Path = "commands/Demo.md"
			other.After = &ArtifactObject{FileID: "file-2", SHA256: object.SHA256}
			j.Entries = append([]ArtifactTransition{other}, j.Entries...)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			journal := ArtifactJournal{Version: 1, RootID: "root", StageName: ArtifactStagePrefix + strings.Repeat("a", 32), StageID: "stage", Entries: []ArtifactTransition{original}}
			tc.mutate(&journal)
			if _, _, err := EncodeArtifactJournal(journal); err == nil {
				t.Fatal("invalid journal accepted")
			}
		})
	}
}
