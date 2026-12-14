// Package interfaces declares the ports the application layer depends on.
package interfaces

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// XMLDocument is a parsed document held by the XML engine.
type XMLDocument interface {
	// Label returns the path or name used in messages.
	Label() string
	// RootName returns the local name of the root element.
	RootName() string
	// RootNamespace returns the namespace of the root element, empty for the core vocabulary.
	RootNamespace() string
	// RootAttribute returns one attribute of the root element.
	RootAttribute(name string) (string, bool)
}

// XPathRequest is one evaluation. Values never enter the expression text:
// texts and documents are bound to variables by the engine.
type XPathRequest struct {
	Expression     string
	Context        XMLDocument
	Texts          map[string]string
	Documents      map[string][]XMLDocument
	OperationLimit int
}

// AttributeUpdate sets one attribute on every element selected by the expression.
type AttributeUpdate struct {
	Expression string
	Texts      map[string]string
	Attribute  string
	Value      string
}

// XMLEngine parses, validates, queries and rewrites XML documents.
// Implementations must refuse document type declarations, external entities and network access.
type XMLEngine interface {
	// Parse reads a document.
	Parse(ctx context.Context, source entities.DocumentSource) (XMLDocument, error)
	// ValidateSchema checks a document against an XSD file of the plugin resources.
	ValidateSchema(ctx context.Context, document XMLDocument, schemaPath string) ([]entities.ValidationIssue, error)
	// ValidateAssertions checks a document against a Schematron file of the plugin resources.
	ValidateAssertions(ctx context.Context, document XMLDocument, assertionsPath string) ([]entities.ValidationIssue, error)
	// CheckSchema compiles an XSD file and reports why it does not compile.
	CheckSchema(ctx context.Context, schemaPath string) error
	// CheckAssertions compiles a Schematron file and reports why it does not compile.
	CheckAssertions(ctx context.Context, assertionsPath string) error
	// CheckExpression compiles an XPath expression without evaluating it.
	CheckExpression(ctx context.Context, expression string) error
	// Evaluate runs an XPath 3.1 expression.
	Evaluate(ctx context.Context, request XPathRequest) ([]entities.XMLItem, error)
	// UpdateAttributes applies an attribute update and returns how many elements changed.
	UpdateAttributes(ctx context.Context, document XMLDocument, update AttributeUpdate) (int, error)
	// Serialize writes the document back to text.
	Serialize(ctx context.Context, document XMLDocument) ([]byte, error)
	// Canonicalize returns the canonical form used for hashing.
	Canonicalize(ctx context.Context, document XMLDocument) ([]byte, error)
}
