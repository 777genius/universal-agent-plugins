package pluginkitairepo_test

// This opt-in suite drives the real Goose CLI (Block's agent) against UAP's
// User route: owned extensions in Goose's config.yaml and Skills in its config
// directory. Goose is observed through its own `goose acp` server - the
// extensions its config parser loads, a new session that starts the packaged
// stdio servers, and tools/call answered by them - and `goose skills list`.
// No prompt is sent, so no model or provider login is involved, and Goose's
// keyring is off; on macOS the disposable HOME gets a throwaway keychain.

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

// A config as `goose configure` leaves it. The provider is never contacted.
const gooseE2EUserConfig = "# goose configure output\nGOOSE_PROVIDER: ollama\nGOOSE_MODEL: uap-fixture-model\nOLLAMA_HOST: http://127.0.0.1:9\n" +
	"extensions:\n  developer:\n    bundled: true\n    display_name: Developer\n    enabled: true\n    name: developer\n    timeout: 300\n    type: builtin\n"

type gooseE2E struct {
	f                         *nativeFixture
	goose, installer, configs string
}

func (e *gooseE2E) env() []string {
	return append(nativePlatformEnvironment(e.f.Root, e.f.Home),
		"AGENTPLUGINS_HOME="+filepath.Join(e.f.Root, "installer-state"), "GOOSE_DISABLE_KEYRING=1", "NO_COLOR=1")
}

func (e *gooseE2E) run(t *testing.T, label, binary string, args ...string) ([]byte, string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Dir, cmd.Env = e.f.Project, e.env()
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	nativeWrite(t, filepath.Join(e.f.Root, label+".out"), out, 0600)
	nativeWrite(t, filepath.Join(e.f.Root, label+".err"), []byte(stderr.String()), 0600)
	return out, stderr.String(), err
}

// apply runs one installer operation for Goose and requires its JSON contract.
func (e *gooseE2E) apply(t *testing.T, label string, args ...string) {
	t.Helper()
	out, stderr, err := e.run(t, label, e.installer, append(args, "--target", "goose", "--format", "json")...)
	if err == nil {
		err = nativeValidateInstallerJSON(out)
	}
	if err != nil {
		t.Fatalf("%s: %v\n%s\n%s", label, err, out, stderr)
	}
}

// gooseACP is one `goose acp` process spoken to over newline-delimited JSON-RPC.
type gooseACP struct {
	cmd    *exec.Cmd
	in     io.WriteCloser
	out    *bufio.Scanner
	log    *os.File
	cancel context.CancelFunc
	next   int
}

func (e *gooseE2E) acp(t *testing.T, label string) *gooseACP {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	cmd := exec.CommandContext(ctx, e.goose, "acp")
	cmd.Dir, cmd.Env = e.f.Project, e.env()
	in, err := cmd.StdinPipe()
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	log, err := os.Create(filepath.Join(e.f.Root, label+"-acp.jsonl"))
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	cmd.Stderr = log
	if err := cmd.Start(); err != nil {
		cancel()
		t.Fatal(err)
	}
	scanner := bufio.NewScanner(out)
	scanner.Buffer(make([]byte, 64<<10), 16<<20)
	a := &gooseACP{cmd: cmd, in: in, out: scanner, log: log, cancel: cancel}
	a.call(t, "initialize", map[string]any{"protocolVersion": 1, "clientCapabilities": map[string]any{}})
	return a
}

func (a *gooseACP) call(t *testing.T, method string, params any) json.RawMessage {
	t.Helper()
	a.next++
	request, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": a.next, "method": method, "params": params})
	_, _ = a.log.Write(append(append([]byte("> "), request...), '\n'))
	if _, err := a.in.Write(append(request, '\n')); err != nil {
		t.Fatalf("send %s: %v", method, err)
	}
	for a.out.Scan() {
		line := a.out.Bytes()
		_, _ = a.log.Write(append(append([]byte("< "), line...), '\n'))
		var row struct {
			ID     *int            `json:"id"`
			Method string          `json:"method"`
			Result json.RawMessage `json:"result"`
			Error  json.RawMessage `json:"error"`
		}
		if json.Unmarshal(line, &row) != nil || row.Method != "" || row.ID == nil || *row.ID != a.next {
			continue
		}
		if len(row.Error) > 0 && string(row.Error) != "null" {
			t.Fatalf("%s failed: %s", method, row.Error)
		}
		return row.Result
	}
	t.Fatalf("goose acp closed during %s: %v", method, a.out.Err())
	return nil
}

func (a *gooseACP) close() {
	_ = a.in.Close()
	done := make(chan struct{})
	go func() { _ = a.cmd.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		a.cancel()
		<-done
	}
	a.cancel()
	_ = a.log.Close()
}

