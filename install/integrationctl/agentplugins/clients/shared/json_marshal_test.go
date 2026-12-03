package shared

import (
	"encoding/json"
	"testing"
)

func TestMarshalIndentJSONKeepsShellOperatorsReadable(t *testing.T) {
	t.Parallel()
	doc := map[string]json.RawMessage{"hook": json.RawMessage(`{"command":"make && echo <ok>"}`), "b": json.RawMessage(`1`)}
	got, err := MarshalIndentJSON(doc)
	if err != nil {
		t.Fatal(err)
	}
	want := "{\n  \"b\": 1,\n  \"hook\": {\n    \"command\": \"make && echo <ok>\"\n  }\n}"
	if string(got) != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
