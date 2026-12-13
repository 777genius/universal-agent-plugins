package shared

import (
	"encoding/json"
	"strings"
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

func TestMarshalIndentJSONKeepsNestedRawMessagesUnescaped(t *testing.T) {
	t.Parallel()
	nested, err := MarshalJSONUnescaped(map[string]json.RawMessage{"allowedTools": json.RawMessage(`["Bash(make && make test)"]`)})
	if err != nil {
		t.Fatal(err)
	}
	got, err := MarshalIndentJSON(map[string]json.RawMessage{"projects": nested})
	if err != nil {
		t.Fatal(err)
	}
	if want := "\"Bash(make && make test)\""; !strings.Contains(string(got), want) {
		t.Fatalf("got %s, want it to contain %s", got, want)
	}
}
