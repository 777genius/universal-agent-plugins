package domain

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func receiptTestFacts(path, file string) ArtifactFacts {
	return ArtifactFacts{Path: path, RootID: "root-1", ParentID: "parent-1", FileID: file, SHA256: strings.Repeat("a", 64)}
}

func TestArtifactReceiptInventoryRoundTrip(t *testing.T) {
	a, b := receiptTestFacts("commands/a.md", "file-1"), receiptTestFacts("commands/b.md", "file-2")
	first := map[string]ArtifactFacts{a.Path: a, b.Path: b}
	second := map[string]ArtifactFacts{b.Path: b, a.Path: a}
	body, digest, err := EncodeArtifactInventory("root-1", first)
	if err != nil {
		t.Fatal(err)
	}
	other, otherDigest, err := EncodeArtifactInventory("root-1", second)
	if err != nil || !bytes.Equal(body, other) || digest != otherDigest {
		t.Fatal("inventory is not canonical", err)
	}
	decoded, err := DecodeArtifactInventory(body, "root-1", digest)
	if err != nil || !reflect.DeepEqual(decoded, first) {
		t.Fatalf("round trip: %+v %v", decoded, err)
	}
	decoded[a.Path] = b
	if first[a.Path] != a {
		t.Fatal("decoded receipt changed original")
	}
	empty, emptyDigest, err := EncodeArtifactInventory("root-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if result, err := DecodeArtifactInventory(empty, "root-1", emptyDigest); err != nil || len(result) != 0 {
		t.Fatal(result, err)
	}
}

func TestArtifactReceiptInventoryRefusesDetachedOrAmbiguousFacts(t *testing.T) {
	a := receiptTestFacts("commands/a.md", "file-1")
	for _, tc := range []struct {
		name    string
		records map[string]ArtifactFacts
	}{
		{"key differs", map[string]ArtifactFacts{"commands/b.md": a}},
		{"different root", map[string]ArtifactFacts{a.Path: func() ArtifactFacts { f := a; f.RootID = "root-2"; return f }()}},
		{"case alias", map[string]ArtifactFacts{a.Path: a, "commands/A.md": receiptTestFacts("commands/A.md", "file-2")}},
		{"physical alias", map[string]ArtifactFacts{a.Path: a, "commands/b.md": receiptTestFacts("commands/b.md", a.FileID)}},
		{"invalid path", map[string]ArtifactFacts{"../other.md": receiptTestFacts("../other.md", "file-2")}},
		{"invalid digest", map[string]ArtifactFacts{a.Path: func() ArtifactFacts { f := a; f.SHA256 = "invalid"; return f }()}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if body, digest, err := EncodeArtifactInventory("root-1", tc.records); err == nil || body != nil || digest != "" {
				t.Fatalf("invalid inventory encoded: %q %s %v", body, digest, err)
			}
		})
	}
}

func TestArtifactReceiptInventoryRequiresIndependentSeal(t *testing.T) {
	a := receiptTestFacts("commands/a.md", "file-1")
	body, digest, err := EncodeArtifactInventory("root-1", map[string]ArtifactFacts{a.Path: a})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name         string
		body         []byte
		root, digest string
	}{
		{"wrong digest", body, "root-1", strings.Repeat("b", 64)},
		{"wrong root", body, "root-2", digest},
		{"changed bytes", bytes.Replace(body, []byte("file-1"), []byte("file-2"), 1), "root-1", digest},
		{"missing seal", body, "root-1", ""},
		{"too large", make([]byte, MaxArtifactReceiptBytes+1), "root-1", digest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if records, err := DecodeArtifactInventory(tc.body, tc.root, tc.digest); err == nil || records != nil {
				t.Fatal("unsealed inventory accepted", err)
			}
		})
	}
}

func TestArtifactReceiptInventoryRejectsNoncanonicalDocuments(t *testing.T) {
	a := receiptTestFacts("commands/a.md", "file-1")
	body, _, err := EncodeArtifactInventory("root-1", map[string]ArtifactFacts{a.Path: a})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		body []byte
	}{
		{"duplicate field", bytes.Replace(body, []byte(`"schema_version":1`), []byte(`"schema_version":1,"schema_version":1`), 1)},
		{"unknown field", bytes.Replace(body, []byte(`"schema_version":1`), []byte(`"schema_version":1,"extra":0`), 1)},
		{"case alias field", bytes.Replace(body, []byte(`"root_id"`), []byte(`"ROOT_ID"`), 1)},
		{"whitespace", append(append([]byte(nil), body...), ' ')},
		{"trailing JSON", append(append([]byte(nil), body...), []byte(`{}`)...)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Structural admission is tested even with a correctly calculated
			// fixture seal. Production must obtain the seal independently.
			seal := fmt.Sprintf("%x", sha256.Sum256(tc.body))
			if records, err := DecodeArtifactInventory(tc.body, "root-1", seal); err == nil || records != nil {
				t.Fatal("noncanonical inventory accepted", err)
			}
		})
	}
}

func TestPlanArtifactMutationsRefusesUnselectedReceiptAlias(t *testing.T) {
	const requested = "commands/demo.md"
	owned := receiptTestFacts("commands/Demo.md", "file-1")
	steps, err := PlanArtifactMutations([]Artifact{{RelPath: requested, Content: []byte("new")}}, nil,
		map[string]ArtifactFacts{owned.Path: owned}, map[string]*ArtifactFacts{requested: nil})
	if err == nil || steps != nil {
		t.Fatalf("recorded case alias accepted: %+v, %v", steps, err)
	}
}
