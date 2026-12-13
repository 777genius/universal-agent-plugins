package nativeconfig

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A Goose config as `goose configure` leaves it: comments, a provider, the
// builtin developer extension and a user's own stdio extension.
const gooseUserConfig = "# my goose settings\nGOOSE_PROVIDER: ollama\nextensions:\n" +
	"  developer:\n    bundled: true\n    enabled: true\n    name: developer\n    timeout: 300\n    type: builtin\n" +
	"  mine:\n    args: []\n    cmd: mine-server\n    enabled: false\n    name: mine\n    type: stdio\n" +
	"GOOSE_MODEL: qwen3 # keep\n"

func gooseRequest(path string) Request {
	return Request{Paths: Paths{JSON: path}, Codec: CodecGoose, Action: ActionAdd, Name: "owned",
		Server: Server{Type: "stdio", Command: "node", Args: []string{"${PLUGIN_ROOT}/server.mjs"},
			Env: map[string]string{"DATA": "${PLUGIN_DATA}"}, CWD: "${PLUGIN_ROOT}"},
		Placeholders: Placeholders{PackageRoot: "/managed/pkg", DataRoot: "/managed/data"}}
}

func TestGooseYAMLOwnedExtensionLifecyclePreservesUserConfig(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(gooseUserConfig), 0o644); err != nil {
		t.Fatal(err)
	}
	kernel := New()
	req := gooseRequest(path)
	receipt, err := kernel.Apply(req)
	if err != nil {
		t.Fatal(err)
	}
	added, err := os.ReadFile(path)
	want := "  owned:\n    name: owned\n    args:\n      - /managed/pkg/server.mjs\n    bundled: null\n    cmd: node\n" +
		"    cwd: /managed/pkg\n    description: \"\"\n    enabled: true\n    env_keys: []\n    envs:\n      DATA: /managed/data\n" +
		"    timeout: 300\n    type: stdio\n"
	if err != nil || !strings.HasPrefix(string(added), strings.TrimSuffix(gooseUserConfig, "GOOSE_MODEL: qwen3 # keep\n")) ||
		!strings.Contains(string(added), want) || !strings.HasSuffix(string(added), "GOOSE_MODEL: qwen3 # keep\n") {
		t.Fatalf("Goose extension block differs or foreign config changed:\n%s %v", added, err)
	}
	if present, owned, err := kernel.Inspect(req.Paths, req.Codec, req.Name, &receipt); err != nil || !present || !owned {
		t.Fatalf("installed extension not owned: %t %t %v", present, owned, err)
	}
	desired, err := DesiredReceipt(path, CodecGoose, "owned", req.Server, req.Placeholders)
	if err != nil || desired != receipt {
		t.Fatalf("projected receipt differs from the applied one: %+v %+v %v", desired, receipt, err)
	}
	req.Action, req.Owned = ActionUpdate, &receipt
	req.Server = Server{Type: "remote", RemoteTransport: "streamable-http", URL: "https://mcp.example.test/mcp",
		Headers: map[string]string{"X-Team": "core"}}
	updated, err := kernel.Apply(req)
	if err != nil {
		t.Fatal(err)
	}
	remote, _ := os.ReadFile(path)
	if !strings.Contains(string(remote), "  owned:\n    name: owned\n    bundled: null\n    description: \"\"\n    enabled: true\n    env_keys: []\n    envs: {}\n"+
		"    headers:\n      X-Team: core\n    socket: null\n    timeout: 300\n    type: streamable_http\n    uri: https://mcp.example.test/mcp\n") {
		t.Fatalf("streamable_http extension differs:\n%s", remote)
	}
	req.Action, req.Owned = ActionRemove, &updated
	if _, err := kernel.Apply(req); err != nil {
		t.Fatal(err)
	}
	if removed, err := os.ReadFile(path); err != nil || string(removed) != gooseUserConfig {
		t.Fatalf("remove did not restore the exact user config:\n%s %v", removed, err)
	}
}

func TestGooseYAMLCreatesBlockConfigAndRefusesRenamedEntry(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "config.yaml")
	kernel := New()
	req := gooseRequest(path)
	req.Server = Server{Type: "stdio", Command: "uvx"}
	receipt, err := kernel.Apply(req)
	if err != nil {
		t.Fatal(err)
	}
	created, err := os.ReadFile(path)
	if err != nil || string(created) != "extensions:\n  owned:\n    name: owned\n    args: []\n    bundled: null\n    cmd: uvx\n    cwd: null\n"+
		"    description: \"\"\n    enabled: true\n    env_keys: []\n    envs: {}\n    timeout: 300\n    type: stdio\n" {
		t.Fatalf("new Goose config is not plain block YAML: %q %v", created, err)
	}
	// Goose 1.61 rewrites an entry in its own typed order when the user
	// toggles it off and on again; the values are unchanged, so it stays owned.
	toggled := "extensions:\n  owned:\n    enabled: true\n    type: stdio\n    name: owned\n    description: ''\n    cmd: uvx\n" +
		"    args: []\n    envs: {}\n    env_keys: []\n    timeout: 300\n    cwd: null\n    bundled: null\n"
	if err := os.WriteFile(path, []byte(toggled), 0o600); err != nil {
		t.Fatal(err)
	}
	if present, owned, err := kernel.Inspect(req.Paths, req.Codec, req.Name, &receipt); err != nil || !present || !owned {
		t.Fatalf("entry rewritten by Goose lost ownership: %t %t %v", present, owned, err)
	}
	// A different display name is a foreign edit, not the owned entry.
	renamed := strings.Replace(toggled, "name: owned", "name: Owned Server", 1)
	if err := os.WriteFile(path, []byte(renamed), 0o600); err != nil {
		t.Fatal(err)
	}
	req.Action, req.Owned = ActionRemove, &receipt
	if _, err := kernel.Apply(req); !errors.Is(err, ErrNotOwned) {
		t.Fatalf("renamed extension must not be removed: %v", err)
	}
}

func TestGooseYAMLRefusesUnloadableExtensions(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "config.yaml")
	kernel := New()
	cases := map[string]func(*Request){
		"key Goose renames":  func(r *Request) { r.Name = "Context7" },
		"dotted key":         func(r *Request) { r.Name = "acme.docs" },
		"sse transport":      func(r *Request) { r.Server = Server{Type: "remote", RemoteTransport: "sse", URL: "https://x.test/sse"} },
		"untagged remote":    func(r *Request) { r.Server = Server{Type: "remote", URL: "https://x.test/mcp"} },
		"dropped env":        func(r *Request) { r.Server.Env = map[string]string{"node_options": "--inspect"} },
		"dropped PYTHONPATH": func(r *Request) { r.Server.Env = map[string]string{"PYTHONPATH": "/src"} },
	}
	for name, mutate := range cases {
		req := gooseRequest(path)
		mutate(&req)
		if _, err := kernel.Apply(req); err == nil {
			t.Fatalf("%s: Goose would not load this extension as written", name)
		}
		if _, err := DesiredReceipt(path, CodecGoose, req.Name, req.Server, req.Placeholders); err == nil {
			t.Fatalf("%s: projected receipt accepted", name)
		}
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatalf("%s: refusal wrote the config: %v", name, err)
		}
	}
}
