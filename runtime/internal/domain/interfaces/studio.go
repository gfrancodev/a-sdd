package interfaces

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// StudioRepository reads what the studio shows besides the output of the commands.
type StudioRepository interface {
	// Documents lists the XML documents of a scope, with skills and agents among the plugin ones.
	Documents(ctx context.Context, scope string) ([]entities.StudioDocument, error)
	// Content returns the XML of one document. For a skill or an agent it is the XML body.
	Content(ctx context.Context, document entities.StudioDocument) ([]byte, error)
	// Glossary returns the vocabulary of the plugin.
	Glossary(ctx context.Context) (entities.Glossary, error)
	// Renderers returns the renderer registry.
	Renderers(ctx context.Context) (entities.StudioRenderers, error)
}
