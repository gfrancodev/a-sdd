package policies

import (
	"regexp"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	// IndexReferenceTag marks the registered queries that resolve typed references. The type
	// of the reference is the first segment of the identifier of the query, so policy.get and
	// policy.protocol both resolve policy:ID, in registry order.
	IndexReferenceTag = "reference"

	indexReferenceSeparator = "."
)

var indexTypedReference = regexp.MustCompile(`^([a-z][a-z0-9-]*):(.+)$`)

// IndexReferences reads the references an agent uses to name a document or a record:
// a typed reference such as glossary:delegate or gate:task.verification, the identifier of a
// collection, the identifier of an index resource or a path from the plugin root.
type IndexReferences struct{}

// Parse splits a reference into its type and identifier. A reference without a type keeps
// the whole text as identifier.
func (IndexReferences) Parse(text string) entities.KnowledgeReference {
	trimmed := strings.TrimSpace(text)
	parts := indexTypedReference.FindStringSubmatch(trimmed)
	if parts == nil {
		return entities.KnowledgeReference{Text: trimmed, ID: trimmed}
	}
	return entities.KnowledgeReference{Text: trimmed, Type: parts[1], ID: parts[2]}
}

// Queries returns the registered queries that resolve a reference type, in registry order.
func (r IndexReferences) Queries(registry entities.QueryRegistry, referenceType string) []entities.QueryDefinition {
	selected := []entities.QueryDefinition{}
	for _, query := range registry.Tagged(IndexReferenceTag) {
		if r.typeOf(query) == referenceType {
			selected = append(selected, query)
		}
	}
	return selected
}

// Types returns the reference types the registry resolves, in registry order.
func (r IndexReferences) Types(registry entities.QueryRegistry) []string {
	seen := map[string]bool{}
	types := []string{}
	for _, query := range registry.Tagged(IndexReferenceTag) {
		name := r.typeOf(query)
		if seen[name] {
			continue
		}
		seen[name] = true
		types = append(types, name)
	}
	return types
}

// Parameter returns the parameter of a reference query that receives the identifier: its
// first required parameter.
func (IndexReferences) Parameter(query entities.QueryDefinition) (string, bool) {
	for _, parameter := range query.Parameters {
		if parameter.Required {
			return parameter.Name, true
		}
	}
	return "", false
}

func (IndexReferences) typeOf(query entities.QueryDefinition) string {
	name, _, _ := strings.Cut(query.ID, indexReferenceSeparator)
	return name
}
