package nativeconfig

import (
	"path/filepath"
	"testing"
)

func TestOpenClawReservedIncludeCannotPoisonReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "openclaw.json")
	original := "{\n // foreign\n}\n"
	writeOpenClawConfig(t, path, original)
	_, err := New().Apply(Request{Paths: Paths{JSON: path}, Codec: CodecOpenClaw, Action: ActionAdd, Name: "$include", Server: Server{Type: "stdio", Command: "node"}})
	if err == nil || readOpenClawConfig(t, path) != original {
		t.Fatalf("include name changed config: %v", err)
	}
}
func TestOpenClawNumericURLHostsFollowWHATWG(t *testing.T) {
	for host, accepted := range map[string]bool{
		"127.0.0.1": true, "localhost": true, "localhost:3000": true, "[::1]:3000": true,
		"127.1": true, "2130706433": true, "0x7f.1": true, "0177.0.0.1": true, "127.0.0.1.": true,
		"1.2.65535": true, "1.16777215": true, "0xffffffff": true, "0x": true,
		"127.0.0.999": false, "256.0.0.1": false, "1.2.3.256": false, "1.2.65536": false,
		"1.16777216": false, "4294967296": false, "0x100000000": false, "0xffffffffffffffffffff": false,
		"0x100000000g": true, "0xffffffffffffffffffffz": true, "0x1g": true,
		"1.2.3.4.5": false, "1..2": false, "09": false, "example.123": false,
		"１２７.０.０.１": true, "１２７.０.０.９９９": false,
		"bücher.example": true, "-é.example": true, "foo_bar.éxample": true,
		"０９": false, "１２７。０。０。９９９": false, "１２７。０。０。１": true,
		"bad host": false, "example\u0001.test": false,
		"\u00ad":           false,
		"\u200b":           false,
		"\u00ad\u200b":     false,
		"／":                false,
		"＃":                false,
		"＠":                false,
		"：":                false,
		"？":                false,
		"％":                false,
		"＼":                false,
		"［":                false,
		"］":                false,
		"｜":                false,
		"＾":                false,
		"＜":                false,
		"＞":                false,
		"　":                false,
		"a\u00adb.example": true,
		"a\u200bb.example": true,
		".\u00ad":          true,
	} {
		t.Run(host, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "openclaw.json")
			original := "{\n // foreign\n}\n"
			writeOpenClawConfig(t, path, original)
			_, err := New().Apply(Request{Paths: Paths{JSON: path}, Codec: CodecOpenClaw, Action: ActionAdd, Name: "docs", Server: Server{Type: "remote", URL: "http://" + host + "/mcp", RemoteTransport: "streamable-http"}})
			if (err == nil) != accepted {
				t.Fatalf("accepted=%v want=%v: %v", err == nil, accepted, err)
			}
			if !accepted && readOpenClawConfig(t, path) != original {
				t.Fatal("refused URL changed config")
			}
		})
	}
}

func TestOpenClawPreservesLiteralReferencesFromResolvedPaths(t *testing.T) {
	root := filepath.Join(t.TempDir(), "${literal}")
	for name, server := range map[string]Server{
		"portable paths": {Type: "stdio", Command: "node", Args: []string{"${PLUGIN_ROOT}/run.js"},
			Env: map[string]string{"DATA": "${PLUGIN_DATA}"}, CWD: "${PLUGIN_ROOT}"},
		"resolved stdio": {Type: "stdio", Command: root + "/node", Args: []string{root + "/run.js"},
			Env: map[string]string{"DATA": root}, CWD: root, StdioValuesResolved: true},
		"resolved cwd": {Type: "stdio", Command: "node", Args: []string{"${PLUGIN_ROOT}/run.js"},
			CWD: root, CWDResolved: true},
	} {
		t.Run(name, func(t *testing.T) {
			entry, err := projectOpenClawServer(server, Placeholders{PackageRoot: root, DataRoot: root})
			if err != nil {
				t.Fatalf("literal resolved path refused: %v", err)
			}
			if entry["cwd"] != root || entry["args"].([]string)[0] != root+"/run.js" {
				t.Fatalf("resolved path changed: %+v", entry)
			}
			if env, ok := entry["env"].(map[string]string); ok && env["DATA"] != root {
				t.Fatalf("resolved data path changed: %+v", env)
			}
		})
	}
}
func TestOpenClawLowercaseReferencesAreRefusedBeforeWriting(t *testing.T) {
	for name, server := range map[string]Server{
		"command": {Type: "stdio", Command: "${executable}"},
		"args":    {Type: "stdio", Command: "node", Args: []string{"${api_key}"}},
		"env":     {Type: "stdio", Command: "node", Env: map[string]string{"TOKEN": "${api_key}"}},
		"cwd":     {Type: "stdio", Command: "node", CWD: "/pkg/${directory}"},
		"headers": {Type: "remote", URL: "http://localhost/mcp", RemoteTransport: "sse", Headers: map[string]string{"Authorization": "Bearer ${api_key}"}},
		"url":     {Type: "remote", URL: "http://localhost/${path}", RemoteTransport: "sse"},
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "openclaw.json")
			original := "{\n // foreign\n}\n"
			writeOpenClawConfig(t, path, original)
			_, err := New().Apply(Request{Paths: Paths{JSON: path}, Codec: CodecOpenClaw, Action: ActionAdd, Name: "docs", Server: server})
			if err == nil || readOpenClawConfig(t, path) != original {
				t.Fatalf("unexpanded reference changed config: %v", err)
			}
		})
	}
	path := filepath.Join(t.TempDir(), "openclaw.json")
	_, err := New().Apply(Request{Paths: Paths{JSON: path}, Codec: CodecOpenClaw, Action: ActionAdd, Name: "docs", Server: Server{Type: "stdio", Command: "node", Args: []string{"${API_KEY}", "${TOKEN:-default}", "$${literal}"}, Env: map[string]string{"TOKEN": "${TOKEN:-fallback}"}}})
	if err != nil {
		t.Fatalf("uppercase/default/escaped literal refused: %v", err)
	}
}
