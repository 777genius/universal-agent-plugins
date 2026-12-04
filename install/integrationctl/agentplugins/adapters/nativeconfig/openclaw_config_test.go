package nativeconfig

import (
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
	if _, err := DesiredReceipt("/cfg/openclaw.json", CodecOpenClaw, "ws", Server{Type: "remote", URL: "wss://example.test", RemoteTransport: "websocket"}, Placeholders{}); err == nil {
		t.Fatal("a transport OpenClaw does not read was accepted")
	}
}

// What removal gives back when the file did not already hold mcp.servers
// with entries. An absent original means openclaw.json did not exist.
func TestOpenClawRemovalLeavesTheseBytes(t *testing.T) {
	for name, tc := range map[string]struct{ original, want string }{
		"mcp without servers":  {"{\n  \"mcp\": {\n    \"sessionIdleTtlMs\": 1000\n  }\n}\n", "{\n  \"mcp\": {\n    \"sessionIdleTtlMs\": 1000\n  }\n}\n"},
		"root trailing comma":  {"{\n  // mine\n  \"gateway\": {},\n}\n", "{\n  // mine\n  \"gateway\": {}\n}\n"},
		"empty servers object": {"{\n  \"mcp\": {\n    \"servers\": {}\n  }\n}\n", "{\n  \"mcp\": {\n    \"servers\": {\n}\n  }\n}\n"},
		"missing file":         {"", "{\n}\n"},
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
		if _, err := kernel.Apply(Request{Paths: Paths{JSON: path}, Codec: CodecOpenClaw, Action: ActionRemove, Name: "docs", Owned: &receipt}); err != nil {
			t.Fatalf("%s: remove: %v", name, err)
		}
		if got := readOpenClawConfig(t, path); got != tc.want {
			t.Fatalf("%s: removal left %q, want %q", name, got, tc.want)
		}
	}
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