// observe reports the extensions Goose's own config parser loads and, for each
// named server, the facts it returns to a tools/call in a fresh session.
func (e *gooseE2E) observe(t *testing.T, label string, calls ...string) (map[string]bool, map[string]nativeFacts) {
	t.Helper()
	a := e.acp(t, label)
	defer a.close()
	var listed struct {
		Extensions []struct {
			ConfigKey string `json:"configKey"`
			Enabled   bool   `json:"enabled"`
		} `json:"extensions"`
	}
	if err := json.Unmarshal(a.call(t, "_goose/unstable/config/extensions/list", map[string]any{}), &listed); err != nil {
		t.Fatal(err)
	}
	configured := map[string]bool{}
	for _, extension := range listed.Extensions {
		configured[extension.ConfigKey] = extension.Enabled
	}
	facts := map[string]nativeFacts{}
	if len(calls) == 0 {
		return configured, facts
	}
	var session struct {
		SessionID string `json:"sessionId"`
	}
	if err := json.Unmarshal(a.call(t, "session/new", map[string]any{"cwd": e.f.Project, "mcpServers": []any{}}), &session); err != nil || session.SessionID == "" {
		t.Fatalf("goose session/new: %v", err)
	}
	for _, name := range calls {
		result := a.call(t, "_goose/unstable/tools/call", map[string]any{
			"sessionId": session.SessionID, "extensionName": name, "name": name + "__inspect_runtime",
			"arguments": map[string]string{"nonce": e.f.Nonce},
		})
		facts[name] = nativeDecodeFacts(t, result)
		nativeAssertEvent(t, e.f, facts[name])
	}
	return configured, facts
}

// configure calls one Goose config method; writes go through Goose's own
// typed serializer, as its UI does.
func (e *gooseE2E) configure(t *testing.T, label, method string, params map[string]any) json.RawMessage {
	t.Helper()
	a := e.acp(t, label)
	defer a.close()
	return a.call(t, method, params)
}

func (e *gooseE2E) skill(t *testing.T, label string) (listed bool, body string) {
	t.Helper()
	out, stderr, err := e.run(t, label, e.goose, "skills", "list")
	if err != nil {
		t.Fatalf("goose skills list: %v\n%s", err, stderr)
	}
	path := filepath.Join(e.configs, "skills", "native-proof")
	b, _ := os.ReadFile(filepath.Join(path, "SKILL.md"))
	return strings.Contains(string(out), path), string(b)
}

// gooseHTTPHeaderSent reports whether a tools/call reached the HTTP probe with
// the packaged headers, an unknown placeholder left literal.
func gooseHTTPHeaderSent(t *testing.T, f *nativeFixture) bool {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(f.Root, "http-events.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(b), "\n") {
		var event struct {
			RPCMethod string `json:"rpc_method"`
			Probe     string `json:"probe_header"`
			Literal   string `json:"literal_header"`
		}
		if json.Unmarshal([]byte(line), &event) == nil && event.RPCMethod == "tools/call" && event.Probe == f.Nonce && event.Literal == "${UNKNOWN}" {
			return true
		}
	}
	return false
}

// gooseThrowawayKeychain keeps macOS from asking the user about a missing
// keychain in the disposable HOME. Every call is pinned to that HOME.
func gooseThrowawayKeychain(t *testing.T, home string) {
	t.Helper()
	if runtime.GOOS != "darwin" {
		return
	}
	keychain := filepath.Join(home, "Library", "Keychains", "login.keychain-db")
	if err := os.MkdirAll(filepath.Dir(keychain), 0700); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"create-keychain", "-p", "", keychain}, {"default-keychain", "-d", "user", "-s", keychain},
		{"list-keychains", "-d", "user", "-s", keychain}, {"set-keychain-settings", keychain}, {"unlock-keychain", "-p", "", keychain},
	} {
		cmd := exec.CommandContext(t.Context(), "/usr/bin/security", args...)
		cmd.Env = []string{"HOME=" + home, "PATH=/usr/bin:/bin"}
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("throwaway keychain %v: %v\n%s", args, err, out)
		}
	}
}

