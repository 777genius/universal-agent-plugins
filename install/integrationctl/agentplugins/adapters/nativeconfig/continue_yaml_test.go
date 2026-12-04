package nativeconfig

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A Continue config.yaml as a user keeps it: comments, a model, an own stdio
// server and a Hub block reference, which has no name member.
const continueUserConfig = "# my continue settings\nname: Local Config\nversion: 1.0.0\nschema: v1\n" +
	"models:\n  - name: Local\n    provider: ollama\n    model: qwen3\n" +
	"mcpServers:\n  - name: mine # keep\n    command: mine-server\n  - uses: acme/docs-mcp\n" +
	"rules:\n  - Keep answers short\n"

func continueRequest(path string) Request {
	return Request{Paths: Paths{JSON: path}, Codec: CodecContinue, Action: ActionAdd, Name: "owned",
		Server: Server{Type: "stdio", Command: "node", Args: []string{"${PLUGIN_ROOT}/server.mjs"},
			Env: map[string]string{"DATA": "${PLUGIN_DATA}"}, CWD: "${PLUGIN_ROOT}"},
		Placeholders: Placeholders{PackageRoot: "/managed/pkg", DataRoot: "/managed/data"}}
}

func TestContinueYAMLOwnedServerLifecyclePreservesUserConfig(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(continueUserConfig), 0o644); err != nil {
		t.Fatal(err)
	}
	kernel := New()
	req := continueRequest(path)
	receipt, err := kernel.Apply(req)
	if err != nil {
		t.Fatal(err)
	}
	added, err := os.ReadFile(path)
	want := "  - uses: acme/docs-mcp\n  - name: owned\n    args:\n      - /managed/pkg/server.mjs\n    command: node\n" +
		"    cwd: /managed/pkg\n    env:\n      DATA: /managed/data\n    type: stdio\nrules:\n"
	if err != nil || !strings.HasPrefix(string(added), strings.Split(continueUserConfig, "  - uses:")[0]) ||
		!strings.Contains(string(added), want) || !strings.HasSuffix(string(added), "rules:\n  - Keep answers short\n") {
		t.Fatalf("Continue server differs or foreign config changed:\n%s %v", added, err)
	}
	if present, owned, err := kernel.Inspect(req.Paths, req.Codec, req.Name, &receipt); err != nil || !present || !owned {
		t.Fatalf("installed server not owned: %t %t %v", present, owned, err)
	}
	desired, err := DesiredReceipt(path, CodecContinue, "owned", req.Server, req.Placeholders)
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
	if !strings.Contains(string(remote), "  - name: owned\n    requestOptions:\n      headers:\n        X-Team: core\n"+
		"    type: streamable-http\n    url: https://mcp.example.test/mcp\n") {
		t.Fatalf("streamable-http server differs:\n%s", remote)
	}
	req.Action, req.Owned = ActionRemove, &updated
	if _, err := kernel.Apply(req); err != nil {
		t.Fatal(err)
	}
	if removed, err := os.ReadFile(path); err != nil || string(removed) != continueUserConfig {
		t.Fatalf("remove did not restore the exact user config:\n%s %v", removed, err)
	}
}

// Continue creates config.yaml with its own required name and version, and
// the CLI switches from its Hub default to a local file once one exists, so
// the installer never creates it.
func TestContinueYAMLRequiresTheConfigContinueCreated(t *testing.T) {
	t.Parallel()
	for name, body := range map[string]*string{"missing": nil, "blank": new(string)} {
		path := filepath.Join(t.TempDir(), "config.yaml")
		if body != nil {
			if err := os.WriteFile(path, []byte(*body), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := New().Apply(continueRequest(path)); err == nil || !strings.Contains(err.Error(), "start Continue once") {
			t.Fatalf("%s config.yaml accepted an MCP server: %v", name, err)
		}
		if written, err := os.ReadFile(path); (body == nil) != os.IsNotExist(err) || (body != nil && string(written) != *body) {
			t.Fatalf("%s: refusal changed config.yaml: %q %v", name, written, err)
		}
	}
}

func TestContinueYAMLIndentlessListAndSSE(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "config.yaml")
	original := "name: Local Config\nversion: 1.0.0\nmcpServers:\n- name: mine\n  command: mine-server\ndocs: []\n"
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	req := continueRequest(path)
	req.Server = Server{Type: "remote", RemoteTransport: "sse", URL: "https://mcp.example.test/sse"}
	receipt, err := New().Apply(req)
	if err != nil {
		t.Fatal(err)
	}
	added, _ := os.ReadFile(path)
	if string(added) != "name: Local Config\nversion: 1.0.0\nmcpServers:\n  - name: mine\n    command: mine-server\n"+
		"  - name: owned\n    type: sse\n    url: https://mcp.example.test/sse\ndocs: []\n" {
		t.Fatalf("indentless list was not rewritten as one block:\n%s", added)
	}
	req.Action, req.Owned = ActionRemove, &receipt
	if _, err := New().Apply(req); err != nil {
		t.Fatal(err)
	}
	if removed, _ := os.ReadFile(path); string(removed) != "name: Local Config\nversion: 1.0.0\nmcpServers:\n  - name: mine\n    command: mine-server\ndocs: []\n" {
		t.Fatalf("remove changed the foreign server:\n%s", removed)
	}
}

func TestContinueYAMLRefusesTemplatesAndAmbiguousFiles(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(continueUserConfig), 0o600); err != nil {
		t.Fatal(err)
	}
	remote := Server{Type: "remote", RemoteTransport: "streamable-http", URL: "https://x.test/mcp"}
	cases := map[string]func(*Request){
		"template name":    func(r *Request) { r.Name = "a${{ secrets.KEY }}" },
		"template arg":     func(r *Request) { r.Server.Args = []string{"--key=${{ secrets.KEY }}"} },
		"template env":     func(r *Request) { r.Server.Env = map[string]string{"KEY": "${{secrets.KEY}}"} },
		"template env key": func(r *Request) { r.Server.Env = map[string]string{"${{ inputs.X }}": "v"} },
		"template url": func(r *Request) {
			r.Server = remote
			r.Server.URL = "https://x.test/mcp?k=${{ secrets.KEY }}"
		},
		"template header": func(r *Request) {
			r.Server = remote
			r.Server.Headers = map[string]string{"Authorization": "Bearer ${{ secrets.KEY }}"}
		},
		"untagged remote": func(r *Request) { r.Server = Server{Type: "remote", URL: "https://x.test/mcp"} },
	}
	for name, mutate := range cases {
		req := continueRequest(path)
		mutate(&req)
		if _, err := New().Apply(req); err == nil {
			t.Fatalf("%s: Continue would not run this server as packaged", name)
		}
		if _, err := DesiredReceipt(path, CodecContinue, req.Name, req.Server, req.Placeholders); err == nil {
			t.Fatalf("%s: projected receipt accepted", name)
		}
	}
	if body, _ := os.ReadFile(path); string(body) != continueUserConfig {
		t.Fatalf("a refusal changed config.yaml:\n%s", body)
	}
	for name, body := range map[string]string{
		"duplicate name": "name: c\nversion: 1\nmcpServers:\n  - name: dup\n    command: a\n  - name: dup\n    command: b\n",
		"mapping":        "name: c\nversion: 1\nmcpServers:\n  dup:\n    command: a\n",
		"scalar item":    "name: c\nversion: 1\nmcpServers:\n  - dup\n",
	} {
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := New().Apply(continueRequest(path)); !errors.Is(err, ErrMalformed) {
			t.Fatalf("%s: ambiguous config accepted: %v", name, err)
		}
	}
}
