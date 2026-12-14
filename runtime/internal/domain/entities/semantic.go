package entities

// SchemaBinding maps a root element, and optionally one of its attributes, to a schema file.
type SchemaBinding struct {
	Root      string
	Attribute string
	Value     string
	Path      string
}

// SchemaCatalog selects the schema of a document.
type SchemaCatalog struct {
	Bindings []SchemaBinding
}

// Resolve returns the schema path for a root element. The attribute function reads
// attributes of the root element when a binding discriminates by attribute.
func (c SchemaCatalog) Resolve(root string, attribute func(name string) (string, bool)) (string, bool) {
	for _, binding := range c.Bindings {
		if binding.Root != root {
			continue
		}
		if binding.Attribute == "" {
			return binding.Path, true
		}
		value, found := attribute(binding.Attribute)
		if found && value == binding.Value {
			return binding.Path, true
		}
	}
	return "", false
}

// Roots returns the distinct root element names of the catalog.
func (c SchemaCatalog) Roots() []string {
	seen := map[string]bool{}
	roots := []string{}
	for _, binding := range c.Bindings {
		if seen[binding.Root] {
			continue
		}
		seen[binding.Root] = true
		roots = append(roots, binding.Root)
	}
	return roots
}

// CollectionScope says where the documents of a collection live.
type CollectionScope string

const (
	ScopePlugin  CollectionScope = "plugin"
	ScopeMachine CollectionScope = "machine"
	ScopeProject CollectionScope = "project"
	ScopeDemand  CollectionScope = "demand"
	ScopeTask    CollectionScope = "task"
)

const (
	FormatXML         = "xml"
	FormatMarkdownXML = "markdown-xml"
)

// Collection is a named set of documents that queries, gates and rules can address.
type Collection struct {
	ID          string
	Scope       CollectionScope
	Pattern     string
	Format      string
	Description string
}

// CollectionSet is the registry of collections.
type CollectionSet struct {
	Collections []Collection
}

// Find returns one collection by identifier.
func (s CollectionSet) Find(id string) (Collection, bool) {
	for _, collection := range s.Collections {
		if collection.ID == id {
			return collection, true
		}
	}
	return Collection{}, false
}

// ScopeContext carries what is needed to locate scoped collections.
type ScopeContext struct {
	DemandID string
	TaskID   string
	// ResourceID narrows a gate about workspace resources to the one being removed. Empty, the
	// gate judges every resource of the demand.
	ResourceID string
}

// ReferenceTarget is a set of identifiers that references may point to.
type ReferenceTarget struct {
	ID         string
	Collection string
	Select     string
}

// ReferenceRule states that every value selected must exist in a target set.
type ReferenceRule struct {
	ID         string
	Collection string
	Select     string
	Target     string
	Message    string
}

// ReferenceRuleSet is the declarative cross document integrity model.
type ReferenceRuleSet struct {
	Targets []ReferenceTarget
	Rules   []ReferenceRule
}
