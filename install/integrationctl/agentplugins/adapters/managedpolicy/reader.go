// Package managedpolicy is the one reader of the administrator policy files
// that clients document (clients.ManagedPolicySource). It only reads: it never
// creates, changes or removes anything at a policy location, and it never
// turns a file it could not understand into a block.
package managedpolicy

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/tailscale/hujson"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/atomicfile"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

const (
	// MaxDocumentBytes bounds one policy file. Vendor policies are small; a
	// larger file is reported instead of read.
	MaxDocumentBytes = 1 << 20
	maxDropIns       = 64
)

// Reader reads documented policy locations. Root re-roots every location: it
// is empty in production and points at a fixture tree in tests, so tests never
// read or write the real /etc, /Library or ProgramData.
type Reader struct {
	Root string
}

var _ clients.ManagedPolicyReader = Reader{}

// ReadManagedPolicy evaluates every document. An absent document is no
// policy; one that exists but cannot be read or parsed is reported as not
// evaluated, and none of its rules are applied.
func (reader Reader) ReadManagedPolicy(documents []clients.ManagedPolicyDocument) []domain.ManagedPolicyFinding {
	var findings []domain.ManagedPolicyFinding
	for _, document := range documents {
		doc, present, problem := reader.load(document)
		if !present {
			continue
		}
		if problem != "" {
			findings = append(findings, domain.ManagedPolicyFinding{
				Path: document.Path, Effect: domain.ManagedPolicyNotEvaluated,
				Message: "the administrator policy file exists, but " + problem,
			})
			continue
		}
		for _, rule := range document.Rules {
			if finding, ok := evaluate(doc, rule); ok {
				finding.Path = document.Path
				findings = append(findings, finding)
			}
		}
	}
	return findings
}

// load returns the document merged with its drop-ins in the client's order.
// Any part that cannot be read makes the whole document unevaluated: a rule
// applied to a partial merge could claim a block the full policy lifts.
func (reader Reader) load(document clients.ManagedPolicyDocument) (map[string]any, bool, string) {
	// The finding already names document.Path, so a problem names only the
	// drop-in that caused it.
	files := []string{document.Path}
	labels := []string{"it"}
	formats := []clients.ManagedPolicyFormat{document.Format}
	present := false
	if document.DropIns != "" {
		names, found, err := reader.dropIns(document.DropIns)
		present = found
		if err != nil {
			return nil, true, err.Error()
		}
		for _, name := range names {
			files = append(files, joinDocumented(document.DropIns, name))
			labels = append(labels, "its drop-in "+name)
			formats = append(formats, clients.ManagedPolicyJSON)
		}
	}
	merged := map[string]any{}
	for index, path := range files {
		value, found, problem := reader.decode(path, labels[index], formats[index])
		if !found {
			continue
		}
		present = true
		if problem != "" {
			return nil, true, problem
		}
		mergeDocument(merged, value)
	}
	return merged, present, ""
}

func (reader Reader) dropIns(documented string) ([]string, bool, error) {
	entries, err := os.ReadDir(reader.locate(documented))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, true, fmt.Errorf("its drop-in directory %s cannot be listed", documented)
	}
	var names []string
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") || !strings.HasSuffix(name, ".json") || entry.IsDir() {
			continue
		}
		names = append(names, name)
	}
	if len(names) > maxDropIns {
		return nil, true, fmt.Errorf("its drop-in directory %s holds more than %d files", documented, maxDropIns)
	}
	return names, true, nil
}

// decode reads one file. A leaf link is followed, because clients document
// links as a supported deployment; the target must be a bounded regular file
// and is opened without blocking, so a FIFO cannot hang detection.
func (reader Reader) decode(documented, label string, format clients.ManagedPolicyFormat) (map[string]any, bool, string) {
	resolved, err := filepath.EvalSymlinks(reader.locate(documented))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, ""
	}
	if err != nil {
		return nil, true, label + " cannot be inspected by this user"
	}
	body, err := atomicfile.ReadBoundedRegularFile(resolved, MaxDocumentBytes)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, false, ""
	case errors.Is(err, atomicfile.ErrFileTooLarge):
		return nil, true, fmt.Sprintf("%s is larger than %d bytes", label, MaxDocumentBytes)
	case errors.Is(err, atomicfile.ErrUnsafeFile):
		return nil, true, label + " is not a regular file"
	case errors.Is(err, fs.ErrPermission):
		return nil, true, label + " is not readable by this user"
	case err != nil:
		return nil, true, label + " could not be read"
	}
	doc := map[string]any{}
	switch format {
	case clients.ManagedPolicyJSON:
		// Several clients accept comments and trailing commas in their JSON
		// settings; standardizing first reads strict JSON unchanged.
		var standard []byte
		if standard, err = hujson.Standardize(body); err == nil {
			err = json.Unmarshal(standard, &doc)
		}
	case clients.ManagedPolicyTOML:
		err = toml.Unmarshal(body, &doc)
	default:
		err = fmt.Errorf("unknown policy format %q", format)
	}
	if err != nil || doc == nil {
		return nil, true, fmt.Sprintf("%s is not a valid %s object", label, strings.ToUpper(string(format)))
	}
	return doc, true, ""
}

// locate maps a documented absolute path into Root.
func (reader Reader) locate(documented string) string {
	if reader.Root == "" {
		return documented
	}
	return filepath.Join(reader.Root, strings.TrimPrefix(documented, filepath.VolumeName(documented)))
}

// joinDocumented appends a file name with the separator the documented
// directory already uses, so reported paths keep the client's own spelling.
func joinDocumented(directory, name string) string {
	separator := "/"
	if strings.Contains(directory, `\`) {
		separator = `\`
	}
	return strings.TrimRight(directory, `\/`) + separator + name
}

// mergeDocument applies a later drop-in: objects merge by key, lists combine
// and any other later value replaces the earlier one.
func mergeDocument(into, from map[string]any) {
	for key, value := range from {
		switch next := value.(type) {
		case map[string]any:
			if current, ok := into[key].(map[string]any); ok {
				mergeDocument(current, next)
				continue
			}
		case []any:
			if current, ok := into[key].([]any); ok {
				into[key] = append(append([]any(nil), current...), next...)
				continue
			}
		}
		into[key] = value
	}
}
