package composition

import (
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/studio"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/xmlstore"
)

// StudioUseCases are the use cases of the studio context.
type StudioUseCases struct {
	Documents *studio.ListDocumentsUseCase
	Document  *studio.ReadDocumentUseCase
	Glossary  *studio.ReadGlossaryUseCase
	Renderers *studio.ListRenderersUseCase
	Events    *studio.ListEventsUseCase
}

// Studio builds the use cases of the studio context.
func (c *Container) Studio() StudioUseCases {
	repository := xmlstore.NewStudioRepository(c.Resources, c.Project, c.Frontmatter)
	return StudioUseCases{
		Documents: studio.NewListDocumentsUseCase(repository),
		Document:  studio.NewReadDocumentUseCase(repository, c.Kernel.Evidence),
		Glossary:  studio.NewReadGlossaryUseCase(repository),
		Renderers: studio.NewListRenderersUseCase(repository),
		Events:    studio.NewListEventsUseCase(c.Kernel.Store),
	}
}
