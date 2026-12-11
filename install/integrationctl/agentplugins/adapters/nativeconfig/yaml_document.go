package nativeconfig

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"runtime"
	"sort"

	"gopkg.in/yaml.v3"
)

// yamlProfile names the single top-level collection a YAML codec may change.
// namedEntries marks a dialect whose entries repeat their own key as "name"
// (Goose ExtensionEntry); the receipt digest excludes that redundant member.
// listEntries marks a collection that is a sequence of named mappings rather
// than a mapping (Continue mcpServers); see yaml_list.go. requiresExisting
// refuses to add entries to a missing or blank file the client must create.
type yamlProfile struct {
	client, collection string
	namedEntries       bool
	listEntries        bool
	requiresExisting   bool
}

var yamlProfiles = map[Codec]yamlProfile{
	CodecHermes:   {client: "Hermes", collection: "mcp_servers"},
	CodecGoose:    {client: "Goose", collection: "extensions", namedEntries: true},
	CodecContinue: {client: "Continue", collection: "mcpServers", namedEntries: true, listEntries: true, requiresExisting: true},
}

func yamlCodec(codec Codec) (yamlProfile, bool) {
	profile, ok := yamlProfiles[codec]
	return profile, ok
}

// yamlDocument is a single configuration authority: preserve foreign nodes,
// comments and key order while changing only selected collection keys.
// Reject aliases, custom tags and duplicate keys rather than normalize a
// credential-bearing user config whose semantics cannot be proven.
type yamlDocument struct {
	profile  yamlProfile
	root     yaml.Node
	original []byte
}

const maxYAMLConfigBytes = 4 << 20

func parseYAMLDocument(body []byte, jsonc bool, codec Codec) (*document, error) {
	profile, ok := yamlCodec(codec)
	if !ok {
		return nil, fmt.Errorf("unsupported YAML codec %q", codec)
	}
	if jsonc {
		return nil, fmt.Errorf("%w: %s accepts only config.yaml", ErrMalformed, profile.client)
	}
	native, err := parseYAMLConfig(body, profile)
	if err != nil {
		return nil, err
	}
	entries, err := native.MCPEntries()
	if err != nil {
		return nil, err
	}
	neutral, err := json.Marshal(map[string]any{profile.collection: entries})
	if err != nil {
		return nil, err
	}
	doc, err := parseDocument(neutral, false)
	if err != nil {
		return nil, err
	}
	doc.yaml = native
	return doc, nil
}

func parseYAMLConfig(body []byte, profile yamlProfile) (*yamlDocument, error) {
	if len(body) > maxYAMLConfigBytes {
		return nil, fmt.Errorf("%w: %s configuration exceeds %d bytes", ErrMalformed, profile.client, maxYAMLConfigBytes)
	}
	empty := len(bytes.TrimSpace(body)) == 0
	source := body
	if empty {
		source = []byte("{}\n")
	}
	var root yaml.Node
	decoder := yaml.NewDecoder(bytes.NewReader(source))
	if err := decoder.Decode(&root); err != nil {
		return nil, fmt.Errorf("%w: %s YAML could not be decoded: %w", ErrMalformed, profile.client, err)
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%w: %s YAML must contain one document", ErrMalformed, profile.client)
	}
	if root.Kind != yaml.DocumentNode || len(root.Content) != 1 || root.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("%w: %s config root must be a YAML mapping", ErrMalformed, profile.client)
	}
	if err := validateYAMLNode(&root); err != nil {
		return nil, err
	}
	if empty {
		// A new or blank file gets block style, not the "{}" placeholder.
		root.Content[0].Style = 0
	}
	return &yamlDocument{profile: profile, root: root, original: bytes.Clone(body)}, nil
}

