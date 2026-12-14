package entities

// QueryParameterType names the shape a parameter value must have before it is bound.
type QueryParameterType string

const (
	QueryParameterString     QueryParameterType = "string"
	QueryParameterIdentifier QueryParameterType = "identifier"
	QueryParameterRecord     QueryParameterType = "record"
	QueryParameterName       QueryParameterType = "name"
	QueryParameterInteger    QueryParameterType = "integer"
	QueryParameterBoolean    QueryParameterType = "boolean"
)

// QueryParameter is one named value a registered query accepts. The value is bound to
// the variable of the same name and never enters the expression text.
type QueryParameter struct {
	Name        string
	Type        QueryParameterType
	Required    bool
	Default     string
	HasDefault  bool
	Pattern     string
	Description string
}

// QueryBinding exposes the documents of one more collection to the expression under a variable.
type QueryBinding struct {
	Variable   string
	Collection string
}

// QueryDefinition is one registered, read only query.
type QueryDefinition struct {
	ID          string
	Collection  string
	Scope       CollectionScope
	Description string
	Tags        []string
	Limit       int
	Parameters  []QueryParameter
	Bindings    []QueryBinding
	Expression  string
}

// HasTag reports whether the query carries a tag.
func (d QueryDefinition) HasTag(tag string) bool {
	for _, current := range d.Tags {
		if current == tag {
			return true
		}
	}
	return false
}

// Variables returns the names the expression may read: parameters first, then bindings.
func (d QueryDefinition) Variables() []string {
	names := make([]string, 0, len(d.Parameters)+len(d.Bindings))
	for _, parameter := range d.Parameters {
		names = append(names, parameter.Name)
	}
	for _, binding := range d.Bindings {
		names = append(names, binding.Variable)
	}
	return names
}

// QueryRegistry is the catalog of registered queries.
type QueryRegistry struct {
	Queries []QueryDefinition
}

// Find returns one query by identifier.
func (r QueryRegistry) Find(id string) (QueryDefinition, bool) {
	for _, query := range r.Queries {
		if query.ID == id {
			return query, true
		}
	}
	return QueryDefinition{}, false
}

// Tagged returns the queries that carry a tag, or every query when the tag is empty.
func (r QueryRegistry) Tagged(tag string) []QueryDefinition {
	selected := []QueryDefinition{}
	for _, query := range r.Queries {
		if tag == "" || query.HasTag(tag) {
			selected = append(selected, query)
		}
	}
	return selected
}

// QueryFunctionReference is one function an expression calls or names. Standard tells
// whether the standard library has that function with that number of arguments.
type QueryFunctionReference struct {
	Namespace string
	Name      string
	Arity     int
	Standard  bool
}

// QueryExpressionProfile is what static analysis found in an expression before it runs.
type QueryExpressionProfile struct {
	Functions     []QueryFunctionReference
	FreeVariables []string
}

// QueryScope names the demand and the task a scoped collection is read for.
type QueryScope struct {
	Demand string
	Task   string
}

// QueryRequest is one evaluation asked of the query engine. Values travel in Variables and
// are bound by the engine. They are never part of Expression.
type QueryRequest struct {
	Query      string
	Collection string
	Scope      QueryScope
	Expression string
	Variables  map[string]string
	Bindings   []QueryBinding
	Declared   int
	Requested  int
}

// QueryTarget is a collection resolved to the place its documents live.
type QueryTarget struct {
	Collection Collection
	Context    ScopeContext
}

// QueryBounds limits what one result may carry.
type QueryBounds struct {
	Items int
	Bytes int
}

// QueryItem is one matched fragment with its origin.
type QueryItem struct {
	Collection string
	Path       string
	Line       int
	Kind       string
	Name       string
	Value      string
	Bytes      int
	Truncated  bool
}

// QueryEvaluation is the raw outcome of running an expression over a collection.
type QueryEvaluation struct {
	Target    QueryTarget
	Documents int
	Items     []QueryItem
	Exhausted bool
}

// QueryResult is the bounded answer to a query.
type QueryResult struct {
	Query      string
	Collection string
	Scope      CollectionScope
	Demand     string
	Task       string
	Documents  int
	Items      []QueryItem
	Bytes      int
	Limit      int
	Truncated  bool
	Truncation string
}
