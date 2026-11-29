package managementstate

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/cli/internal/agentpluginscli/management"
)

func TestObservationSerializedSizeBoundary(t *testing.T) {
	_, record := baselineObservation(t)
	store, err := NewStore(t.TempDir(), record.EnvironmentID)
	if err != nil {
		t.Fatal(err)
	}
	initial, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	// Fingerprint is an ASCII string; adding N characters adds exactly N
	// bytes to the JSON without changing the independently validated identity.
	record.Fingerprint += strings.Repeat("x", management.RecordBytesLimit-len(initial)-1)
	if err := store.Save(record); err != nil {
		t.Fatal(err)
	}
	path := store.path(record.Operation.RequestId)
	before, err := os.ReadFile(path)
	if err != nil || len(before) != management.RecordBytesLimit {
		t.Fatalf("boundary record: size=%d err=%v", len(before), err)
	}
	got, err := store.ByRequest(record.Operation.RequestId)
	if err != nil || got == nil || got.Fingerprint != record.Fingerprint {
		t.Fatalf("boundary record did not round-trip: %v", err)
	}
	list, err := store.List()
	if err != nil || len(list) != 1 || list[0].Fingerprint != record.Fingerprint {
		t.Fatalf("boundary record absent from history: %v", err)
	}
	record.Fingerprint += "x"
	if err := store.Save(record); err == nil {
		t.Fatal("oversized record was accepted")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("oversized replacement damaged valid history", err)
	}
}
