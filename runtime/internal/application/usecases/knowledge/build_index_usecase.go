package knowledge

import (
	"bytes"
	"context"
	"sort"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// builtIndex is what the steps of the build hand to each other.
type builtIndex struct {
	resources []entities.IndexResource
	entries   []entities.IndexEntry
	project   []entities.IndexEntry
	rendered  []byte
}

// BuildIndexUseCase builds the index of the plugin and of the project in memory and reports
// what it holds. It writes nothing.
type BuildIndexUseCase struct {
	generator *IndexGenerator
	project   *ProjectCatalog
	index     interfaces.IndexDocumentRepository
	origin    string
}

// NewBuildIndexUseCase creates the use case. Origin tells where the plugin sources come from.
func NewBuildIndexUseCase(generator *IndexGenerator, project *ProjectCatalog, index interfaces.IndexDocumentRepository, origin string) *BuildIndexUseCase {
	return &BuildIndexUseCase{generator: generator, project: project, index: index, origin: origin}
}

// Execute indexes the plugin, indexes the project and returns the summary.
func (u *BuildIndexUseCase) Execute(ctx context.Context) (entities.IndexSummary, error) {
	built, err := u.indexPlugin(ctx)
	if err != nil {
		return entities.IndexSummary{}, err
	}
	built, err = u.indexProject(ctx, built)
	if err != nil {
		return entities.IndexSummary{}, err
	}
	committed, found, err := u.readCommitted(ctx)
	if err != nil {
		return entities.IndexSummary{}, err
	}
	return u.summarize(built, committed, found), nil
}

func (u *BuildIndexUseCase) indexPlugin(ctx context.Context) (builtIndex, error) {
	resources, entries, err := u.generator.Entries(ctx)
	if err != nil {
		return builtIndex{}, err
	}
	rendered, err := u.index.Render(ctx, resources)
	if err != nil {
		return builtIndex{}, err
	}
	return builtIndex{resources: resources, entries: entries, rendered: rendered}, nil
}

func (u *BuildIndexUseCase) indexProject(ctx context.Context, built builtIndex) (builtIndex, error) {
	project, err := u.project.Entries(ctx)
	if err != nil {
		return builtIndex{}, err
	}
	built.project = project
	return built, nil
}

func (u *BuildIndexUseCase) readCommitted(ctx context.Context) ([]byte, bool, error) {
	content, _, found, err := u.index.Read(ctx)
	if err != nil && !found {
		return nil, false, err
	}
	return content, found, nil
}

func (u *BuildIndexUseCase) summarize(built builtIndex, committed []byte, found bool) entities.IndexSummary {
	return entities.IndexSummary{
		Origin:    u.origin,
		Resources: len(built.resources),
		Records:   len(built.entries) - len(built.resources),
		Kinds:     kindCounts(built.resources),
		Project:   len(built.project),
		Bytes:     len(built.rendered),
		Committed: found,
		Current:   found && bytes.Equal(committed, built.rendered),
	}
}

// kindCounts tells how many resources each kind has, ordered by kind.
func kindCounts(resources []entities.IndexResource) []entities.IndexKindCount {
	totals := map[string]int{}
	for _, resource := range resources {
		totals[resource.Kind]++
	}
	counts := make([]entities.IndexKindCount, 0, len(totals))
	for kind, total := range totals {
		counts = append(counts, entities.IndexKindCount{Kind: kind, Count: total})
	}
	sort.Slice(counts, func(left int, right int) bool { return counts[left].Kind < counts[right].Kind })
	return counts
}
