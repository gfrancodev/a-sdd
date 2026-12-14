package interfaces

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// QuestionCatalogRepository reads the questionnaires the plugin declares.
type QuestionCatalogRepository interface {
	// Load returns every question of the catalog, in the order of the catalog, with the dependencies among them.
	Load(ctx context.Context) (entities.QuestionCatalog, error)
}
