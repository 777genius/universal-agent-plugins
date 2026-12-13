package nativeconfig

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// OpenClaw keeps MCP servers in the nested mcp.servers object of
// openclaw.json. Owned entries land there with an explicit remote transport,
// a hand-written file keeps its comments and foreign servers, and removal
// gives back exactly what was there: with mcp.servers present, and with the
// plain JSON OpenClaw writes itself, where the created objects are pruned.
func TestOpenClawConfigKeepsForeignBytesAndNestsServers(t *testing.T) {
	for name, original := range map[string]string{
		"hand-written":     "{\n  // keep this comment\n  \"gateway\": {\"mode\": \"local\"},\n  \"mcp\": {\n    \"servers\": {\n      \"foreign\": {\"command\": \"keep\", \"args\": [\"x\",],}\n    }\n  },\n}\n",
		"openclaw-written": "{\n  \"meta\": {\n    \"lastTouchedVersion\": \"2026.12.2\"\n  }\n}\n",
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "openclaw.json")
			writeOpenClawConfig(t, path, original)
			servers := map[string]Server{
				"local":  {Type: "stdio", Command: "node", Args: []string{"server.js", "${API_KEY}"}, Env: map[string]string{"MODE": "x"}, CWD: "/pkg"},
				"remote": {Type: "remote", URL: "https://example.test/mcp", Headers: map[string]string{"Authorization": "Bearer ${TOKEN}"}, RemoteTransport: "streamable-http"},
				"events": {Type: "remote", URL: "https://example.test/sse", RemoteTransport: "sse"},
			}
			kernel := New()
			receipts := map[string]Receipt{}
			for name, server := range servers {
				receipt, err := kernel.Apply(Request{Paths: Paths{JSON: path}, Codec: CodecOpenClaw, Action: ActionAdd, Name: name, Server: server})
				if err != nil {
					t.Fatalf("add %s: %v", name, err)
				}
				receipts[name] = receipt
			}
			body := readOpenClawConfig(t, path)
			for _, want := range []string{
				`"local":{"args":["server.js","${API_KEY}"],"command":"node","cwd":"/pkg","env":{"MODE":"x"}}`,
				`"remote":{"headers":{"Authorization":"Bearer ${TOKEN}"},"transport":"streamable-http","url":"https://example.test/mcp"}`,
				`"events":{"transport":"sse","url":"https://example.test/sse"}`,
			} {
				if !strings.Contains(body, want) {
					t.Fatalf("config lacks %q:\n%s", want, body)
				}
			}
			for name, receipt := range receipts {
				if _, err := kernel.Apply(Request{Paths: Paths{JSON: path}, Codec: CodecOpenClaw, Action: ActionRemove, Name: name, Owned: &receipt}); err != nil {
					t.Fatalf("remove %s: %v", name, err)
				}
			}
			if got := readOpenClawConfig(t, path); got != original {
				t.Fatalf("removal changed the config:\n%s", got)
			}
		})
	}
}

// JSON5 syntax the editor cannot keep byte for byte, and MCP settings an
// $include file supplies, are refused before anything is written.
func TestOpenClawConfigRefusesWhatItCannotEditSafely(t *testing.T) {
	server := Server{Type: "stdio", Command: "node"}
	for name, original := range map[string]string{
		"unquoted keys":   "{\n  mcp: { servers: {} },\n}\n",
		"single quotes":   "{\"agents\": {\"defaults\": {\"workspace\": '~/w'}}}\n",
		"root include":    "{\"$include\": \"./base.json5\"}\n",
		"mcp include":     "{\"mcp\": {\"$include\": \"./mcp.json5\"}}\n",
		"servers include": "{\"mcp\": {\"servers\": {\"$include\": \"./servers.json5\"}}}\n",
	} {
		path := filepath.Join(t.TempDir(), "openclaw.json")
		writeOpenClawConfig(t, path, original)
		_, err := New().Apply(Request{Paths: Paths{JSON: path}, Codec: CodecOpenClaw, Action: ActionAdd, Name: "local", Server: server})
		if err == nil || strings.Contains(name, "include") != errors.Is(err, errOpenClawInclude) {
			t.Fatalf("%s: %v", name, err)
		}
		if got := readOpenClawConfig(t, path); got != original {
			t.Fatalf("%s: refused add changed the config", name)
		}
	}
	config := filepath.Join(t.TempDir(), "openclaw.json")
	if _, err := DesiredReceipt(config, CodecOpenClaw, "ws", Server{Type: "remote", URL: "wss://example.test", RemoteTransport: "websocket"}, Placeholders{}); err == nil || !strings.Contains(err.Error(), "transport") {
		t.Fatalf("a transport OpenClaw does not read was accepted: %v", err)
	}
}

