package interfaces

import (
	"context"
	"io/fs"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// ResourceStore reads the plugin sources, embedded in the binary or from a plugin root.
type ResourceStore interface {
	// Origin tells where the resources come from.
	Origin() string
	// FileSystem exposes the confined file system of the resources.
	FileSystem() fs.FS
	// Read returns the content of one file.
	Read(ctx context.Context, path string) ([]byte, error)
	// Exists reports whether a file exists.
	Exists(ctx context.Context, path string) bool
	// List returns the files that match a glob pattern. Two asterisks cross directories.
	List(ctx context.Context, pattern string) ([]string, error)
}

// FrontmatterReader splits a skill or agent file into its native header and its XML body.
type FrontmatterReader interface {
	// Read returns the header and the XML body as a document source.
	Read(ctx context.Context, label string, content []byte) (entities.Frontmatter, entities.DocumentSource, error)
}
