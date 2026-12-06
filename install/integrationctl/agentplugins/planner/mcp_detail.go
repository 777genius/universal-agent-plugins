package planner

import (
	"net/url"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// mcpDetailMaxRunes bounds ComponentDecision.Detail so a package cannot push
// the rest of a review screen out of view with one long argument list.
const mcpDetailMaxRunes = 200

// mcpServerDetail summarizes what an MCP server runs or connects to, for
// review before installation. A stdio server shows its command, arguments and
// the names of the environment variables it sets; a remote server shows its
// URL without user information, query or fragment, and the names of the
// headers it sends. Environment and header values never appear: they are
// where packages put tokens and other secrets.
func mcpServerDetail(server domain.MCPServer) string {
	var detail string
	switch server.Type {
	case "stdio":
		detail = stdioDetail(server.Decoded)
	case "streamable-http", "sse":
		detail = remoteDetail(server.Decoded)
	}
	return boundDetail(detail)
}

func stdioDetail(config map[string]any) string {
	command, _ := config["command"].(string)
	if command == "" {
		return ""
	}
	tokens := []string{detailToken(command)}
	if args, ok := config["args"].([]any); ok {
		for _, value := range args {
			if text, ok := value.(string); ok {
				tokens = append(tokens, detailToken(text))
			}
		}
	}
	return withNames(strings.Join(tokens, " "), "env", objectKeys(config["env"]))
}

func remoteDetail(config map[string]any) string {
	raw, _ := config["url"].(string)
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		// Never fall back to the raw text: it can carry user information.
		return ""
	}
	parsed.User = nil
	parsed.RawQuery, parsed.ForceQuery = "", false
	parsed.Fragment, parsed.RawFragment = "", ""
	return withNames(detailToken(parsed.String()), "headers", objectKeys(config["headers"]))
}

func withNames(value, label string, names []string) string {
	if len(names) == 0 {
		return value
	}
	for index, name := range names {
		names[index] = detailToken(name)
	}
	return value + "; " + label + ": " + strings.Join(names, ", ")
}

// objectKeys returns only the keys of a decoded JSON object, sorted. The values
// are deliberately never read.
func objectKeys(value any) []string {
	var keys []string
	switch object := value.(type) {
	case map[string]any:
		for key := range object {
			keys = append(keys, key)
		}
	case map[string]string:
		for key := range object {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	return keys
}

// detailToken quotes a token whose boundaries or characters would otherwise be
// ambiguous on screen, so the argument "rm -rf ~" cannot pass for three plain
// arguments and "; env: " or ", " never appears inside an unquoted token.
// Quoting also escapes control, bidirectional and other invisible characters
// instead of keeping them raw in the plan.
func detailToken(value string) string {
	if value == "" || strings.IndexFunc(value, needsDetailQuote) >= 0 {
		return strconv.Quote(value)
	}
	return value
}

func needsDetailQuote(r rune) bool {
	return unicode.IsSpace(r) || r == '"' || r == '\'' || !unicode.IsPrint(r)
}

func boundDetail(value string) string {
	runes := []rune(value)
	if len(runes) <= mcpDetailMaxRunes {
		return value
	}
	return string(runes[:mcpDetailMaxRunes-1]) + "…"
}