// OpenClaw 2026.12.2 rejects the whole openclaw.json for a server named
// __proto__ or a url that is not http(s) once unset ${NAME} references stay
// as text; such entries are refused before anything is written. The accepted
// cases are ones the real CLI validates with the variables unset.
func TestOpenClawRefusesEntriesOpenClawWouldReject(t *testing.T) {
	remote := func(url string) Server { return Server{Type: "remote", URL: url, RemoteTransport: "sse"} }
	for url, accepted := range map[string]bool{
		"https://example.test/mcp":                    true,
		"http://${MCP_HOST}/mcp":                      true,
		"https://${MCP_USER}@example.test/mcp":        true,
		"https://example.test/${MCP_PATH}/mcp?k=${K}": true,
		"http://127.0.0.1:${MCP_PORT:-8080}/mcp":      true,
		"http://127.0.0.1:${MCP_PORT}/mcp":            false,
		"http://127.0.0.1:$${MCP_PORT:-8080}/mcp":     false,
		"http://127.0.0.1:${mcp_port}/mcp":            false,
		"${MCP_URL}":                                  false,
		"${MCP_SCHEME}://example.test/mcp":            false,
		"ftp://example.test/mcp":                      false,
		"http:///mcp":                                 false,
		"http://[${MCP_V6}]/mcp":                      false,
		"http://127.0.0.1:65536/mcp":                  false,
		"https://exa<mple.test/mcp":                   false,
	} {
		_, err := DesiredReceipt(filepath.Join(t.TempDir(), "openclaw.json"), CodecOpenClaw, "docs", remote(url), Placeholders{})
		if (err == nil) != accepted {
			t.Fatalf("%s: accepted=%v: %v", url, err == nil, err)
		}
	}
	for name, accepted := range map[string]bool{"__proto__": false, "constructor": true, "prototype": true} {
		path := filepath.Join(t.TempDir(), "openclaw.json")
		original := "{\n  // mine\n}\n"
		writeOpenClawConfig(t, path, original)
		_, err := New().Apply(Request{Paths: Paths{JSON: path}, Codec: CodecOpenClaw, Action: ActionAdd, Name: name, Server: Server{Type: "stdio", Command: "node"}})
		if (err == nil) != accepted || !accepted && readOpenClawConfig(t, path) != original {
			t.Fatalf("%s: accepted=%v: %v", name, err == nil, err)
		}
	}
	path := filepath.Join(t.TempDir(), "openclaw.json")
	original := "{\n  // mine\n}\n"
	writeOpenClawConfig(t, path, original)
	if _, err := New().Apply(Request{Paths: Paths{JSON: path}, Codec: CodecOpenClaw, Action: ActionAdd, Name: "docs", Server: remote("http://127.0.0.1:${MCP_PORT}/mcp")}); err == nil || readOpenClawConfig(t, path) != original {
		t.Fatalf("a refused url changed the config: %v", err)
	}
}

// What removal gives back when the file did not already hold mcp.servers
// with entries in OpenClaw's own layout. An absent original means
// openclaw.json did not exist; rewrite stands for OpenClaw re-serializing the
// file between the install and the removal.
func TestOpenClawRemovalLeavesTheseBytes(t *testing.T) {
	for name, tc := range map[string]struct {
		original, want string
		rewrite        bool
	}{
		"mcp without servers":     {original: "{\n  \"mcp\": {\n    \"sessionIdleTtlMs\": 1000\n  }\n}\n", want: "{\n  \"mcp\": {\n    \"sessionIdleTtlMs\": 1000\n  }\n}\n"},
		"byte order mark":         {original: "\xef\xbb\xbf{\n  \"gateway\": {}\n}\n", want: "\xef\xbb\xbf{\n  \"gateway\": {}\n}\n"},
		"root trailing comma":     {original: "{\n  // mine\n  \"gateway\": {},\n}\n", want: "{\n  // mine\n  \"gateway\": {}\n}\n"},
		"mcp trailing comma":      {original: "{\n  \"mcp\": {\n    \"sessionIdleTtlMs\": 1000,\n  },\n}\n", want: "{\n  \"mcp\": {\n    \"sessionIdleTtlMs\": 1000\n  },\n}\n"},
		"servers trailing comma":  {original: "{\n  \"mcp\": {\n    \"servers\": {\n      \"own\": {\"command\": \"keep\"},\n    },\n  },\n}\n", want: "{\n  \"mcp\": {\n    \"servers\": {\n      \"own\": {\"command\": \"keep\"}\n    },\n  },\n}\n"},
		"empty servers object":    {original: "{\n  \"mcp\": {\n    \"servers\": {}\n  }\n}\n", want: "{\n  \"mcp\": {\n    \"servers\": {\n}\n  }\n}\n"},
		"missing file":            {want: "{\n}\n"},
		"rewritten after install": {original: "{\n  \"gateway\": {}\n}\n", want: "{\n  \"gateway\": {},\n  \"mcp\": {\n    \"servers\": {\n    }\n  }\n}\n", rewrite: true},
	} {
		path := filepath.Join(t.TempDir(), "openclaw.json")
		if tc.original != "" {
			writeOpenClawConfig(t, path, tc.original)
		}
		kernel := New()
		receipt, err := kernel.Apply(Request{Paths: Paths{JSON: path}, Codec: CodecOpenClaw, Action: ActionAdd, Name: "docs", Server: Server{Type: "remote", URL: "https://example.test/mcp", RemoteTransport: "sse"}})
		if err != nil {
			t.Fatalf("%s: add: %v", name, err)
		}
		if tc.rewrite {
			rewriteLikeOpenClaw(t, path)
		}
		if _, err := kernel.Apply(Request{Paths: Paths{JSON: path}, Codec: CodecOpenClaw, Action: ActionRemove, Name: "docs", Owned: &receipt}); err != nil {
			t.Fatalf("%s: remove: %v", name, err)
		}
		if got := readOpenClawConfig(t, path); got != tc.want {
			t.Fatalf("%s: removal left %q, want %q", name, got, tc.want)
		}
	}
}

// rewriteLikeOpenClaw re-serializes the config as two-space JSON, the way
// OpenClaw writes openclaw.json itself.
func rewriteLikeOpenClaw(t *testing.T, path string) {
	t.Helper()
	var value map[string]any
	if err := json.Unmarshal([]byte(readOpenClawConfig(t, path)), &value); err != nil {
		t.Fatal(err)
	}
	body, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	writeOpenClawConfig(t, path, string(body)+"\n")
}

func writeOpenClawConfig(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func readOpenClawConfig(t *testing.T, path string) string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}
