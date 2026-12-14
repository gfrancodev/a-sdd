package policies

import "sort"

// Graph answers reachability and cycle questions over directed graphs of identifiers.
type Graph struct{}

// Unreachable returns the nodes that cannot be reached from the start nodes.
func (Graph) Unreachable(nodes []string, edges map[string][]string, start []string) []string {
	visited := map[string]bool{}
	queue := append([]string{}, start...)
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if visited[current] {
			continue
		}
		visited[current] = true
		queue = append(queue, edges[current]...)
	}
	unreachable := []string{}
	for _, node := range nodes {
		if !visited[node] {
			unreachable = append(unreachable, node)
		}
	}
	sort.Strings(unreachable)
	return unreachable
}

// Cycle returns one cycle of the graph, or an empty list when the graph is acyclic.
func (g Graph) Cycle(nodes []string, edges map[string][]string) []string {
	state := map[string]int{}
	for _, node := range nodes {
		if cycle := g.visit(node, edges, state, []string{}); len(cycle) > 0 {
			return cycle
		}
	}
	return []string{}
}

const (
	visiting = 1
	visited  = 2
)

func (g Graph) visit(node string, edges map[string][]string, state map[string]int, trail []string) []string {
	if state[node] == visited {
		return []string{}
	}
	trail = append(trail, node)
	if state[node] == visiting {
		return trail
	}
	state[node] = visiting
	for _, next := range edges[node] {
		if cycle := g.visit(next, edges, state, trail); len(cycle) > 0 {
			return cycle
		}
	}
	state[node] = visited
	return []string{}
}
