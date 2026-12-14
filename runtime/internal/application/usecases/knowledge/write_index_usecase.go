package knowledge

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// WriteIndexUseCase generates the index file of the plugin and stores it in the plugin
// root, so the committed file is always what the sources give.
type WriteIndexUseCase struct {
	generator *IndexGenerator
	index     interfaces.IndexDocumentRepository
	writer    interfaces.IndexWriter
	origin    string
}

// NewWriteIndexUseCase creates the use case.
func NewWriteIndexUseCase(generator *IndexGenerator, index interfaces.IndexDocumentRepository, writer interfaces.IndexWriter, origin string) *WriteIndexUseCase {
	return &WriteIndexUseCase{generator: generator, index: index, writer: writer, origin: origin}
}

// Execute checks the plugin root can be written, generates the index, stores it and
// returns the summary.
func (u *WriteIndexUseCase) Execute(ctx context.Context) (entities.IndexSummary, error) {
	if err := u.requireDirectory(); err != nil {
		return entities.IndexSummary{}, err
	}
	resources, err := u.generate(ctx)
	if err != nil {
		return entities.IndexSummary{}, err
	}
	rendered, err := u.render(ctx, resources)
	if err != nil {
		return entities.IndexSummary{}, err
	}
	written, err := u.store(ctx, rendered)
	if err != nil {
		return entities.IndexSummary{}, err
	}
	return u.summarize(resources, rendered, written), nil
}

func (u *WriteIndexUseCase) requireDirectory() error {
	if u.writer.Writable() {
		return nil
	}
	return domainerrors.New(domainerrors.ArgumentInvalid, "the plugin is embedded in the binary: pass --plugin-root with the directory of the plugin sources")
}

func (u *WriteIndexUseCase) generate(ctx context.Context) ([]entities.IndexResource, error) {
	return u.generator.Resources(ctx)
}

func (u *WriteIndexUseCase) render(ctx context.Context, resources []entities.IndexResource) ([]byte, error) {
	return u.index.Render(ctx, resources)
}

func (u *WriteIndexUseCase) store(ctx context.Context, rendered []byte) (string, error) {
	return u.writer.Write(ctx, u.index.Path(), rendered)
}

func (u *WriteIndexUseCase) summarize(resources []entities.IndexResource, rendered []byte, written string) entities.IndexSummary {
	return entities.IndexSummary{
		Origin:    u.origin,
		Resources: len(resources),
		Kinds:     kindCounts(resources),
		Bytes:     len(rendered),
		Committed: true,
		Current:   true,
		Written:   written,
	}
}
