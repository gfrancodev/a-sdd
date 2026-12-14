// Package knowledge holds the use cases that let an agent read the semantic base by
// fragment: skills by section, resources by reference and a searchable index.
package knowledge

import (
	"context"
	"sort"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// PluginSource is one source file of the plugin as it was read. Document is nil when the
// format carries no XML.
type PluginSource struct {
	Path        string
	Format      string
	Bytes       int
	Content     []byte
	Frontmatter entities.Frontmatter
	Document    interfaces.XMLDocument
}

// pluginCollections are the collections whose files this context may read by path.
var pluginCollections = []string{policies.IndexSourcesCollection, policies.IndexCollection}

// parsedFormats are the formats read as XML. A schema is an XML document too.
var parsedFormats = map[string]bool{
	policies.FormatXML:         true,
	policies.FormatMarkdownXML: true,
	policies.FormatSchema:      true,
}

// PluginDocuments reads the source files of the plugin, one at a time, and only the files
// the collection registry declares.
type PluginDocuments struct {
	resources   interfaces.ResourceStore
	engine      interfaces.XMLEngine
	frontmatter interfaces.FrontmatterReader
	collections interfaces.CollectionRepository
	layout      policies.PluginLayout
}

// NewPluginDocuments creates the reader over the plugin resources.
func NewPluginDocuments(resources interfaces.ResourceStore, engine interfaces.XMLEngine, frontmatter interfaces.FrontmatterReader, collections interfaces.CollectionRepository) *PluginDocuments {
	return &PluginDocuments{resources: resources, engine: engine, frontmatter: frontmatter, collections: collections}
}

// Origin tells where the plugin sources come from.
func (d *PluginDocuments) Origin() string { return d.resources.Origin() }

// Paths returns the path of every declared source file of the plugin, sorted.
func (d *PluginDocuments) Paths(ctx context.Context) ([]string, error) {
	set, err := d.collections.Load(ctx)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	paths := []string{}
	for _, id := range pluginCollections {
		collection, found := set.Find(id)
		if !found {
			return nil, domainerrors.New(domainerrors.CollectionUnknown, id)
		}
		listed, err := d.resources.List(ctx, collection.Pattern)
		if err != nil {
			return nil, err
		}
		for _, path := range listed {
			if !seen[path] {
				seen[path] = true
				paths = append(paths, path)
			}
		}
	}
	sort.Strings(paths)
	return paths, nil
}

// Declared reports whether a path is a declared source file of the plugin.
func (d *PluginDocuments) Declared(ctx context.Context, path string) (bool, error) {
	paths, err := d.Paths(ctx)
	if err != nil {
		return false, err
	}
	position := sort.SearchStrings(paths, path)
	return position < len(paths) && paths[position] == path, nil
}

// Exists reports whether the plugin holds a file.
func (d *PluginDocuments) Exists(ctx context.Context, path string) bool {
	return d.resources.Exists(ctx, path)
}

// Load reads one source file and parses it when its format carries XML.
func (d *PluginDocuments) Load(ctx context.Context, path string) (PluginSource, error) {
	content, err := d.resources.Read(ctx, path)
	if err != nil {
		return PluginSource{}, err
	}
	source := PluginSource{Path: path, Format: d.layout.Format(path), Bytes: len(content), Content: content}
	if !parsedFormats[source.Format] {
		return source, nil
	}
	body := entities.DocumentSource{Label: path, Content: content}
	if source.Format == policies.FormatMarkdownXML {
		source.Frontmatter, body, err = d.frontmatter.Read(ctx, path, content)
	}
	if err != nil {
		return PluginSource{}, err
	}
	source.Document, err = d.engine.Parse(ctx, body)
	if err != nil {
		return PluginSource{}, err
	}
	return source, nil
}
