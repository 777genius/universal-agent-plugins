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

// Recreate the exact historical writer bug without using the fixed Save path.
// A reader must regain access to the history, while new writes stay capped.
func TestObservationLegacyOneByteOverflowRemainsReadable(t *testing.T) {
	_, record := baselineObservation(t)
	store, err := NewStore(t.TempDir(), record.EnvironmentID)
	if err != nil {
		t.Fatal(err)
	}
	initial, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	record.Fingerprint += strings.Repeat("x", management.RecordBytesLimit-len(initial))
	legacy, err := json.Marshal(record)
	if err != nil || len(legacy) != management.RecordBytesLimit {
		t.Fatalf("invalid legacy fixture size: %d %v", len(legacy), err)
	}
	legacy = append(legacy, '\n')
	if err := store.ensureDirectory(); err != nil {
		t.Fatal(err)
	}
	path := store.path(record.Operation.RequestId)
	if err := os.WriteFile(path, legacy, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := store.ByRequest(record.Operation.RequestId)
	if err != nil || got == nil || got.Fingerprint != record.Fingerprint {
		t.Fatalf("legacy observation not readable: %v", err)
	}
	list, err := store.List()
	if err != nil || len(list) != 1 || list[0].Fingerprint != record.Fingerprint {
		t.Fatalf("legacy history not readable: %v", err)
	}
	if err := store.Save(record); err == nil {
		t.Fatal("new writer admitted oversized legacy record")
	}
	current, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(current, legacy) {
		t.Fatalf("refused write changed legacy history: %v", err)
	}

	// One extra byte is compatibility for the old canonical serializer only.
	// A different trailing byte or a second extra byte must not be admitted.
	for _, body := range [][]byte{
		append(append([]byte{}, legacy[:len(legacy)-1]...), ' '),
		append(append([]byte{}, legacy...), '\n'),
	} {
		if err := os.WriteFile(path, body, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := store.List(); err == nil {
			t.Fatal("noncanonical oversized history accepted")
		}
	}
	record.Fingerprint = record.Fingerprint[:len(record.Fingerprint)-1]
	if err := store.Save(record); err != nil {
		t.Fatalf("valid replacement after legacy read: %v", err)
	}
	if _, err := store.List(); err != nil {
		t.Fatalf("new history unreadable: %v", err)
	}
}
