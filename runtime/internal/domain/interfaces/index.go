package interfaces

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// IndexDocumentRepository reads and renders the index file of the plugin.
type IndexDocumentRepository interface {
	// Path returns the path of the index file from the plugin root.
	Path() string
	// Read returns the committed index: its raw content, its resources and whether it exists.
	Read(ctx context.Context) ([]byte, []entities.IndexResource, bool, error)
	// Render writes the resources as the text of the index file. Equal input gives equal bytes.
	Render(ctx context.Context, resources []entities.IndexResource) ([]byte, error)
}

// IndexWriter stores the generated index file in a plugin root on disk.
type IndexWriter interface {
	// Writable reports whether the plugin sources are a directory that can be written.
	Writable() bool
	// Write replaces the index file and returns where it was written.
	Write(ctx context.Context, path string, content []byte) (string, error)
}

// KnowledgeSkillRepository loads the skill registry of the plugin.
type KnowledgeSkillRepository interface {
	// Skills returns every registered skill in registry order.
	Skills(ctx context.Context) ([]entities.KnowledgeSkill, error)
}
