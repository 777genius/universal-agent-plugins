package nativeconfig

import "fmt"

// ampCollectionKey is one flat top-level key: Amp settings spell every setting
// with the "amp." prefix instead of nesting it under an "amp" object.
const ampCollectionKey = "amp.mcpServers"

// projectAmpServer renders one local Amp MCP entry: command/args/env for
// stdio, url/headers for remote. Amp CLI 0.0.1796371240 ignores a cwd field
// and starts a server in the thread's directory, so a cwd is refused here and
// the adapter establishes it through the managed stdio launcher instead. A
// url entry carries no transport: Amp tries Streamable HTTP first and falls
// back to SSE for the same URL, so both portable remote transports map to it.
func projectAmpServer(server Server, placeholders Placeholders) (map[string]any, error) {
	if server.CWD != "" {
		return nil, fmt.Errorf("amp ignores a stdio cwd; the server must start through the managed launcher")
	}
	switch server.RemoteTransport {
	case "", "streamable-http", "sse":
		server.RemoteTransport = ""
	default:
		return nil, fmt.Errorf("amp remote MCP server does not accept %q transport", server.RemoteTransport)
	}
	return projectBaseServer(CodecAmp, server, placeholders)
}
