package nativeconfig

import (
	"errors"
	"fmt"
	"strings"

	"github.com/tailscale/hujson"
)

// openClawInclude is OpenClaw's config include directive. An included object
// replaces the object that names it and sibling keys merge over it, so an
// entry written beside one could hide included servers or be hidden by them.
const openClawInclude = "$include"

var errOpenClawInclude = errors.New("openclaw.json takes its MCP servers from an $include file, which agentplugins does not edit")

// parseOpenClawDocument admits openclaw.json as OpenClaw 2026.12.2 writes it
// (plain JSON) or as JSON with comments and trailing commas, whose bytes the
// editor keeps. OpenClaw reads JSON5, but other JSON5 syntax such as
// unquoted keys or single-quoted strings is refused, never rewritten.
func parseOpenClawDocument(body []byte) (*document, error) {
	doc, err := parseDocument(body, true)
	if err != nil {
		return nil, fmt.Errorf("%w; agentplugins edits openclaw.json only as JSON with comments and trailing commas: quote its keys and strings with double quotes", err)
	}
	object := doc.root
	for _, key := range []string{"mcp", "servers", ""} {
		if member, _ := objectMember(object, openClawInclude); member != nil {
			return nil, errOpenClawInclude
		}
		member, _ := objectMember(object, key)
		if key == "" || member == nil {
			break
		}
		next, ok := member.Value.Value.(*hujson.Object)
		if !ok {
			break
		}
		object = next
	}
	return doc, nil
}

// projectOpenClawServer renders one entry of OpenClaw's mcp.servers: command,
// args, env and cwd for stdio; url, headers and transport for a remote server.
// OpenClaw reads a url without transport as SSE, so both remote transports
// are written out.
func projectOpenClawServer(server Server, placeholders Placeholders) (map[string]any, error) {
	transport := server.RemoteTransport
	if strings.EqualFold(strings.TrimSpace(server.Type), "remote") {
		if transport != "streamable-http" && transport != "sse" {
			return nil, fmt.Errorf("openclaw remote MCP requires streamable-http or sse transport")
		}
		server.RemoteTransport = ""
	}
	entry, err := projectBaseServer(CodecOpenClaw, server, placeholders)
	if err != nil {
		return nil, err
	}
	if _, remote := entry["url"]; remote {
		entry["transport"] = transport
	}
	return entry, nil
}
