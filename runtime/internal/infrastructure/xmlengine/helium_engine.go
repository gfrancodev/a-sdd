package xmlengine

import (
	"bytes"
	"context"
	"io/fs"
	"path"
	"strings"
	"sync"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/lestrrat-go/helium"
	"github.com/lestrrat-go/helium/c14n"
	"github.com/lestrrat-go/helium/schematron"
	"github.com/lestrrat-go/helium/xpath3"
	"github.com/lestrrat-go/helium/xsd"
)

const (
	checkSchema           = "schema"
	checkAssertions       = "assertions"
	defaultOperationLimit = 2_000_000
	maximumDepth          = 256
)

var doctypeMarker = []byte("<!DOCTYPE")

var nodeKinds = map[helium.ElementType]string{
	helium.ElementNode:   "element",
	helium.AttributeNode: "attribute",
	helium.TextNode:      "text",
	helium.DocumentNode:  "document",
	helium.CommentNode:   "comment",
}

// HeliumEngine is the XML engine of the runtime.
// The parser keeps the secure defaults of the toolkit: no external entities,
// no file access outside the confined file system and no network.
type HeliumEngine struct {
	fileSystem  fs.FS
	mutex       sync.Mutex
	schemas     map[string]*xsd.Schema
	assertions  map[string]*schematron.Schema
	expressions map[string]*xpath3.Expression
}

// NewHeliumEngine creates an engine that loads schemas and assertions from the given file system.
func NewHeliumEngine(fileSystem fs.FS) *HeliumEngine {
	return &HeliumEngine{
		fileSystem:  slashFileSystem{inner: fileSystem},
		schemas:     map[string]*xsd.Schema{},
		assertions:  map[string]*schematron.Schema{},
		expressions: map[string]*xpath3.Expression{},
	}
}

// Parse reads a document and refuses document type declarations.
func (e *HeliumEngine) Parse(ctx context.Context, source entities.DocumentSource) (interfaces.XMLDocument, error) {
	if bytes.Contains(source.Content, doctypeMarker) {
		return nil, domainerrors.New(domainerrors.XMLDoctypeForbidden, source.Label)
	}
	tree, err := helium.NewParser().MaxDepth(maximumDepth).Parse(ctx, source.Content)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.XMLMalformed, err, source.Label+": "+err.Error())
	}
	if tree.DocumentElement() == nil {
		return nil, domainerrors.New(domainerrors.XMLMalformed, source.Label+": no root element")
	}
	return &heliumDocument{label: source.Label, lineOffset: source.LineOffset, tree: tree}, nil
}

// ValidateSchema checks a document against an XSD file.
func (e *HeliumEngine) ValidateSchema(ctx context.Context, document interfaces.XMLDocument, schemaPath string) ([]entities.ValidationIssue, error) {
	handle, err := e.handle(document)
	if err != nil {
		return nil, err
	}
	schema, err := e.schema(ctx, schemaPath)
	if err != nil {
		return nil, err
	}
	collector := newIssueCollector(checkSchema, handle.label, handle.lineOffset)
	_ = xsd.NewValidator(schema).Label(handle.label).ErrorHandler(collector).Validate(ctx, handle.tree)
	return collector.issues, nil
}

// ValidateAssertions checks a document against a Schematron file.
func (e *HeliumEngine) ValidateAssertions(ctx context.Context, document interfaces.XMLDocument, assertionsPath string) ([]entities.ValidationIssue, error) {
	handle, err := e.handle(document)
	if err != nil {
		return nil, err
	}
	compiled, err := e.assertionSet(ctx, assertionsPath)
	if err != nil {
		return nil, err
	}
	collector := newIssueCollector(checkAssertions, handle.label, handle.lineOffset)
	_ = schematron.NewValidator(compiled).Label(handle.label).ErrorHandler(collector).Validate(ctx, handle.tree)
	return collector.issues, nil
}

// CheckSchema compiles an XSD file.
func (e *HeliumEngine) CheckSchema(ctx context.Context, schemaPath string) error {
	_, err := e.schema(ctx, schemaPath)
	return err
}

// CheckAssertions compiles a Schematron file.
func (e *HeliumEngine) CheckAssertions(ctx context.Context, assertionsPath string) error {
	_, err := e.assertionSet(ctx, assertionsPath)
	return err
}

