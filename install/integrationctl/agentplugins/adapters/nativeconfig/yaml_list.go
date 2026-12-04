package nativeconfig

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"

	"gopkg.in/yaml.v3"
)

// listItemName reports the identity of one item of a listEntries collection:
// the string value of its own name member. Items without one, such as
// Continue's `uses:` Hub references, are foreign and are kept as they are.
func (doc *yamlDocument) listItemName(item *yaml.Node) (string, bool, error) {
	if item.Kind != yaml.MappingNode {
		return "", false, fmt.Errorf("%w: %s %s item is not a mapping", ErrMalformed, doc.profile.client, doc.profile.collection)
	}
	name, _ := yamlMappingValue(item, "name")
	if name == nil || name.Kind != yaml.ScalarNode || name.Tag != "!!str" {
		return "", false, nil
	}
	return name.Value, true, nil
}

// listEntries reads named items as entries keyed by name, without the name
// member. Two items with one name would make ownership ambiguous; the client
// itself keeps only the first, so the file is refused instead.
func (doc *yamlDocument) listEntries(list *yaml.Node) (map[string]json.RawMessage, error) {
	result := map[string]json.RawMessage{}
	for _, item := range list.Content {
		name, named, err := doc.listItemName(item)
		if err != nil {
			return nil, err
		}
		if !named {
			continue
		}
		if _, duplicate := result[name]; duplicate {
			return nil, fmt.Errorf("%w: %s lists MCP server %q twice", ErrMalformed, doc.profile.client, name)
		}
		var decoded map[string]any
		if err := item.Decode(&decoded); err != nil {
			return nil, fmt.Errorf("%w: invalid %s MCP entry", ErrMalformed, doc.profile.client)
		}
		delete(decoded, "name")
		encoded, err := json.Marshal(decoded)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid %s MCP entry values", ErrMalformed, doc.profile.client)
		}
		result[name] = encoded
	}
	return result, nil
}

// replaceListItems keeps foreign items and their order, rewrites only changed
// named items (keeping their comments), drops named items that are no longer
// desired and appends new ones sorted by name.
func (doc *yamlDocument) replaceListItems(
	original []*yaml.Node, previous, desired map[string]json.RawMessage,
) ([]*yaml.Node, error) {
	remaining := make(map[string]json.RawMessage, len(desired))
	for name, value := range desired {
		remaining[name] = value
	}
	items := make([]*yaml.Node, 0, len(original)+len(desired))
	for _, item := range original {
		name, named, err := doc.listItemName(item)
		if err != nil {
			return nil, err
		}
		if !named {
			items = append(items, item)
			continue
		}
		encoded, keep := remaining[name]
		if !keep {
			continue
		}
		if !bytes.Equal(previous[name], encoded) {
			next, err := doc.valueNode(name, encoded)
			if err != nil {
				return nil, err
			}
			next.HeadComment, next.LineComment, next.FootComment = item.HeadComment, item.LineComment, item.FootComment
			item = next
		}
		items = append(items, item)
		delete(remaining, name)
	}
	names := make([]string, 0, len(remaining))
	for name := range remaining {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		value, err := doc.valueNode(name, remaining[name])
		if err != nil {
			return nil, err
		}
		items = append(items, value)
	}
	return items, nil
}