func validateYAMLNode(node *yaml.Node) error {
	if node == nil || node.Kind == yaml.AliasNode || node.Alias != nil || node.Anchor != "" {
		return fmt.Errorf("%w: YAML anchors or aliases are not safe to rewrite", ErrMalformed)
	}
	// No non-standard YAML tags may be accepted in a credential-bearing
	// config: a later native loader could interpret those differently.
	switch node.Tag {
	case "", "!!str", "!!int", "!!bool", "!!float", "!!null", "!!map", "!!seq":
	default:
		return fmt.Errorf("%w: unsafe or unsupported YAML tag", ErrMalformed)
	}
	if node.Kind == yaml.MappingNode {
		seen := map[string]bool{}
		if len(node.Content)%2 != 0 {
			return fmt.Errorf("%w: invalid YAML mapping", ErrMalformed)
		}
		for i := 0; i < len(node.Content); i += 2 {
			key := node.Content[i]
			if key.Kind != yaml.ScalarNode || key.Tag != "!!str" || seen[key.Value] {
				return fmt.Errorf("%w: duplicate or nonstring YAML key", ErrMalformed)
			}
			seen[key.Value] = true
		}
	}
	for _, child := range node.Content {
		if err := validateYAMLNode(child); err != nil {
			return err
		}
	}
	return nil
}

func yamlMappingValue(mapping *yaml.Node, key string) (*yaml.Node, int) {
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return mapping.Content[i+1], i
		}
	}
	return nil, -1
}

func (doc *yamlDocument) collection(create bool) (*yaml.Node, error) {
	parent := doc.root.Content[0]
	kind, tag, shape := yaml.MappingNode, "!!map", "mapping"
	if doc.profile.listEntries {
		kind, tag, shape = yaml.SequenceNode, "!!seq", "list"
	}
	collection, _ := yamlMappingValue(parent, doc.profile.collection)
	if collection == nil {
		if !create {
			return nil, nil
		}
		key := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: doc.profile.collection}
		collection = &yaml.Node{Kind: kind, Tag: tag}
		parent.Content = append(parent.Content, key, collection)
	}
	if collection.Kind != kind {
		return nil, fmt.Errorf("%w: %s %s must be a %s", ErrMalformed, doc.profile.client, doc.profile.collection, shape)
	}
	return collection, nil
}

func (doc *yamlDocument) MCPEntries() (map[string]json.RawMessage, error) {
	result := map[string]json.RawMessage{}
	list, err := doc.collection(false)
	if err != nil || list == nil {
		return result, err
	}
	if doc.profile.listEntries {
		return doc.listEntries(list)
	}
	for i := 0; i+1 < len(list.Content); i += 2 {
		key, value := list.Content[i], list.Content[i+1]
		if value.Kind != yaml.MappingNode {
			return nil, fmt.Errorf("%w: %s MCP entry is not a mapping", ErrMalformed, doc.profile.client)
		}
		var decoded map[string]any
		if err := value.Decode(&decoded); err != nil {
			return nil, fmt.Errorf("%w: invalid %s MCP entry", ErrMalformed, doc.profile.client)
		}
		if doc.profile.namedEntries && decoded["name"] == key.Value {
			delete(decoded, "name")
		}
		encoded, err := json.Marshal(decoded)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid %s MCP entry values", ErrMalformed, doc.profile.client)
		}
		result[key.Value] = encoded
	}
	return result, nil
}

func (doc *yamlDocument) RenderMCPEntries(desired map[string]json.RawMessage) ([]byte, error) {
	previous, err := doc.MCPEntries()
	if err != nil {
		return nil, err
	}
	if equalYAMLEntries(previous, desired) {
		return bytes.Clone(doc.original), nil
	}
	if doc.profile.requiresExisting && len(bytes.TrimSpace(doc.original)) == 0 {
		return nil, fmt.Errorf("%s has not created its config.yaml yet; start %s once, then retry",
			doc.profile.client, doc.profile.client)
	}
	list, err := doc.collection(true)
	if err != nil {
		return nil, err
	}
	if doc.profile.listEntries {
		list.Content, err = doc.replaceListItems(list.Content, previous, desired)
	} else {
		list.Content, err = doc.replaceEntryNodes(list.Content, previous, desired)
	}
	if err != nil {
		return nil, err
	}
	return doc.encodeVerifiedEntries(desired)
}