// CheckExpression compiles an XPath expression.
func (e *HeliumEngine) CheckExpression(_ context.Context, expression string) error {
	_, err := e.expression(expression)
	return err
}

// Evaluate runs an XPath 3.1 expression with bound variables.
func (e *HeliumEngine) Evaluate(ctx context.Context, request interfaces.XPathRequest) ([]entities.XMLItem, error) {
	handle, err := e.handle(request.Context)
	if err != nil {
		return nil, err
	}
	compiled, err := e.expression(request.Expression)
	if err != nil {
		return nil, err
	}
	variables, err := e.variables(request.Texts, request.Documents)
	if err != nil {
		return nil, err
	}
	evaluator := xpath3.NewEvaluator(xpath3.DefaultEvaluatorOptions).Variables(variables).OpLimit(operationLimit(request.OperationLimit))
	result, err := evaluator.Evaluate(ctx, compiled, handle.tree)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.XMLEvaluationFailed, err, err.Error())
	}
	return e.items(result, handle)
}

// UpdateAttributes sets one attribute on every element selected by the expression.
func (e *HeliumEngine) UpdateAttributes(ctx context.Context, document interfaces.XMLDocument, update interfaces.AttributeUpdate) (int, error) {
	handle, err := e.handle(document)
	if err != nil {
		return 0, err
	}
	compiled, err := e.expression(update.Expression)
	if err != nil {
		return 0, err
	}
	variables, err := e.variables(update.Texts, nil)
	if err != nil {
		return 0, err
	}
	result, err := xpath3.NewEvaluator(xpath3.DefaultEvaluatorOptions).Variables(variables).OpLimit(defaultOperationLimit).Evaluate(ctx, compiled, handle.tree)
	if err != nil {
		return 0, domainerrors.Wrap(domainerrors.XMLEvaluationFailed, err, err.Error())
	}
	nodes, _ := xpath3.NodesFrom(result.Sequence())
	changed := 0
	for _, node := range nodes {
		element, isElement := helium.AsNode[*helium.Element](node)
		if !isElement {
			continue
		}
		if err := element.SetAttribute(update.Attribute, update.Value); err != nil {
			return changed, domainerrors.Wrap(domainerrors.XMLSerializationFailed, err, err.Error())
		}
		changed++
	}
	return changed, nil
}

// Serialize writes the document back to text.
func (e *HeliumEngine) Serialize(_ context.Context, document interfaces.XMLDocument) ([]byte, error) {
	handle, err := e.handle(document)
	if err != nil {
		return nil, err
	}
	buffer := &bytes.Buffer{}
	if err := helium.Write(buffer, handle.tree); err != nil {
		return nil, domainerrors.Wrap(domainerrors.XMLSerializationFailed, err, handle.label)
	}
	return buffer.Bytes(), nil
}

// Canonicalize returns the canonical form of the document.
func (e *HeliumEngine) Canonicalize(_ context.Context, document interfaces.XMLDocument) ([]byte, error) {
	handle, err := e.handle(document)
	if err != nil {
		return nil, err
	}
	output, err := c14n.NewCanonicalizer(c14n.C14N11).CanonicalizeTo(handle.tree)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.XMLSerializationFailed, err, handle.label)
	}
	return output, nil
}

func (e *HeliumEngine) handle(document interfaces.XMLDocument) (*heliumDocument, error) {
	handle, isHandle := document.(*heliumDocument)
	if !isHandle || handle == nil {
		return nil, domainerrors.New(domainerrors.ArgumentInvalid, "document was not parsed by this engine")
	}
	return handle, nil
}

func (e *HeliumEngine) schema(ctx context.Context, schemaPath string) (*xsd.Schema, error) {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	if cached, found := e.schemas[schemaPath]; found {
		return cached, nil
	}
	tree, err := e.parseResource(ctx, schemaPath)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.XMLSchemaUnavailable, err, schemaPath+": "+err.Error())
	}
	collector := newIssueCollector(checkSchema, schemaPath, 0)
	compiled, err := xsd.NewCompiler().FS(e.fileSystem).BaseDir(path.Dir(schemaPath)).Label(schemaPath).ErrorHandler(collector).Compile(ctx, tree)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.XMLSchemaUnavailable, err, schemaPath+": "+describe(err, collector))
	}
	e.schemas[schemaPath] = compiled
	return compiled, nil
}

