package policies

import (
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/utilities"
)

const (
	TaskPending        = "pending"
	TaskReady          = "ready"
	TaskSpecifying     = "specifying"
	TaskSpecified      = "specified"
	TaskImplementing   = "implementing"
	TaskVerifying      = "verifying"
	TaskVerified       = "verified"
	TaskCompleted      = "completed"
	TaskBlocked        = "blocked"
	TaskFailed         = "failed"
	TaskReworkRequired = "rework-required"
	TaskSkipped        = "skipped"
)

// TaskRules holds the rules of the task graph that do not depend on infrastructure.
type TaskRules struct {
	glob  utilities.Glob
	graph Graph
}

var satisfiedDependencyStates = map[string]bool{TaskVerified: true, TaskCompleted: true, TaskSkipped: true}

var workableTaskStates = map[string]bool{TaskReady: true, TaskSpecifying: true, TaskSpecified: true, TaskImplementing: true, TaskVerifying: true, TaskVerified: true, TaskReworkRequired: true}

// DependenciesSatisfied reports whether every dependency of a task is verified, completed or skipped.
func (TaskRules) DependenciesSatisfied(task entities.Task, states map[string]string) bool {
	for _, dependency := range task.Dependencies {
		if !satisfiedDependencyStates[states[dependency]] {
			return false
		}
	}
	return true
}

// Open returns the required tasks that are not verified, completed or skipped.
func (TaskRules) Open(graph entities.TaskGraph, states map[string]string) []entities.Task {
	open := []entities.Task{}
	for _, task := range graph.Tasks {
		if task.Required && !satisfiedDependencyStates[states[task.ID]] {
			open = append(open, task)
		}
	}
	return open
}

// Workable returns the tasks an executor can act on now, in graph order.
func (TaskRules) Workable(graph entities.TaskGraph, states map[string]string) []entities.Task {
	workable := []entities.Task{}
	for _, task := range graph.Tasks {
		if workableTaskStates[states[task.ID]] {
			workable = append(workable, task)
		}
	}
	return workable
}

// Cycle returns the tasks of a dependency cycle, or nothing when the graph is acyclic.
func (r TaskRules) Cycle(graph entities.TaskGraph) []string {
	nodes := []string{}
	edges := map[string][]string{}
	for _, task := range graph.Tasks {
		nodes = append(nodes, task.ID)
		edges[task.ID] = task.Dependencies
	}
	return r.graph.Cycle(nodes, edges)
}

// ScopesOverlap reports whether two write scopes may touch the same file.
// It compares the static prefixes of the patterns, which errs on the side of overlap.
func (r TaskRules) ScopesOverlap(first []string, second []string) bool {
	if len(first) == 0 || len(second) == 0 {
		return true
	}
	for _, left := range first {
		for _, right := range second {
			if r.patternsOverlap(left, right) {
				return true
			}
		}
	}
	return false
}

// InScope reports whether a path belongs to a write scope. An empty scope accepts everything.
func (r TaskRules) InScope(path string, scope []string) bool {
	if len(scope) == 0 {
		return true
	}
	for _, pattern := range scope {
		if r.glob.Matches(pattern, path) || strings.HasPrefix(path, strings.TrimSuffix(pattern, "/")+"/") {
			return true
		}
	}
	return false
}

func (r TaskRules) patternsOverlap(left string, right string) bool {
	for _, first := range r.glob.Expand(left) {
		for _, second := range r.glob.Expand(right) {
			firstDirectory, secondDirectory := r.scopeDirectory(first), r.scopeDirectory(second)
			if strings.HasPrefix(firstDirectory, secondDirectory) || strings.HasPrefix(secondDirectory, firstDirectory) {
				return true
			}
		}
	}
	return false
}

// scopeDirectory returns the directory a pattern is confined to, ending in a separator. The
// root is the empty directory, so it contains every other one.
// A literal path confines to itself: InScope treats it as a directory prefix, so docs holds
// docs/guide.md and has nothing in common with internal/billing.
func (r TaskRules) scopeDirectory(pattern string) string {
	if !strings.ContainsAny(pattern, "*?[{") {
		return strings.TrimSuffix(pattern, "/") + "/"
	}
	prefix := r.glob.StaticPrefix(pattern)
	if prefix == "." {
		return ""
	}
	return prefix + "/"
}
