package domain

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// MaxMCPServerNameBytes bounds a server name that is written as a key into
// client configuration files.
const MaxMCPServerNameBytes = 128

// ValidateMCPServerName rejects names that cannot be safely used as a key in a
// native client config: empty, oversized, not valid UTF-8, padded with spaces,
// or containing control or format characters (including bidi overrides and
// zero-width characters that make two keys look identical).
func ValidateMCPServerName(name string) error {
	switch {
	case name == "":
		return fmt.Errorf("MCP server name is empty")
	case len(name) > MaxMCPServerNameBytes:
		return fmt.Errorf("MCP server name is longer than %d bytes", MaxMCPServerNameBytes)
	case !utf8.ValidString(name):
		return fmt.Errorf("MCP server name is not valid UTF-8")
	case strings.TrimSpace(name) != name:
		return fmt.Errorf("MCP server name has leading or trailing whitespace")
	}
	for _, r := range name {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return fmt.Errorf("MCP server name contains a control or invisible character")
		}
	}
	return nil
}
