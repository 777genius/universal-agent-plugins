package environment

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// A conflict names every demand on the node through the path that pulled its
// consumer into the graph. The path follows each node's first demand: it was
// recorded by an earlier node and rollback never removes it while the node
// exists, so the walk ends at a root declaration. The limits bound both the
// message and the work done for each refused candidate.
const (
	conflictPathLimit        = 8
	conflictPathSegmentLimit = 8
	conflictPathWalkLimit    = 64
	conflictPathRoot         = "uap.toml"
	conflictPathElision      = "..."
)

func (solver *graphSolver) conflictFor(key string, node graphNode, choices map[string]ResolvedPackage) error {
	// Order demands by consumer and selector before rendering, so the cost of
	// the paths does not grow with the number of consumers.
	type orderedDemand struct {
		order  string
		demand graphDemand
	}
	demands := make([]orderedDemand, 0, len(node.demands))
	for _, demand := range node.demands {
		name := demand.parent
		if name == "" {
			name = demand.requirement.Alias
		}
		demands = append(demands, orderedDemand{order: name + " " + conflictSelectorText(requirementSelector(demand.requirement)), demand: demand})
	}
	sort.SliceStable(demands, func(i, j int) bool { return demands[i].order < demands[j].order })
	shown := min(len(demands), conflictPathLimit)
	paths := make([]string, 0, shown+1)
	for _, item := range demands[:shown] {
		paths = append(paths, solver.conflictPath(key, node, item.demand, choices))
	}
	if hidden := len(demands) - shown; hidden > 0 {
		paths = append(paths, fmt.Sprintf("and %d more", hidden))
	}
	return graphConflict{message: fmt.Sprintf("dependency conflict for %s: %s", key, strings.Join(paths, "; "))}
}

// conflictPath renders "uap.toml -> consumer@version -> ... -> package selector".
func (solver *graphSolver) conflictPath(key string, node graphNode, demand graphDemand, choices map[string]ResolvedPackage) string {
	var nodes map[string]graphNode
	if solver.active != nil {
		nodes = solver.active.nodes
	}
	ancestors := []string{}
	seen := map[string]bool{}
	parent, rooted := demand.parentKey, false
	for {
		if parent == "" {
			rooted = true
			break
		}
		consumer, ok := nodes[parent]
		if !ok || seen[parent] || len(ancestors) == conflictPathWalkLimit {
			break
		}
		seen[parent] = true
		ancestors = append(ancestors, conflictPackageLabel(parent, consumer, choices))
		if len(consumer.demands) == 0 {
			break
		}
		parent = consumer.demands[0].parentKey
	}
	segments := make([]string, 0, len(ancestors)+2)
	if rooted {
		segments = append(segments, conflictPathRoot)
	} else {
		segments = append(segments, conflictPathElision)
	}
	for i := len(ancestors) - 1; i >= 0; i-- {
		segments = append(segments, ancestors[i])
	}
	segments = append(segments, domain.PolicySafeText(conflictName(key, node.requirement.Alias)+" "+conflictSelectorText(requirementSelector(demand.requirement))))
	if len(segments) > conflictPathSegmentLimit {
		if rooted {
			// Keep the declared root and the consumers nearest the conflict.
			segments = slices.Concat(segments[:2], []string{conflictPathElision}, segments[len(segments)-(conflictPathSegmentLimit-3):])
		} else {
			segments = slices.Concat(segments[:1], segments[len(segments)-(conflictPathSegmentLimit-1):])
		}
	}
	return strings.Join(segments, " -> ")
}

func conflictPackageLabel(key string, node graphNode, choices map[string]ResolvedPackage) string {
	label := conflictName(key, node.requirement.Alias)
	if selected, ok := choices[key]; ok && selected.Package.Version != "" {
		label += "@" + selected.Package.Version
	}
	return domain.PolicySafeText(label)
}

func conflictName(key, alias string) string {
	if alias == "" {
		return key
	}
	return alias
}

func conflictSelectorText(selector Selector) string {
	if selector.Value == "" {
		return string(selector.Kind)
	}
	return string(selector.Kind) + " " + selector.Value
}
