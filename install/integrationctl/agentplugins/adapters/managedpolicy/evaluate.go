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
		Scopes: append([]domain.InstallScope(nil), rule.Scopes...), FoldCase: rule.FoldCase,
		Message: rule.Message, Action: rule.Action,
	}
	if rule.When == clients.PolicyDocumentPresent {
		return finding, true
	}
	value, ok := lookup(doc, rule.Setting, rule.FlatKey)
	if (!ok || value == nil) && rule.Alias != "" {
		value, ok = lookup(doc, rule.Alias, rule.FlatKey)
		finding.Setting = rule.Alias
	}
	if !ok || value == nil {
		return finding, false
	}
	finding, restricts, recognized := apply(finding, rule, value)
	if !recognized {
		return notEvaluated(finding, "the value has a format agentplugins does not recognize"), true
	}
	return finding, restricts
}

// apply evaluates a present value. recognized is false when the value has a
// shape the condition does not read.
func apply(finding domain.ManagedPolicyFinding, rule clients.ManagedPolicyRule, value any) (_ domain.ManagedPolicyFinding, restricts, recognized bool) {
	switch rule.When {
	case clients.PolicySettingPresent:
		return finding, true, true
	case clients.PolicySettingEnabled:
		switch typed := value.(type) {
		case bool:
			return finding, typed, true
		case []any:
			return finding, len(typed) > 0, true
		case map[string]any:
			return finding, len(typed) > 0, true
		}
	case clients.PolicySettingFalse:
		typed, ok := value.(bool)
		return finding, ok && !typed, ok
	case clients.PolicyListEmpty:
		count, ok := entryCount(value, rule.Table)
		if ok && count > 0 {
			return notEvaluated(finding, "its entries match on more than a name, which agentplugins does not compare"), true, true
		}
		return finding, ok, ok
	case clients.PolicyListOmits, clients.PolicyListNames:
		if names, ok := listNames(value, rule.Field, rule.Table); ok {
			finding, restricts = evaluateList(finding, rule, names)
			return finding, restricts, true
		}
	case clients.PolicyLockList:
		return evaluateLock(finding, rule, value)
	}
	return finding, false, false
}

// evaluateLock reads a lock that is true, false or a list of locked entries.
func evaluateLock(finding domain.ManagedPolicyFinding, rule clients.ManagedPolicyRule, value any) (_ domain.ManagedPolicyFinding, restricts, recognized bool) {
	if typed, ok := value.(bool); ok {
		return finding, typed, true
	}
	names, ok := listNames(value, "", false)
	if !ok {
		return finding, false, false
	}
	if len(names) == 0 || slices.ContainsFunc(names, func(name string) bool { return slices.Contains(rule.Values, name) }) {
		return finding, len(names) > 0, true
	}
	return notEvaluated(finding, "it names only entries agentplugins does not know, which a newer client may support"), true, true
}

// evaluateList applies a list condition to the names a list or table holds.
func evaluateList(finding domain.ManagedPolicyFinding, rule clients.ManagedPolicyRule, names []string) (domain.ManagedPolicyFinding, bool) {
	omits := rule.When == clients.PolicyListOmits
	if len(names) == 0 && rule.EmptyUnrestricted {
		return finding, false
	}
	if len(rule.Values) > 0 {
		named := slices.ContainsFunc(names, func(name string) bool { return slices.Contains(rule.Values, name) })
		return finding, named != omits
	}
	if slices.ContainsFunc(names, isPattern) {
		return notEvaluated(finding, "its entries use name patterns, which agentplugins does not match"), true
	}
	finding.Names, finding.Except = names, omits
	return finding, omits || len(names) > 0
}

func isPattern(name string) bool { return strings.ContainsAny(name, "*?[") }

func notEvaluated(finding domain.ManagedPolicyFinding, reason string) domain.ManagedPolicyFinding {
	finding.Effect = domain.ManagedPolicyNotEvaluated
	finding.Names, finding.Except = nil, false
	finding.Message = strings.TrimSpace(finding.Message + "; " + reason)
	return finding
}

// lookup follows a dotted key path through nested objects or tables, or
// reads the one top-level key a flat setting names.
func lookup(doc map[string]any, setting string, flat bool) (any, bool) {
	if flat {
		value, ok := doc[setting]
		return value, ok
	}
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

// listNames reads the names a setting holds. A setting documented as a table
// is read by its keys and nothing else; any other setting must be a list of
// strings, or with field set, a list of objects whose field member is read.
// Object entries without that member (another kind of entry) are skipped.
func listNames(value any, field string, table bool) ([]string, bool) {
	if table {
		typed, ok := value.(map[string]any)
		if !ok {
			return nil, false
		}
		names := make([]string, 0, len(typed))
		for name := range typed {
			names = append(names, name)
		}
		slices.Sort(names)
		return names, true
	}
	typed, ok := value.([]any)
	if !ok {
		return nil, false
	}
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

// entryCount counts the entries of a list, or of a table when the setting is
// documented as one.
func entryCount(value any, table bool) (int, bool) {
	if typed, ok := value.(map[string]any); ok && table {
		return len(typed), true
	}
	if typed, ok := value.([]any); ok && !table {
		return len(typed), true
	}
	return 0, false
}
