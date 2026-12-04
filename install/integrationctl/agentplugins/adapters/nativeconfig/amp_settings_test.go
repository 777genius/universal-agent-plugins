package nativeconfig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Amp reads settings.json with comments and trailing commas and keys every
// setting by its flat "amp." name. An owned entry lands in that flat key, the
// foreign trivia survive, and removal gives back exactly what was there. (The
// editor rewrites a trailing comma inside the object it edits, so the fixture
// keeps its trailing comma one level up.)
func TestAmpSettingsKeepForeignJSONCAndUseTheFlatKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	original := "{\n  // keep this comment\n  \"amp.url\": \"http://127.0.0.1:9\",\n  \"amp.mcpServers\": {\n    \"foreign\": {\"command\": \"keep\", \"args\": [\"&&\"]}\n  },\n}\n"
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	paths := Paths{JSON: path, JSONC: filepath.Join(filepath.Dir(path), "settings.jsonc")}
	servers := map[string]Server{
		"local":  {Type: "stdio", Command: "/opt/launcher", Args: []string{"--", "${API_KEY}"}, Env: map[string]string{"PLUGIN_ROOT": "/pkg"}},
		"remote": {Type: "remote", URL: "https://example.test/mcp", Headers: map[string]string{"Authorization": "Bearer ${TOKEN}"}, RemoteTransport: "streamable-http"},
		"events": {Type: "remote", URL: "https://example.test/sse", RemoteTransport: "sse"},
	}
	kernel := New()
	receipts := map[string]Receipt{}
	for name, server := range servers {
		receipt, err := kernel.Apply(Request{Paths: paths, Codec: CodecAmp, Action: ActionAdd, Name: name, Server: server})
		if err != nil {
			t.Fatalf("add %s: %v", name, err)
		}
		receipts[name] = receipt
	}
	body := readAmpSettings(t, path)
	for _, want := range []string{"// keep this comment", `"foreign": {"command": "keep", "args": ["&&"]}`,
		`"events":{"url":"https://example.test/sse"}`, `"remote":{"headers":{"Authorization":"Bearer ${TOKEN}"},"url":"https://example.test/mcp"}`,
		`"local":{"args":["--","${API_KEY}"],"command":"/opt/launcher","env":{"PLUGIN_ROOT":"/pkg"}}`} {
		if !strings.Contains(body, want) {
			t.Fatalf("settings lack %q:\n%s", want, body)
		}
	}
	if strings.Contains(body, `"mcpServers":`) || strings.Contains(body, "streamable") || strings.Contains(body, `"type"`) {
		t.Fatalf("amp entry uses a key or transport Amp does not read:\n%s", body)
	}
	for name, receipt := range receipts {
		if _, err := kernel.Apply(Request{Paths: paths, Codec: CodecAmp, Action: ActionRemove, Name: name, Owned: &receipt}); err != nil {
			t.Fatalf("remove %s: %v", name, err)
		}
	}
	if got := readAmpSettings(t, path); got != original {
		t.Fatalf("removal changed foreign settings:\n%s", got)
	}
}

// A settings file that had no "amp.mcpServers" key does not come back byte
// for byte: removal keeps the collection it added as an empty object, and the
// root trailing comma becomes the separator before it. Comments and the
// user's own settings stay as they were.
func TestAmpRemovalFromAFileWithoutServersKeepsAnEmptyCollection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	original := "{\n  // mine\n  \"amp.url\": \"http://127.0.0.1:9\",\n}\n"
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	kernel := New()
	receipt, err := kernel.Apply(Request{Paths: Paths{JSON: path}, Codec: CodecAmp, Action: ActionAdd, Name: "docs", Server: Server{Type: "remote", URL: "https://example.test/mcp"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := kernel.Apply(Request{Paths: Paths{JSON: path}, Codec: CodecAmp, Action: ActionRemove, Name: "docs", Owned: &receipt}); err != nil {
		t.Fatal(err)
	}
	want := "{\n  // mine\n  \"amp.url\": \"http://127.0.0.1:9\",\n  \"amp.mcpServers\":{\n}\n}\n"
	if got := readAmpSettings(t, path); got != want {
		t.Fatalf("removal left:\n%q\nwant:\n%q", got, want)
	}
}

// Amp itself rewrites settings.json, for example when it records a workspace
// approval. The receipt covers the entry's value, not its bytes, so ownership
// survives that reformatting.
func TestAmpReceiptSurvivesAmpReformatting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	server := Server{Type: "remote", URL: "https://example.test/mcp"}
	receipt, err := New().Apply(Request{Paths: Paths{JSON: path}, Codec: CodecAmp, Action: ActionAdd, Name: "docs", Server: server})
	if err != nil {
		t.Fatal(err)
	}
	reformatted := "{\n  \"amp.mcpServers\": {\n    \"docs\": {\n      \"url\": \"https://example.test/mcp\"\n    }\n  },\n  \"amp.mcpTrustedServers\": []\n}"
	if err := os.WriteFile(path, []byte(reformatted), 0o600); err != nil {
		t.Fatal(err)
	}
	if present, owned, err := New().Inspect(Paths{JSON: path}, CodecAmp, "docs", &receipt); err != nil || !present || !owned {
		t.Fatalf("reformatted entry lost ownership: %v %v %v", present, owned, err)
	}
}

func TestAmpRefusesWhatAmpWouldIgnore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	for name, server := range map[string]Server{
		"cwd":       {Type: "stdio", Command: "node", CWD: "/pkg"},
		"transport": {Type: "remote", URL: "https://example.test/ws", RemoteTransport: "websocket"},
	} {
		if _, err := DesiredReceipt(path, CodecAmp, name, server, Placeholders{}); err == nil {
			t.Fatalf("%s: Amp entry with an ignored field was accepted", name)
		}
	}
}

func readAmpSettings(t *testing.T, path string) string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}
