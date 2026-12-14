package knowledge

import (
	"context"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	// describeExpression returns the title and the description of a document as two strings.
	describeExpression = `(normalize-space(string((/*/title, /*/identity/name)[1])), normalize-space(string((/*/description, /*/mission, /*/identity/mission, /*/purpose, /*/preamble, /*/*[local-name() = 'annotation']/*[local-name() = 'documentation'])[1])))`
	// recordsExpression selects every addressable record of a document.
	recordsExpression = `/*//*[@id] | /glossary/element[@name]`

	schemaKind         = "schema"
	schemaNamespace    = "http://www.w3.org/2001/XMLSchema"
	attributeID        = "id"
	attributeName      = "name"
	descriptionLength  = 160
	summaryLength      = 160
	sentenceEnd        = ". "
	glossaryKind       = "glossary"
	definitionsQuery   = "/glossary/element"
	describeTitle      = 0
	describeSummary    = 1
	describeItemsCount = 2
)

var (
	markupTag         = regexp.MustCompile(`<[^>]*>`)
	definitionElement = regexp.MustCompile(`(?s)<definition>(.*?)</definition>`)
	markupEntities    = strings.NewReplacer("&lt;", "<", "&gt;", ">", "&quot;", `"`, "&apos;", "'", "&#39;", "'", "&#34;", `"`, "&amp;", "&")
)

// IndexGenerator derives the index of the plugin from its sources: one resource per
// document, and for search one entry per document and per record inside it. Nothing is
// stored, so what it returns never drifts from the sources.
type IndexGenerator struct {
	documents *PluginDocuments
	engine    interfaces.XMLEngine
	skills    interfaces.KnowledgeSkillRepository
	layout    policies.IndexLayout
}

// NewIndexGenerator creates the generator.
func NewIndexGenerator(documents *PluginDocuments, engine interfaces.XMLEngine, skills interfaces.KnowledgeSkillRepository) *IndexGenerator {
	return &IndexGenerator{documents: documents, engine: engine, skills: skills}
}

// Resources returns one resource per document of the plugin, ordered by kind and path.
func (g *IndexGenerator) Resources(ctx context.Context) ([]entities.IndexResource, error) {
	resources, _, err := g.walk(ctx, false)
	return resources, err
}

// Entries returns what a search looks at: one entry per document and one per record.
func (g *IndexGenerator) Entries(ctx context.Context) ([]entities.IndexResource, []entities.IndexEntry, error) {
	return g.walk(ctx, true)
}

func (g *IndexGenerator) walk(ctx context.Context, withRecords bool) ([]entities.IndexResource, []entities.IndexEntry, error) {
	paths, err := g.documents.Paths(ctx)
	if err != nil {
		return nil, nil, err
	}
	skills, err := g.skillsByPath(ctx)
	if err != nil {
		return nil, nil, err
	}
	resources := []entities.IndexResource{}
	entries := []entities.IndexEntry{}
	definitions := map[string]string{}
	for _, path := range paths {
		if !g.layout.Indexed(path, policies.PluginLayout{}.Format(path)) {
			continue
		}
		source, err := g.documents.Load(ctx, path)
		if err != nil {
			return nil, nil, err
		}
		resource, entry, err := g.describe(ctx, source, skills[path])
		if err != nil {
			return nil, nil, err
		}
		resources = append(resources, resource)
		entries = append(entries, entry)
		if err := g.define(ctx, source, resource, definitions); err != nil {
			return nil, nil, err
		}
		if !withRecords || resource.Kind == schemaKind {
			continue
		}
		records, err := recordEntries(ctx, g.engine, source.Document, entities.ScopePlugin, entities.IndexScopePlugin)
		if err != nil {
			return nil, nil, err
		}
		entries = append(entries, records...)
	}
	sort.SliceStable(resources, func(left int, right int) bool {
		if resources[left].Kind != resources[right].Kind {
			return resources[left].Kind < resources[right].Kind
		}
		return resources[left].Path < resources[right].Path
	})
	return g.unique(g.explain(resources, definitions)), entries, nil
}

// define collects, from a glossary document, what each element of the vocabulary is.
func (g *IndexGenerator) define(ctx context.Context, source PluginSource, resource entities.IndexResource, definitions map[string]string) error {
	if resource.Kind != glossaryKind {
		return nil
	}
	elements, err := g.engine.Evaluate(ctx, interfaces.XPathRequest{Expression: definitionsQuery, Context: source.Document})
	if err != nil {
		return err
	}
	for _, element := range elements {
		name, _ := element.Attribute(attributeName)
		definitions[name] = definitionOf(element.Markup)
	}
	return nil
}

// explain gives a resource that states nothing about itself the definition the glossary
// gives of its kind.
func (*IndexGenerator) explain(resources []entities.IndexResource, definitions map[string]string) []entities.IndexResource {
	for position, resource := range resources {
		if resource.Description == "" {
			resources[position].Description = shorten(definitions[resource.Kind], descriptionLength)
		}
	}
	return resources
}

