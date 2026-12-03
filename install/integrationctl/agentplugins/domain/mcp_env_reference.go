package domain

import (
	"slices"
	"strings"
)

// mcpEnvReferenceFields are the MCP server members in which a client may
// expand an environment reference.
var mcpEnvReferenceFields = [...]string{"command", "args", "env", "url", "headers"}

// HasMCPEnvReference reports whether an MCP server entry asks its client to
// expand an environment variable: a ${NAME} or ${NAME:-default} reference in
// command, args, an env value, url or a header value, where NAME is an
// environment variable name. The installer writes such a reference verbatim
// and never translates it, so a client that does not expand it reads it as
// literal text; ClientTraits.RefusesMCPEnvReferences withholds the server
// from those clients instead.
//
// ${PLUGIN_ROOT} and ${PLUGIN_DATA} do not count, because the installer
// resolves them itself. Neither do tokens that are not variable names, such as
// ${package.root} or ${env:NAME}: they are not this syntax.
func HasMCPEnvReference(config map[string]any) bool {
	for _, field := range mcpEnvReferenceFields {
		if valueHasEnvReference(config[field]) {
			return true
		}
	}
	return false
}

func valueHasEnvReference(value any) bool {
	switch typed := value.(type) {
	case string:
		return textHasEnvReference(typed)
	case []string:
		return slices.ContainsFunc(typed, textHasEnvReference)
	case []any:
		return slices.ContainsFunc(typed, valueHasEnvReference)
	case map[string]string:
		for _, item := range typed {
			if textHasEnvReference(item) {
				return true
			}
		}
	case map[string]any:
		for _, item := range typed {
			if valueHasEnvReference(item) {
				return true
			}
		}
	}
	return false
}

func textHasEnvReference(text string) bool {
	for {
		start := strings.Index(text, "${")
		if start < 0 {
			return false
		}
		text = text[start+len("${"):]
		length := envNameLength(text)
		if length == 0 {
			continue
		}
		name, rest := text[:length], text[length:]
		if strings.HasPrefix(rest, ":-") || (strings.HasPrefix(rest, "}") && !slices.Contains(reservedPluginVariables[:], name)) {
			return true
		}
	}
}

// envNameLength is the length of the environment variable name text starts
// with: a letter or underscore, then letters, digits and underscores.
func envNameLength(text string) int {
	for index, char := range text {
		letter := char == '_' || ('A' <= char && char <= 'Z') || ('a' <= char && char <= 'z')
		if !letter && (index == 0 || char < '0' || char > '9') {
			return index
		}
	}
	return len(text)
}
