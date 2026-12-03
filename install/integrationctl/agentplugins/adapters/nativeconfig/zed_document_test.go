package nativeconfig

import (
	"testing"

	"github.com/tailscale/hujson"
)

// Adding and then removing a Zed entry gives the user's bytes back, with or
// without a trailing comma, and removing a last entry never invents one.
func TestZedEntriesKeepTrailingCommas(t *testing.T) {
	for _, tc := range []struct{ name, body, remove, want string }{
		{name: "trailing comma round trip", body: "{\"a\": 1,\n}", want: "{\"a\": 1,\n}"},
		{name: "no trailing comma round trip", body: "{\"a\": 1\n}", want: "{\"a\": 1\n}"},
		{name: "foreign last entry", body: "{\"a\": 1 /* x */ , \"b\": 2}", remove: "b", want: "{\"a\": 1 /* x */ }"},
		{name: "foreign trailing comma", body: "{\"a\": 1, \"b\": 2,}", remove: "b", want: "{\"a\": 1,}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value, err := hujson.Parse([]byte(tc.body))
			if err != nil {
				t.Fatal(err)
			}
			obj := value.Value.(*hujson.Object)
			if tc.remove == "" {
				added, err := jsonValue(map[string]any{"command": "node"})
				if err != nil {
					t.Fatal(err)
				}
				addZedEntry(obj, "owned", added)
				if value, err = hujson.Parse(value.Pack()); err != nil {
					t.Fatal(err)
				}
				obj, tc.remove = value.Value.(*hujson.Object), "owned"
			}
			removeZedEntry(obj, tc.remove)
			if got := string(value.Pack()); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
