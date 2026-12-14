package validation

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	pluginSubject     = "plugin"
	sourcesCollection = "plugin.sources"
	parseCheck        = "well-formed"
)

// ValidatePluginUseCase runs the self validation of the semantic base:
// every source is parsed and every registered checker inspects the result.
type ValidatePluginUseCase struct {
	resources   interfaces.ResourceStore
	engine      interfaces.XMLEngine
	frontmatter interfaces.FrontmatterReader
	collections interfaces.CollectionRepository
	layout      policies.PluginLayout
	checkers    []PluginChecker
}

// NewValidatePluginUseCase creates the use case with its ordered checkers.
func NewValidatePluginUseCase(resources interfaces.ResourceStore, engine interfaces.XMLEngine, frontmatter interfaces.FrontmatterReader, collections interfaces.CollectionRepository, checkers []PluginChecker) *ValidatePluginUseCase {
	return &ValidatePluginUseCase{resources: resources, engine: engine, frontmatter: frontmatter, collections: collections, checkers: checkers}
}

// Execute validates the plugin sources and returns the report.
func (u *ValidatePluginUseCase) Execute(ctx context.Context) (entities.ValidationReport, error) {
	collections, err := u.loadCollections(ctx)
	if err != nil {
		return entities.ValidationReport{}, err
	}
	files, err := u.listFiles(ctx, collections)
	if err != nil {
		return entities.ValidationReport{}, err
	}
	set, parseIssues, err := u.parseDocuments(ctx, files)
	if err != nil {
		return entities.ValidationReport{}, err
	}
	return u.runCheckers(ctx, set, collections, parseIssues)
}

func (u *ValidatePluginUseCase) loadCollections(ctx context.Context) (entities.CollectionSet, error) {
	return u.collections.Load(ctx)
}

func (u *ValidatePluginUseCase) listFiles(ctx context.Context, collections entities.CollectionSet) ([]PluginFile, error) {
	sources, found := collections.Find(sourcesCollection)
	if !found {
		return nil, domainerrors.New(domainerrors.ResourceNotFound, "collection "+sourcesCollection)
	}
	paths, err := u.resources.List(ctx, sources.Pattern)
	if err != nil {
		return nil, err
	}
	files := make([]PluginFile, 0, len(paths))
	for _, path := range paths {
		files = append(files, PluginFile{Path: path, Format: u.layout.Format(path)})
	}
	return files, nil
}

func (u *ValidatePluginUseCase) parseDocuments(ctx context.Context, files []PluginFile) (PluginDocumentSet, []entities.ValidationIssue, error) {
	set := PluginDocumentSet{Files: files, Documents: []interfaces.PluginDocument{}}
	issues := []entities.ValidationIssue{}
	for _, file := range files {
		if !u.layout.IsDocument(file.Format) {
			continue
		}
		content, err := u.resources.Read(ctx, file.Path)
		if err != nil {
			return PluginDocumentSet{}, nil, err
		}
		source := entities.DocumentSource{Label: file.Path, Content: content}
		frontmatter := entities.Frontmatter{}
		if file.Format == policies.FormatMarkdownXML {
			frontmatter, source, err = u.frontmatter.Read(ctx, file.Path, content)
		}
		if err != nil {
			issues = append(issues, entities.NewBlockingIssue(parseCheck, file.Path, 1, err.Error()))
			continue
		}
		document, err := u.engine.Parse(ctx, source)
		if err != nil {
			issues = append(issues, entities.NewBlockingIssue(parseCheck, file.Path, 0, err.Error()))
			continue
		}
		set.Documents = append(set.Documents, interfaces.PluginDocument{Path: file.Path, Format: file.Format, Document: document, Frontmatter: frontmatter})
	}
	return set, issues, nil
}

func (u *ValidatePluginUseCase) runCheckers(ctx context.Context, set PluginDocumentSet, collections entities.CollectionSet, parseIssues []entities.ValidationIssue) (entities.ValidationReport, error) {
	report := entities.NewValidationReport(pluginSubject).WithCheck(parseCheck, parseIssues)
	report.Documents = len(set.Documents)
	for _, checker := range u.checkers {
		issues, err := checker.Check(ctx, set, collections)
		if err != nil {
			return entities.ValidationReport{}, err
		}
		report = report.WithCheck(checker.Name(), issues)
	}
	return report, nil
}
