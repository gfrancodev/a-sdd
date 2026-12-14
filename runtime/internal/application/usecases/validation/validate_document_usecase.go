package validation

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// ValidateDocumentInput names the file to validate.
type ValidateDocumentInput struct {
	Path string
}

// ValidateDocumentUseCase validates one document: well formed, schema of its root element and assertions.
type ValidateDocumentUseCase struct {
	files       interfaces.LocalFileReader
	resources   interfaces.ResourceStore
	engine      interfaces.XMLEngine
	frontmatter interfaces.FrontmatterReader
	catalog     interfaces.SchemaCatalogRepository
	layout      policies.PluginLayout
}

// NewValidateDocumentUseCase creates the use case.
func NewValidateDocumentUseCase(files interfaces.LocalFileReader, resources interfaces.ResourceStore, engine interfaces.XMLEngine, frontmatter interfaces.FrontmatterReader, catalog interfaces.SchemaCatalogRepository) *ValidateDocumentUseCase {
	return &ValidateDocumentUseCase{files: files, resources: resources, engine: engine, frontmatter: frontmatter, catalog: catalog}
}

// Execute validates the document and returns the report.
func (u *ValidateDocumentUseCase) Execute(ctx context.Context, input ValidateDocumentInput) (entities.ValidationReport, error) {
	source, err := u.readSource(ctx, input)
	if err != nil {
		return entities.ValidationReport{}, err
	}
	document, parseIssues := u.parseDocument(ctx, source)
	if len(parseIssues) > 0 {
		return u.buildReport(input, parseIssues, nil, nil), nil
	}
	schemaIssues, err := u.checkSchema(ctx, document)
	if err != nil {
		return entities.ValidationReport{}, err
	}
	assertionIssues, err := u.checkAssertions(ctx, document)
	if err != nil {
		return entities.ValidationReport{}, err
	}
	return u.buildReport(input, parseIssues, schemaIssues, assertionIssues), nil
}

func (u *ValidateDocumentUseCase) readSource(ctx context.Context, input ValidateDocumentInput) (entities.DocumentSource, error) {
	content, err := u.files.Read(ctx, input.Path)
	if err != nil {
		return entities.DocumentSource{}, err
	}
	if u.layout.Format(input.Path) != policies.FormatMarkdownXML {
		return entities.DocumentSource{Label: input.Path, Content: content}, nil
	}
	_, source, err := u.frontmatter.Read(ctx, input.Path, content)
	return source, err
}

func (u *ValidateDocumentUseCase) parseDocument(ctx context.Context, source entities.DocumentSource) (interfaces.XMLDocument, []entities.ValidationIssue) {
	document, err := u.engine.Parse(ctx, source)
	if err != nil {
		return nil, []entities.ValidationIssue{entities.NewBlockingIssue(parseCheck, source.Label, 0, err.Error())}
	}
	return document, []entities.ValidationIssue{}
}

func (u *ValidateDocumentUseCase) checkSchema(ctx context.Context, document interfaces.XMLDocument) ([]entities.ValidationIssue, error) {
	catalog, err := u.catalog.Load(ctx)
	if err != nil {
		return nil, err
	}
	schemaPath, found := catalog.Resolve(document.RootName(), document.RootAttribute)
	if !found {
		return []entities.ValidationIssue{entities.NewBlockingIssue(schemaCheck, document.Label(), 0, "no schema is registered for root element "+document.RootName())}, nil
	}
	return u.engine.ValidateSchema(ctx, document, schemaPath)
}

func (u *ValidateDocumentUseCase) checkAssertions(ctx context.Context, document interfaces.XMLDocument) ([]entities.ValidationIssue, error) {
	assertionsPath := assertionsDirectory + document.RootName() + assertionsExtension
	if !u.resources.Exists(ctx, assertionsPath) {
		return []entities.ValidationIssue{}, nil
	}
	return u.engine.ValidateAssertions(ctx, document, assertionsPath)
}

func (u *ValidateDocumentUseCase) buildReport(input ValidateDocumentInput, parseIssues []entities.ValidationIssue, schemaIssues []entities.ValidationIssue, assertionIssues []entities.ValidationIssue) entities.ValidationReport {
	report := entities.NewValidationReport(input.Path).
		WithCheck(parseCheck, parseIssues).
		WithCheck(schemaCheck, schemaIssues).
		WithCheck(assertionCheck, assertionIssues)
	report.Documents = 1
	return report
}
