package claude

import (
	"encoding/json"
	"errors"
	"io"
	"path/filepath"
	"strings"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients/shared"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// ListStatus is the recognized shape of a Claude Code plugin listing.
type ListStatus int

const (
	StatusUnknown ListStatus = iota
	StatusInstalled
	StatusAbsent
	StatusCollision
)

// PluginStatusFromList classifies a `plugin list --json` document for the
// exact managed @skills-dir identity.
func PluginStatusFromList(body []byte, name, activePath string) ListStatus {
	return PluginStatusFromListForScope(body, name, activePath, domain.ScopeUser)
}

// PluginStatusFromListForScope admits only the selected user/project listing;
// the existing user-only entry point retains its strict original contract.
func PluginStatusFromListForScope(body []byte, name, activePath string, scope domain.InstallScope) ListStatus {
	if scope != domain.ScopeUser && scope != domain.ScopeProject {
		return StatusUnknown
	}
	decoder := json.NewDecoder(strings.NewReader(string(body)))
	decoder.UseNumber()
	parsed, err := shared.DecodeUniqueJSONValue(decoder)
	if err != nil {
		return StatusUnknown
	}
	if _, tokenErr := decoder.Token(); !errors.Is(tokenErr, io.EOF) {
		return StatusUnknown
	}
	entries, ok := parsed.([]any)
	if !ok {
		return StatusUnknown
	}
	return classifyClaudeEntries(entries, name+"@skills-dir", filepath.Clean(activePath), string(scope))
}

// A disabled @skills-dir row can have an empty path when Claude reports a
// duplicate plugin name. Use it only to explain a failure, never as ownership
// or installation evidence. Ambiguous, malformed or changed output remains
// an unknown listing.
func claudeNameConflict(body []byte, name string, scope domain.InstallScope) bool {
	decoder := json.NewDecoder(strings.NewReader(string(body)))
	parsed, err := shared.DecodeUniqueJSONValue(decoder)
	if err != nil {
		return false
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return false
	}
	entries, ok := parsed.([]any)
	if !ok {
		return false
	}
	matches := 0
	conflict := false
	for _, value := range entries {
		entry, ok := value.(map[string]any)
		if !ok {
			return false
		}
		id, validID := entry["id"].(string)
		if !validID {
			return false
		}
		if id != name+"@skills-dir" {
			continue
		}
		matches++
		reportedScope, validScope := entry["scope"].(string)
		enabled, validEnabled := entry["enabled"].(bool)
		path, validPath := entry["installPath"].(string)
		if !validScope || reportedScope != string(scope) || !validEnabled || enabled || !validPath || path != "" {
			continue
		}
		errs, ok := entry["errors"].([]any)
		if !ok {
			continue
		}
		prefix := "Not loaded — the name \"" + name + "\" is already taken by an installed plugin ("
		for _, item := range errs {
			if message, ok := item.(string); ok && strings.HasPrefix(message, prefix) && strings.Contains(message, "), which takes precedence.") {
				conflict = true
			}
		}
	}
	return matches == 1 && conflict
}

func classifyClaudeEntries(entries []any, expectedID, expectedPath, expectedScope string) ListStatus {
	seen := map[string]struct{}{}
	found := false
	for _, value := range entries {
		status, matched, ok := classifyClaudeEntry(value, expectedID, expectedPath, expectedScope, seen)
		if !ok {
			return status
		}
		if !matched {
			continue
		}
		if found {
			return StatusUnknown
		}
		found = true
	}
	if found {
		return StatusInstalled
	}
	return StatusAbsent
}

func classifyClaudeEntry(value any, expectedID, expectedPath, expectedScope string, seen map[string]struct{}) (ListStatus, bool, bool) {
	entry, ok := value.(map[string]any)
	if !ok {
		return StatusUnknown, false, false
	}
	if claudeBuiltinListID(entry) {
		identity, valid := claudeBuiltinListIdentity(entry)
		if !valid {
			return StatusUnknown, false, false
		}
		if _, duplicate := seen[identity]; duplicate {
			return StatusUnknown, false, false
		}
		seen[identity] = struct{}{}
		return StatusUnknown, false, true
	}
	id, idOK := entry["id"].(string)
	scope, scopeOK := entry["scope"].(string)
	enabled, enabledOK := entry["enabled"].(bool)
	installPath, pathOK := entry["installPath"].(string)
	if handled, valid := skipUnloadedSkillsDirRow(entry, id, expectedID, scope, seen); handled {
		return StatusUnknown, false, valid
	}
	if !idOK || !scopeOK || !enabledOK || !pathOK || id == "" || !knownClaudeScope(scope) || !filepath.IsAbs(installPath) {
		return StatusUnknown, false, false
	}
	identity, valid := claudeListIdentity(entry, id, expectedID, scope, installPath)
	if !valid {
		return StatusUnknown, false, false
	}
	if _, duplicate := seen[identity]; duplicate {
		return StatusUnknown, false, false
	}
	seen[identity] = struct{}{}
	if id != expectedID {
		return StatusUnknown, false, true
	}
	if filepath.Clean(installPath) != expectedPath || scope != expectedScope {
		return StatusCollision, false, false
	}
	if expectedScope == "project" && !claudeProjectEntryLoaded(entry, expectedPath) {
		return StatusUnknown, false, false
	}
	return StatusUnknown, enabled, true
}

// Claude Code prints one unrelated local/project-scope row per project. Keep
// the queried managed identity and global entries unique: optional projectPath
// metadata must not let malformed rows evade duplicate detection.
func claudeListIdentity(entry map[string]any, id, expectedID, scope, installPath string) (string, bool) {
	identity := id + "\x00" + scope + "\x00" + filepath.Clean(installPath)
	if project, hasProject := entry["projectPath"]; hasProject {
		path, valid := project.(string)
		if !valid || !filepath.IsAbs(path) || filepath.Clean(path) != path {
			return "", false
		}
		if id != expectedID && (scope == "local" || scope == "project") {
			identity += "\x00" + path
		}
	}
	return identity, true
}

// claudeBuiltinListID identifies the reserved builtin namespace independently
// of row shape. A malformed @builtin row must never fall back to ordinary
// plugin parsing as an unrelated source.
func claudeBuiltinListID(entry map[string]any) bool {
	id, ok := entry["id"].(string)
	if !ok {
		return false
	}
	_, builtin := strings.CutSuffix(id, "@builtin")
	return builtin
}

// Claude Code lists its bundled "<name>@builtin" plugins without installPath.
// Such a row can never be the managed @skills-dir identity, so it is skipped
// instead of making the whole listing unrecognized; any other shape stays strict.
func claudeBuiltinListIdentity(entry map[string]any) (string, bool) {
	if _, hasPath := entry["installPath"]; hasPath {
		return "", false
	}
	if _, hasProject := entry["projectPath"]; hasProject {
		return "", false
	}
	id, idOK := entry["id"].(string)
	scope, scopeOK := entry["scope"].(string)
	_, enabledOK := entry["enabled"].(bool)
	name, builtin := strings.CutSuffix(id, "@builtin")
	if !idOK || !scopeOK || !enabledOK || scope != "user" || !builtin || name == "" {
		return "", false
	}
	return id + "\x00" + scope, true
}

func claudeProjectEntryLoaded(entry map[string]any, expectedPath string) bool {
	if installPath, _ := entry["installPath"].(string); installPath != expectedPath {
		return false
	}
	if project, exists := entry["projectPath"]; exists {
		path, ok := project.(string)
		if !ok || !filepath.IsAbs(path) || path != filepath.Dir(filepath.Dir(filepath.Dir(expectedPath))) {
			return false
		}
	}
	if reported, exists := entry["errors"]; exists {
		loadErrors, ok := reported.([]any)
		return ok && len(loadErrors) == 0
	}
	return true
}

// Claude Code lists an unrelated @skills-dir copy that lost a plugin-name
// conflict as a disabled row with an empty installPath and an errors list.
// It is not a candidate for the managed identity, so it is skipped rather
// than making the whole listing unrecognized; any other shape stays strict.
func claudeUnloadedSkillsDirRow(entry map[string]any, id, scope string) bool {
	if !strings.HasSuffix(id, "@skills-dir") || !knownClaudeScope(scope) {
		return false
	}
	enabled, enabledOK := entry["enabled"].(bool)
	path, pathOK := entry["installPath"].(string)
	errs, errsOK := entry["errors"].([]any)
	_, hasProject := entry["projectPath"]
	return enabledOK && !enabled && pathOK && path == "" && errsOK && len(errs) > 0 && !hasProject
}

// skipUnloadedSkillsDirRow reports whether the row is an unrelated unloaded
// @skills-dir copy (handled) and whether it is acceptable (valid); a second
// identical row makes the listing unrecognized.
func skipUnloadedSkillsDirRow(entry map[string]any, id, expectedID, scope string, seen map[string]struct{}) (handled, valid bool) {
	if id == expectedID || !claudeUnloadedSkillsDirRow(entry, id, scope) {
		return false, false
	}
	identity := id + "\x00" + scope + "\x00unloaded"
	if _, duplicate := seen[identity]; duplicate {
		return true, false
	}
	seen[identity] = struct{}{}
	return true, true
}