func (e *HeliumEngine) assertionSet(ctx context.Context, assertionsPath string) (*schematron.Schema, error) {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	if cached, found := e.assertions[assertionsPath]; found {
		return cached, nil
	}
	tree, err := e.parseResource(ctx, assertionsPath)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.XMLAssertionsInvalid, err, assertionsPath+": "+err.Error())
	}
	collector := newIssueCollector(checkAssertions, assertionsPath, 0)
	compiled, err := schematron.NewCompiler().Label(assertionsPath).ErrorHandler(collector).Compile(ctx, tree)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.XMLAssertionsInvalid, err, assertionsPath+": "+describe(err, collector))
	}
	e.assertions[assertionsPath] = compiled
	return compiled, nil
}

func (e *HeliumEngine) expression(expression string) (*xpath3.Expression, error) {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	if cached, found := e.expressions[expression]; found {
		return cached, nil
	}
	compiled, err := xpath3.NewCompiler().Compile(expression)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.XMLExpressionInvalid, err, err.Error())
	}
	e.expressions[expression] = compiled
	return compiled, nil
}

func (e *HeliumEngine) parseResource(ctx context.Context, resourcePath string) (*helium.Document, error) {
	content, err := fs.ReadFile(e.fileSystem, resourcePath)
	if err != nil {
		return nil, err
	}
	return helium.NewParser().Parse(ctx, content)
}

func (e *HeliumEngine) variables(texts map[string]string, documents map[string][]interfaces.XMLDocument) (map[string]xpath3.Sequence, error) {
	variables := map[string]xpath3.Sequence{}
	for name, text := range texts {
		variables[name] = xpath3.SingleString(text)
	}
	for name, bound := range documents {
		items := xpath3.ItemSlice{}
		for _, document := range bound {
			handle, err := e.handle(document)
			if err != nil {
				return nil, err
			}
			items = append(items, xpath3.NodeItem{Node: handle.tree})
		}
		variables[name] = items
	}
	return variables, nil
}

func (e *HeliumEngine) items(result *xpath3.Result, context *heliumDocument) ([]entities.XMLItem, error) {
	nodes, areNodes := xpath3.NodesFrom(result.Sequence())
	if areNodes {
		return e.nodeItems(nodes, context), nil
	}
	atomics, err := result.Atomics()
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.XMLEvaluationFailed, err, err.Error())
	}
	items := make([]entities.XMLItem, 0, len(atomics))
	for _, atomic := range atomics {
		text, err := xpath3.AtomicToString(atomic)
		if err != nil {
			return nil, domainerrors.Wrap(domainerrors.XMLEvaluationFailed, err, err.Error())
		}
		items = append(items, entities.XMLItem{Kind: "atomic", Value: text, Source: context.label})
	}
	return items, nil
}

func (e *HeliumEngine) nodeItems(nodes []helium.Node, context *heliumDocument) []entities.XMLItem {
	items := make([]entities.XMLItem, 0, len(nodes))
	for _, node := range nodes {
		markup, _ := helium.WriteString(node)
		item := entities.XMLItem{
			Kind:       nodeKinds[node.Type()],
			Name:       node.Name(),
			Value:      string(node.Content()),
			Markup:     markup,
			Line:       node.Line() + context.lineOffset,
			Source:     context.label,
			Attributes: attributesOf(node),
		}
		items = append(items, item)
	}
	return items
}

func attributesOf(node helium.Node) []entities.XMLAttribute {
	element, isElement := helium.AsNode[*helium.Element](node)
	if !isElement {
		return []entities.XMLAttribute{}
	}
	attributes := []entities.XMLAttribute{}
	for _, attribute := range element.Attributes() {
		attributes = append(attributes, entities.XMLAttribute{Name: attribute.Name(), Value: string(attribute.Content())})
	}
	return attributes
}

func operationLimit(requested int) int {
	if requested > 0 {
		return requested
	}
	return defaultOperationLimit
}

func describe(err error, collector *issueCollector) string {
	messages := []string{err.Error()}
	for _, issue := range collector.issues {
		messages = append(messages, issue.Message)
	}
	return strings.Join(messages, "; ")
}

// slashFileSystem normalizes path separators so that schema includes resolve on every platform.
type slashFileSystem struct {
	inner fs.FS
}

func (s slashFileSystem) Open(name string) (fs.File, error) {
	return s.inner.Open(strings.ReplaceAll(name, `\`, "/"))
}
