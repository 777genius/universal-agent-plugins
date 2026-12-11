package nativeconfig

import (
	"bytes"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/tailscale/hujson"
)

// openClawInclude is OpenClaw's config include directive. An included object
// replaces the object that names it and sibling keys merge over it, so an
// entry written beside one could hide included servers or be hidden by them.
const openClawInclude = "$include"

// openClawReservedName is the only server name OpenClaw 2026.12.2's schema
// rejects (RESERVED_MCP_SERVER_NAME in its MCP config schema); "constructor"
// and "prototype" load as ordinary servers.
const openClawReservedName = "__proto__"

var errOpenClawInclude = errors.New("openclaw.json takes its MCP servers from an $include file, which agentplugins does not edit")

// utf8BOM is the byte order mark OpenClaw accepts in front of openclaw.json.
var utf8BOM = []byte("\xef\xbb\xbf")

// openClawReference matches what OpenClaw 2026.12.2 expands in a config
// string (src/config/env-substitution.ts): ${NAME} or ${NAME:-default} with
// an uppercase NAME, and the escaped $${...} that it keeps as text.
var openClawReference = regexp.MustCompile(`(\$?)\$\{[A-Z_][A-Z0-9_]*(:-[^${}]*)?\}`)

// parseOpenClawDocument admits openclaw.json as OpenClaw 2026.12.2 writes it
// (plain JSON) or as JSON with comments, trailing commas and a leading byte
// order mark, whose bytes the editor keeps. OpenClaw reads JSON5, but other
// JSON5 syntax such as unquoted keys or single-quoted strings is refused,
// never rewritten.
func parseOpenClawDocument(body []byte) (*document, error) {
	text, bom := bytes.CutPrefix(body, utf8BOM)
	doc, err := parseDocument(text, true)
	if err != nil {
		return nil, fmt.Errorf("%w; agentplugins edits openclaw.json only as JSON with comments and trailing commas: quote its keys and strings with double quotes", err)
	}
	if bom {
		doc.ast.BeforeExtra = append(slices.Clone(utf8BOM), doc.ast.BeforeExtra...)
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

// rejectOpenClawName refuses the server name that makes OpenClaw reject the
// whole openclaw.json.
func rejectOpenClawName(name string) error {
	if name == openClawReservedName || name == openClawInclude {
		return fmt.Errorf("MCP server name %q is reserved by OpenClaw, which would reject the whole openclaw.json; rename the server", name)
	}
	return nil
}

// projectOpenClawServer renders one entry of OpenClaw's mcp.servers: command,
// args, env and cwd for stdio; url, headers and transport for a remote server.
// OpenClaw reads a url without transport as SSE, so both remote transports
// are written out.
func projectOpenClawServer(server Server, placeholders Placeholders) (map[string]any, error) {
	if err := rejectOpenClawServerReferences(server); err != nil {
		return nil, err
	}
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
	if raw, remote := entry["url"]; remote {
		value, _ := raw.(string)
		if err := validateOpenClawURL(value); err != nil {
			return nil, err
		}
		entry["transport"] = transport
	}
	return entry, nil
}

// validateOpenClawURL refuses a url that would make OpenClaw reject the whole
// openclaw.json. Its schema needs an http or https URL, and a reference to an
// unset variable stays in the string as text. The url is checked as OpenClaw
// reads it with every variable unset: a default replaces its reference, and
// any other reference stands in as a plain label, which OpenClaw accepts in
// the host, user info, path or query but not in the scheme or port.
func validateOpenClawURL(raw string) error {
	probe := openClawReference.ReplaceAllStringFunc(raw, func(ref string) string {
		if _, value, ok := strings.Cut(ref, ":-"); ok && !strings.HasPrefix(ref, "$$") {
			return strings.TrimSuffix(value, "}")
		}
		return "x"
	})
	parsed, err := url.Parse(probe)
	if err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && openClawHost(parsed) {
		return nil
	}
	return fmt.Errorf("openclaw MCP url %q must be an http or https URL with a host even when its ${NAME} references are unset, or OpenClaw rejects the whole openclaw.json; keep references out of its scheme and port", raw)
}

// openClawHost covers what Go's URL parser admits but the WHATWG parser behind
// OpenClaw's schema refuses: an empty host, < or > in it, a bracketed host
// that is not a plain IPv6 address, and a port above 65535.
func openClawHost(parsed *url.URL) bool {
	host := parsed.Hostname()
	if host == "" || strings.ContainsAny(host, "<>") {
		return false
	}
	if strings.HasPrefix(parsed.Host, "[") {
		if addr, err := netip.ParseAddr(host); err != nil || !addr.Is6() || addr.Zone() != "" {
			return false
		}
	}
	if !strings.HasPrefix(parsed.Host, "[") && !openClawIPv4Host(host) {
		return false
	}
	if port := parsed.Port(); port != "" {
		if number, err := strconv.Atoi(port); err != nil || number > 65535 {
			return false
		}
	}
	return true
}
