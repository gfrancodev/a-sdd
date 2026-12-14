package interfaces

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// KnowledgeRepository keeps what was learned about a project, one document per domain.
type KnowledgeRepository interface {
	// Base reads the entries of one domain. A domain without a document is empty.
	Base(ctx context.Context, domain string) (entities.KnowledgeBase, error)
	// Bases reads every domain of the project, ordered by name.
	Bases(ctx context.Context) ([]entities.KnowledgeBase, error)
	// Save writes the entries of one domain and returns where.
	Save(ctx context.Context, base entities.KnowledgeBase) (string, error)
}
