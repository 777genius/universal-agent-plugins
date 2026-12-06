package nativeconfig

import (
	"fmt"
	"regexp"
	"strings"
)

var openClawPortableReference = regexp.MustCompile(`(\$?)\$\{([A-Za-z_][A-Za-z0-9_]*)(:-[^${}]*)?\}`)

// Validate values, not object keys: OpenClaw expands only string values.
// Escaped references are authored literals, not requests for an env value.
func rejectOpenClawReferences(value any) error {
	if text, ok := value.(string); ok {
		for _, ref := range openClawPortableReference.FindAllStringSubmatch(text, -1) {
			if ref[1] == "" && ref[2] != strings.ToUpper(ref[2]) {
				return fmt.Errorf("OpenClaw MCP reference ${%s} must use an uppercase environment variable name", ref[2])
			}
		}
		return nil
	}
	for _, child := range openClawReferenceValues(value) {
		if err := rejectOpenClawReferences(child); err != nil {
			return err
		}
	}
	return nil
}

func openClawReferenceValues(value any) []any {
	var values []any
	switch item := value.(type) {
	case []any:
		return item
	case []string:
		for _, child := range item {
			values = append(values, child)
		}
	case map[string]string:
		for _, child := range item {
			values = append(values, child)
		}
	case map[string]any:
		for _, child := range item {
			values = append(values, child)
		}
	}
	return values
}