func TestAgentpluginsGooseNativeLifecycle(t *testing.T) {
	if os.Getenv("AGENTPLUGINS_GOOSE_NATIVE_E2E") != "1" {
		t.Skip("opt-in native client execution")
	}
	goose := nativeBinary(t, "AGENTPLUGINS_GOOSE_BIN")
	if pin := os.Getenv("AGENTPLUGINS_GOOSE_SHA256"); len(pin) != 64 || nativeSHA(t, goose) != pin {
		t.Fatal("Goose binary SHA256 mismatch or missing pin")
	}
	f := newNativeFixture(t, true)
	configs := filepath.Join(f.Root, "xdg-config", "goose")
	if runtime.GOOS == "windows" {
		configs = filepath.Join(f.Home, "AppData", "Roaming", "Block", "goose", "config")
	}
	e := &gooseE2E{f: f, goose: goose, installer: nativeBinary(t, "AGENTPLUGINS_INSTALLER_BIN"), configs: configs}
	gooseThrowawayKeychain(t, f.Home)
	nativeWrite(t, filepath.Join(configs, "config.yaml"), []byte(gooseE2EUserConfig), 0600)
	version, _, err := e.run(t, "goose-version", goose, "--version")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Goose %s, evidence %s", strings.TrimSpace(string(version)), f.Root)
	config := func() string {
		b, err := os.ReadFile(filepath.Join(configs, "config.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}

	// A streamable HTTP extension is served by the same probe; Goose has no
	// redirect policy worth asserting here, so that server is left out.
	nativeHTTP(t, f)
	f.RedirectURL = ""
	f.writePackage(t, "A", "1.0.0")
	e.apply(t, "add", "add", f.Package)
	if !strings.HasPrefix(config(), gooseE2EUserConfig) {
		t.Fatalf("install changed foreign Goose settings:\n%s", config())
	}
	configured, facts := e.observe(t, "installed", "default", "explicit", "http")
	if !configured["default"] || !configured["explicit"] || !configured["http"] || !configured["developer"] {
		t.Fatalf("Goose does not load the installed extensions: %v", configured)
	}
	if facts["http"].Revision != "HTTP" || !gooseHTTPHeaderSent(t, f) {
		t.Fatalf("Goose did not call the streamable HTTP extension with its headers: %+v", facts["http"])
	}
	root := facts["default"].Root
	if facts["default"].Revision != "A" || !strings.HasPrefix(root, filepath.Join(f.Root, "installer-state")) || facts["default"].CWD != root ||
		facts["explicit"].CWD != filepath.Join(root, "skills") || facts["default"].Data == "" ||
		!reflect.DeepEqual(facts["default"].Argv, []string{"argument with spaces", root + "/argument", "${UNKNOWN}"}) ||
		facts["default"].Literal != "literal ${UNKNOWN} $HOME" || facts["default"].Once != root+"/${UNKNOWN}" {
		t.Fatalf("Goose started the packaged server with different values: %+v", facts)
	}
	if listed, body := e.skill(t, "skills-installed"); !listed || !strings.Contains(body, "UAP_SKILL_BODY_A_") {
		t.Fatalf("Goose does not list the installed Skill: %t %q", listed, body)
	}

	f.writePackage(t, "B", "1.0.1")
	e.apply(t, "update", "update", "native-proof")
	if _, facts := e.observe(t, "updated", "default"); facts["default"].Revision != "B" {
		t.Fatalf("Goose still runs the previous revision: %+v", facts["default"])
	}
	if listed, body := e.skill(t, "skills-updated"); !listed || !strings.Contains(body, "UAP_SKILL_BODY_B_") {
		t.Fatalf("Skill was not updated: %t %q", listed, body)
	}

	// A user who switches an owned extension off in Goose owns that choice:
	// removal refuses instead of deleting it. Switching it back on restores
	// UAP ownership although Goose rewrote the entry in its own shape.
	e.configure(t, "disable", "_goose/unstable/config/extensions/set-enabled", map[string]any{"configKey": "explicit", "enabled": false})
	if _, stderr, err := e.run(t, "remove-disabled", e.installer, "remove", "native-proof", "--target", "goose", "--format", "json"); err == nil ||
		!strings.Contains(stderr, "changed outside agentplugins") {
		t.Fatalf("removal of a user-disabled extension was not refused: %v\n%s", err, stderr)
	}
	if listed, _ := e.skill(t, "skills-refused-remove"); !listed {
		t.Fatal("refused removal still deleted the Skill")
	}
	e.configure(t, "enable", "_goose/unstable/config/extensions/set-enabled", map[string]any{"configKey": "explicit", "enabled": true})

	// Repair restores what Goose's own remove and a deleted Skill took away.
	e.configure(t, "goose-remove", "_goose/unstable/config/extensions/remove", map[string]any{"configKey": "default"})
	if err := os.RemoveAll(filepath.Join(configs, "skills", "native-proof")); err != nil {
		t.Fatal(err)
	}
	e.apply(t, "repair", "repair", "native-proof")
	if configured, facts := e.observe(t, "repaired", "default", "explicit"); !configured["default"] || facts["default"].Revision != "B" || facts["explicit"].Revision != "B" {
		t.Fatalf("repair did not restore the Goose extensions: %v %+v", configured, facts)
	}
	if listed, _ := e.skill(t, "skills-repaired"); !listed {
		t.Fatal("repair did not restore the Skill")
	}

	e.apply(t, "remove", "remove", "native-proof")
	configured, _ = e.observe(t, "removed")
	if _, ok := configured["default"]; ok || !configured["developer"] {
		t.Fatalf("remove left owned extensions or lost Goose's own: %v", configured)
	}
	if _, ok := configured["explicit"]; ok {
		t.Fatalf("remove left owned extensions: %v", configured)
	}
	if listed, body := e.skill(t, "skills-removed"); listed || body != "" {
		t.Fatal("remove left the Skill")
	}
	var provider struct {
		Value string `json:"value"`
	}
	if err := json.Unmarshal(e.configure(t, "provider", "_goose/unstable/config/read", map[string]any{"key": "GOOSE_PROVIDER"}), &provider); err != nil || provider.Value != "ollama" {
		t.Fatalf("remove changed Goose's own provider setting: %+v %v\n%s", provider, err, config())
	}
}