func equalYAMLEntries(previous, desired map[string]json.RawMessage) bool {
	if len(previous) != len(desired) {
		return false
	}
	for name, value := range desired {
		if !bytes.Equal(value, previous[name]) {
			return false
		}
	}
	return true
}

func (doc *yamlDocument) replaceEntryNodes(
	original []*yaml.Node, previous, desired map[string]json.RawMessage,
) ([]*yaml.Node, error) {
	remaining := make(map[string]json.RawMessage, len(desired))
	for name, value := range desired {
		remaining[name] = value
	}
	nodes := make([]*yaml.Node, 0, len(desired)*2)
	for i := 0; i+1 < len(original); i += 2 {
		key, value := original[i], original[i+1]
		encoded, keep := remaining[key.Value]
		if !keep {
			continue
		}
		if !bytes.Equal(previous[key.Value], encoded) {
			next, err := doc.valueNode(key.Value, encoded)
			if err != nil {
				return nil, err
			}
			next.HeadComment, next.LineComment, next.FootComment = value.HeadComment, value.LineComment, value.FootComment
			value = next
		}
		nodes = append(nodes, key, value)
		delete(remaining, key.Value)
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
		nodes = append(nodes, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: name}, value)
	}
	return nodes, nil
}

// encodeVerifiedEntries prefers re-encoding only the top-level collection
// lines so comments and blank lines elsewhere stay byte-for-byte. A layout the
// splice cannot address falls back to re-encoding the whole tree, which keeps
// every setting and comment but may drop blank lines.
func (doc *yamlDocument) encodeVerifiedEntries(desired map[string]json.RawMessage) ([]byte, error) {
	if spliced, err := doc.spliceCollection(); err == nil {
		if check, err := doc.verifyEntries(spliced, desired); err == nil && sameForeignYAMLSettings(&check.root, &doc.root, doc.profile.collection) {
			return spliced, nil
		}
	}
	out, err := encodeYAMLNode(&doc.root)
	if err != nil {
		return nil, err
	}
	if _, err := doc.verifyEntries(out, desired); err != nil {
		return nil, err
	}
	return out, nil
}

func encodeYAMLNode(node *yaml.Node) ([]byte, error) {
	var out bytes.Buffer
	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(2)
	if err := encoder.Encode(node); err != nil {
		return nil, err
	}
	if err := encoder.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func (doc *yamlDocument) verifyEntries(body []byte, desired map[string]json.RawMessage) (*yamlDocument, error) {
	check, err := parseYAMLConfig(body, doc.profile)
	if err != nil {
		return nil, err
	}
	actual, err := check.MCPEntries()
	if err != nil {
		return nil, err
	}
	if !equalYAMLEntries(actual, desired) {
		return nil, fmt.Errorf("%w: %s YAML rendered different MCP entries", ErrMalformed, doc.profile.client)
	}
	return check, nil
}

// spliceCollection replaces the column-1 collection key line and the indented
// or blank lines after it, or appends the block when the key is new.
func (doc *yamlDocument) spliceCollection() ([]byte, error) {
	parent := doc.root.Content[0]
	value, index := yamlMappingValue(parent, doc.profile.collection)
	if value == nil {
		return nil, fmt.Errorf("%s %s is absent", doc.profile.client, doc.profile.collection)
	}
	key := parent.Content[index]
	if len(value.Content) > 0 {
		value.Style &^= yaml.FlowStyle
	}
	block, err := encodeYAMLNode(&yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Content: []*yaml.Node{
		{Kind: yaml.ScalarNode, Tag: "!!str", Value: key.Value, LineComment: key.LineComment}, value}})
	if err != nil {
		return nil, err
	}
	lines := bytes.SplitAfter(doc.original, []byte("\n"))
	start, end := len(lines), len(lines)
	if key.Line > 0 {
		if key.Column != 1 {
			return nil, fmt.Errorf("%s %s is not a column-1 key", doc.profile.client, doc.profile.collection)
		}
		start, end = key.Line-1, key.Line
		// A list may also be written indentless, with "- " in column 1.
		for end < len(lines) && (len(bytes.TrimSpace(lines[end])) == 0 || lines[end][0] == ' ' ||
			(doc.profile.listEntries && lines[end][0] == '-')) {
			end++
		}
		for end > key.Line && len(bytes.TrimSpace(lines[end-1])) == 0 {
			end--
		}
	}
	out := bytes.Join(lines[:start], nil)
	if len(out) > 0 && out[len(out)-1] != '\n' {
		out = append(out, '\n')
	}
	if key.Line == 0 && len(bytes.TrimSpace(out)) > 0 && !bytes.HasSuffix(out, []byte("\n\n")) {
		out = append(out, '\n') // keep a new block apart from the comments above it
	}
	return append(append(out, block...), bytes.Join(lines[end:], nil)...), nil
}

