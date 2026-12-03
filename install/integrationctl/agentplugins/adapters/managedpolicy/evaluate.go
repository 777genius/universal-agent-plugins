package managedpolicy

import (
	"slices"
	"strings"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// evaluate applies one rule to a parsed document. It reports false when the
// setting is absent or does not restrict anything. A value of a shape the rule
// does not expect is reported as not evaluated rather than guessed at.
func evaluate(doc map[string]any, rule clients.ManagedPolicyRule) (domain.ManagedPolicyFinding, bool) {
	finding := domain.ManagedPolicyFinding{
		Setting: rule.Setting, Effect: rule.Effect, Component: rule.Component,
		Scopes: append([]domain.InstallScope(nil), rule.Scopes...), Message: rule.Message,
	}
	if rule.When == clients.PolicyDocumentPresent {
		return finding, true
	}
	value, ok := lookup(doc, rule.Setting)
	if !ok || value == nil {
		return finding, false
	}
	switch rule.When {
	case clients.PolicySettingPresent:
		return finding, true
	case clients.PolicySettingEnabled:
		switch typed := value.(type) {
		case bool:
			return finding, typed
		case []any:
			return finding, len(typed) > 0
		case map[string]any:
			return finding, len(typed) > 0
		}
	case clients.PolicySettingFalse:
		if typed, ok := value.(bool); ok {
			return finding, !typed
		}
	case clients.PolicyListEmpty:
		if count, ok := entryCount(value); ok {
			if count == 0 {
				return finding, true
			}
			return notEvaluated(finding, "its entries match on more than a name, which agentplugins does not compare"), true
		}
	case clients.PolicyListOmits, clients.PolicyListNames:
		names, ok := listNames(value, rule.Field)
		if !ok {
			break
		}
		omits := rule.When == clients.PolicyListOmits
		if rule.Value != "" {
			return finding, slices.Contains(names, rule.Value) != omits
		}
		if slices.ContainsFunc(names, isPattern) {
			return notEvaluated(finding, "its entries use name patterns, which agentplugins does not match"), true
		}
		finding.Names, finding.Except = names, omits
		return finding, omits || len(names) > 0
	}
	return notEvaluated(finding, "the value has a format agentplugins does not recognize"), true
}

func isPattern(name string) bool { return strings.ContainsAny(name, "*?[") }

func notEvaluated(finding domain.ManagedPolicyFinding, reason string) domain.ManagedPolicyFinding {
	finding.Effect = domain.ManagedPolicyNotEvaluated
	finding.Names, finding.Except = nil, false
	finding.Message = strings.TrimSpace(finding.Message + "; " + reason)
	return finding
}

// lookup follows a dotted key path through nested objects or tables.
func lookup(doc map[string]any, setting string) (any, bool) {
	var current any = doc
	for _, key := range strings.Split(setting, ".") {
		object, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		if current, ok = object[key]; !ok {
			return nil, false
		}
	}
	return current, true
}

// listNames reads the names a list or table holds: a table by its keys, a
// list of strings as is, or with field set, that member of each object
// entry. Entries of another kind (a different object key) are skipped; a
// plain list with a non-string entry is not recognized.
func listNames(value any, field string) ([]string, bool) {
	switch typed := value.(type) {
	case map[string]any:
		names := make([]string, 0, len(typed))
		for name := range typed {
			names = append(names, name)
		}
		slices.Sort(names)
		return names, true
	case []any:
		names := make([]string, 0, len(typed))
		for _, entry := range typed {
			if field == "" {
				name, ok := entry.(string)
				if !ok {
					return nil, false
				}
				names = append(names, name)
				continue
			}
			object, ok := entry.(map[string]any)
			if !ok {
				return nil, false
			}
			if name, ok := object[field].(string); ok {
				names = append(names, name)
			}
		}
		return names, true
	}
	return nil, false
}

func entryCount(value any) (int, bool) {
	switch typed := value.(type) {
	case map[string]any:
		return len(typed), true
	case []any:
		return len(typed), true
	}
	return 0, false
}