func (g *IndexGenerator) skillsByPath(ctx context.Context) (map[string]entities.KnowledgeSkill, error) {
	skills, err := g.skills.Skills(ctx)
	if err != nil {
		return nil, err
	}
	byPath := map[string]entities.KnowledgeSkill{}
	for _, skill := range skills {
		byPath[skill.Path] = skill
	}
	return byPath, nil
}

// describe builds the resource and the search entry of one document.
func (g *IndexGenerator) describe(ctx context.Context, source PluginSource, skill entities.KnowledgeSkill) (entities.IndexResource, entities.IndexEntry, error) {
	title, summary, err := describeDocument(ctx, g.engine, source.Document)
	if err != nil {
		return entities.IndexResource{}, entities.IndexEntry{}, err
	}
	description := firstText(skill.Description, source.Frontmatter.Description, summary, title)
	resource := entities.IndexResource{
		ID:           g.layout.Identifier(source.Path),
		Path:         source.Path,
		Kind:         documentKind(source.Document),
		Loading:      g.layout.Loading(source.Path, skill),
		Description:  shorten(description, descriptionLength),
		Keywords:     skill.Keywords,
		Capabilities: skill.Capabilities,
	}
	entry := entities.IndexEntry{
		ID:       resource.ID,
		Kind:     resource.Kind,
		Title:    firstText(title, source.Frontmatter.Name),
		Summary:  shorten(description, summaryLength),
		Path:     source.Path,
		Line:     1,
		Scope:    entities.IndexScopePlugin,
		Level:    entities.IndexLevelDocument,
		Keywords: skill.Keywords,
	}
	return resource, entry, nil
}

// unique keeps identifiers distinct: a second resource with an identifier already taken is
// named by its path instead.
func (*IndexGenerator) unique(resources []entities.IndexResource) []entities.IndexResource {
	taken := map[string]bool{}
	for position, resource := range resources {
		if taken[resource.ID] {
			resources[position].ID = resource.Path
		}
		taken[resources[position].ID] = true
	}
	return resources
}

// describeDocument returns the title and the description a document states about itself.
func describeDocument(ctx context.Context, engine interfaces.XMLEngine, document interfaces.XMLDocument) (string, string, error) {
	items, err := engine.Evaluate(ctx, interfaces.XPathRequest{Expression: describeExpression, Context: document})
	if err != nil {
		return "", "", err
	}
	if len(items) < describeItemsCount {
		return "", "", nil
	}
	return items[describeTitle].Value, items[describeSummary].Value, nil
}

// recordEntries returns one search entry per addressable record of a document.
func recordEntries(ctx context.Context, engine interfaces.XMLEngine, document interfaces.XMLDocument, collectionScope entities.CollectionScope, scope string) ([]entities.IndexEntry, error) {
	items, err := engine.Evaluate(ctx, interfaces.XPathRequest{Expression: recordsExpression, Context: document})
	if err != nil {
		return nil, err
	}
	entries := make([]entities.IndexEntry, 0, len(items))
	for _, item := range items {
		identifier, _ := item.Attribute(attributeID)
		name, _ := item.Attribute(attributeName)
		entries = append(entries, entities.IndexEntry{
			ID:      firstText(identifier, name),
			Kind:    item.Name,
			Summary: shorten(plainText(item.Markup), summaryLength),
			Path:    policies.QueryPaths{}.Display(collectionScope, item.Source),
			Line:    item.Line,
			Scope:   scope,
			Level:   entities.IndexLevelRecord,
		})
	}
	return entries, nil
}

// documentKind names what a document is: its root element, or schema for an XSD file.
func documentKind(document interfaces.XMLDocument) string {
	if document.RootNamespace() == schemaNamespace {
		return schemaKind
	}
	return document.RootName()
}

func firstText(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func singleLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// definitionOf returns the definition a glossary element gives, from its markup.
func definitionOf(markup string) string {
	found := definitionElement.FindStringSubmatch(markup)
	if found == nil {
		return ""
	}
	return plainText(found[1])
}

// plainText returns the text of a fragment with its tags removed, the text of each child
// kept apart from the next.
func plainText(markup string) string {
	return singleLine(markupEntities.Replace(markupTag.ReplaceAllString(markup, " ")))
}

// shorten makes a text fit a number of bytes: it keeps the whole sentences that fit, or,
// when the first sentence alone does not fit, the whole words that fit.
func shorten(text string, length int) string {
	if len(text) <= length {
		return text
	}
	end := length
	for end > 0 && !utf8.RuneStart(text[end]) {
		end--
	}
	cut := text[:end]
	if sentence := strings.LastIndex(cut, sentenceEnd); sentence > 0 {
		return cut[:sentence+1]
	}
	if space := strings.LastIndex(cut, " "); space > 0 {
		cut = cut[:space]
	}
	return strings.TrimRight(cut, " ,;:")
}