// sameForeignYAMLSettings proves a text splice changed no setting outside the
// owned collection.
func sameForeignYAMLSettings(rendered, original *yaml.Node, collection string) bool {
	var left, right map[string]any
	if rendered.Content[0].Decode(&left) != nil || original.Content[0].Decode(&right) != nil {
		return false
	}
	delete(left, collection)
	delete(right, collection)
	return reflect.DeepEqual(left, right)
}

// valueNode renders one owned entry. A named dialect writes its key as the
// leading "name" member, which older readers require and MCPEntries removes.
func (doc *yamlDocument) valueNode(name string, encoded json.RawMessage) (*yaml.Node, error) {
	var object map[string]any
	if err := json.Unmarshal(encoded, &object); err != nil {
		return nil, fmt.Errorf("%w: %s MCP entry must be a JSON object", ErrMalformed, doc.profile.client)
	}
	if _, named := object["name"]; named && doc.profile.namedEntries {
		return nil, fmt.Errorf("%w: %s MCP entry name is derived from its key", ErrMalformed, doc.profile.client)
	}
	var value yaml.Node
	if err := value.Encode(object); err != nil {
		return nil, err
	}
	if doc.profile.namedEntries {
		value.Content = append([]*yaml.Node{
			{Kind: yaml.ScalarNode, Tag: "!!str", Value: "name"},
			{Kind: yaml.ScalarNode, Tag: "!!str", Value: name},
		}, value.Content...)
	}
	return &value, nil
}

// Refuse to manage an existing config that any local user may rewrite: such a
// user could plant MCP commands that the client runs. Hermes' installer copies
// config.yaml with the umask (0644, or 0664 under Debian/Ubuntu user private
// groups), and Goose writes it with the umask too, so readable or
// group-writable files are accepted. UAP writes only package-declared MCP
// entries, no user credentials, and the mutation kernel keeps the existing
// mode, never widening it. Symlinks and non-regular files are already refused
// when the file is opened, and the atomic replacement leaves a file the
// current user owns. Windows uses ACLs rather than meaningful POSIX bits.
func requirePrivateYAMLConfig(file resolvedFile, codec Codec) error {
	profile, ok := yamlCodec(codec)
	if !ok || !file.exists || runtime.GOOS == "windows" {
		return nil
	}
	if file.mode.Perm()&0o002 != 0 {
		return fmt.Errorf("%s config.yaml %q has mode %04o, so every local user can change it; run chmod o-w %q and retry",
			profile.client, file.path, file.mode.Perm(), file.path)
	}
	return nil
}

// resolveForCodec applies codec-specific safety invariants at the shared read boundary.
// The generic kernel remains agnostic of YAML semantics and permissions.
func (kernel Kernel) resolveForCodec(paths Paths, codec Codec) (resolvedFile, error) {
	file, err := kernel.resolve(paths)
	if err != nil {
		return file, err
	}
	return file, requirePrivateYAMLConfig(file, codec)
}
