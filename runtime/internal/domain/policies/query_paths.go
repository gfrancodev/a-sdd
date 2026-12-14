package policies

import "github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"

const (
	queryProjectPrefix = ".sdd/"
	queryMachinePrefix = "~/.a-sdd/"
)

// queryPathPrefixes tell where the documents of a scope live. Plugin documents are named
// from the plugin root.
var queryPathPrefixes = map[entities.CollectionScope]string{
	entities.ScopeMachine: queryMachinePrefix,
	entities.ScopeProject: queryProjectPrefix,
	entities.ScopeDemand:  queryProjectPrefix,
	entities.ScopeTask:    queryProjectPrefix,
}

// QueryPaths names a document the way an agent can open it.
type QueryPaths struct{}

// Display returns the path of a document of a scope, from the plugin root, from the project
// root or from the home of the user.
func (QueryPaths) Display(scope entities.CollectionScope, label string) string {
	return queryPathPrefixes[scope] + label
}
