package interfaces

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// SchemaCatalogRepository loads the schema catalog of the plugin.
type SchemaCatalogRepository interface {
	Load(ctx context.Context) (entities.SchemaCatalog, error)
}

// CollectionRepository loads the collection registry of the plugin.
type CollectionRepository interface {
	Load(ctx context.Context) (entities.CollectionSet, error)
}

// ReferenceRuleRepository loads the cross document reference rules of the plugin.
type ReferenceRuleRepository interface {
	Load(ctx context.Context) (entities.ReferenceRuleSet, error)
}

// PluginDocument is one parsed source of the plugin.
type PluginDocument struct {
	Path        string
	Format      string
	Document    XMLDocument
	Frontmatter entities.Frontmatter
}

// WorkspaceStore reads and writes files under one root directory on disk.
// Implementations must refuse paths that leave the root.
type WorkspaceStore interface {
	// Root returns the absolute path of the root directory.
	Root() string
	// Read returns the content of one file.
	Read(ctx context.Context, path string) ([]byte, error)
	// Write replaces a file atomically and creates missing directories.
	Write(ctx context.Context, path string, content []byte) error
	// Exists reports whether a file or directory exists.
	Exists(ctx context.Context, path string) bool
	// List returns the files that match a glob pattern.
	List(ctx context.Context, pattern string) ([]string, error)
	// Remove deletes one file.
	Remove(ctx context.Context, path string) error
}

// CollectionReader parses the documents of a collection wherever its scope lives.
type CollectionReader interface {
	// Documents returns the parsed documents of a collection.
	Documents(ctx context.Context, collectionID string, scope entities.ScopeContext) ([]XMLDocument, error)
}
