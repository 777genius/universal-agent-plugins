package nativeconfig

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/tailscale/hujson"
)

// projectZedServer renders one context_servers entry as Zed 1.31 reads it
// (ContextServerSettingsContent in crates/settings_content/src/project.rs).
// stdio is command/args/env: Zed has no cwd field and starts a local server in
// the project root, so a cwd is refused instead of silently dropped (the Zed
// adapter sets the working directory through the managed launcher). Remote is
// url/headers, which Zed speaks only as Streamable HTTP; it has no legacy SSE
// transport, so SSE is refused too.
func projectZedServer(server Server, placeholders Placeholders) (map[string]any, error) {
	switch strings.ToLower(strings.TrimSpace(server.Type)) {
	case "stdio":
		if server.CWD != "" {
			return nil, fmt.Errorf("zed stdio MCP server does not accept cwd")
		}
	case "remote":
		if server.RemoteTransport != "streamable-http" {
			return nil, fmt.Errorf("zed remote MCP server requires streamable-http transport")
		}
		server.RemoteTransport = ""
	}
	return projectBaseServer(CodecZed, server, placeholders)
}

// Zed writes its own settings.json with trailing commas. hujson keeps a
// trailing comma only on the last member, so an added Zed entry takes over the
// collection's trailing comma and removing the last entry hands it back: add
// then remove restores the user's bytes. Other codecs keep the shared writer.

func addZedEntry(obj *hujson.Object, name string, value hujson.Value) {
	comma := trailingComma(obj)
	setEntry(obj, name, value)
	if comma {
		obj.Members[len(obj.Members)-1].Value.AfterExtra = hujson.Extra{}
	}
}

func removeZedEntry(obj *hujson.Object, name string) {
	comma := trailingComma(obj)
	removeEntry(obj, name)
	if len(obj.Members) == 0 {
		return
	}
	last := &obj.Members[len(obj.Members)-1].Value
	switch {
	case comma && last.AfterExtra == nil:
		last.AfterExtra = hujson.Extra{}
	case !comma && last.AfterExtra != nil:
		// The new last member's trivia sat before a separator comma; keep it
		// without turning it into a trailing comma.
		obj.AfterExtra = append(bytes.Clone(last.AfterExtra), obj.AfterExtra...)
		last.AfterExtra = nil
	}
}

// zedCollection creates a missing context_servers the way addZedEntry adds an
// entry: it takes over the root's trailing comma, which pruneZedCollection
// hands back once the last owned server is removed.
func zedCollection(root *hujson.Object, create bool) (*hujson.Object, error) {
	comma, before := trailingComma(root), len(root.Members)
	entries, err := objectCollection(root, codecCollectionKey(CodecZed), create)
	if err == nil && comma && len(root.Members) > before {
		root.Members[len(root.Members)-1].Value.AfterExtra = hujson.Extra{}
	}
	return entries, err
}

// pruneZedCollection removes a context_servers that zedCollection created and
// a removal left empty, so the user's settings return to their bytes before
// the first add.
func pruneZedCollection(root *hujson.Object) {
	comma, before := trailingComma(root), len(root.Members)
	removeCreatedEmptyCollection(root, codecCollectionKey(CodecZed))
	if count := len(root.Members); comma && count > 0 && count < before && root.Members[count-1].Value.AfterExtra == nil {
		root.Members[count-1].Value.AfterExtra = hujson.Extra{}
	}
}

func trailingComma(obj *hujson.Object) bool {
	return len(obj.Members) > 0 && obj.Members[len(obj.Members)-1].Value.AfterExtra != nil
}
