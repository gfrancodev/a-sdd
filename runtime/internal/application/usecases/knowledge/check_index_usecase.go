package knowledge

import (
	"bytes"
	"context"
	"reflect"
	"sort"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// committedIndex is the index file as the plugin holds it.
type committedIndex struct {
	content   []byte
	resources []entities.IndexResource
	found     bool
}

// CheckIndexUseCase compares the committed index file with the one the sources give now
// and validates it against its schema.
type CheckIndexUseCase struct {
	generator *IndexGenerator
	index     interfaces.IndexDocumentRepository
	documents interfaces.CollectionDocuments
}

// NewCheckIndexUseCase creates the use case.
func NewCheckIndexUseCase(generator *IndexGenerator, index interfaces.IndexDocumentRepository, documents interfaces.CollectionDocuments) *CheckIndexUseCase {
	return &CheckIndexUseCase{generator: generator, index: index, documents: documents}
}

// Execute generates the index, reads the committed one, compares them and validates the
// committed file.
func (u *CheckIndexUseCase) Execute(ctx context.Context) (entities.IndexDrift, error) {
	resources, rendered, err := u.generate(ctx)
	if err != nil {
		return entities.IndexDrift{}, err
	}
	committed, err := u.read(ctx)
	if err != nil {
		return entities.IndexDrift{}, err
	}
	drift := u.compare(resources, rendered, committed)
	return u.validate(ctx, drift)
}

func (u *CheckIndexUseCase) generate(ctx context.Context) ([]entities.IndexResource, []byte, error) {
	resources, err := u.generator.Resources(ctx)
	if err != nil {
		return nil, nil, err
	}
	rendered, err := u.index.Render(ctx, resources)
	if err != nil {
		return nil, nil, err
	}
	return resources, rendered, nil
}

// read returns the committed index. A file that does not parse still counts as committed,
// so the comparison reports it as different.
func (u *CheckIndexUseCase) read(ctx context.Context) (committedIndex, error) {
	content, resources, found, err := u.index.Read(ctx)
	if err != nil && !found {
		return committedIndex{}, err
	}
	return committedIndex{content: content, resources: resources, found: found}, nil
}

func (u *CheckIndexUseCase) compare(generated []entities.IndexResource, rendered []byte, committed committedIndex) entities.IndexDrift {
	drift := entities.IndexDrift{
		Path:      u.index.Path(),
		Committed: committed.found,
		Current:   committed.found && bytes.Equal(committed.content, rendered),
		Missing:   []string{},
		Stale:     []string{},
		Changed:   []string{},
		Issues:    []entities.ValidationIssue{},
	}
	known := map[string]entities.IndexResource{}
	for _, resource := range committed.resources {
		known[resource.Path] = resource
	}
	current := map[string]bool{}
	for _, resource := range generated {
		current[resource.Path] = true
		existing, listed := known[resource.Path]
		if !listed {
			drift.Missing = append(drift.Missing, resource.Path)
			continue
		}
		if !sameResource(existing, resource) {
			drift.Changed = append(drift.Changed, resource.Path)
		}
	}
	for _, resource := range committed.resources {
		if !current[resource.Path] {
			drift.Stale = append(drift.Stale, resource.Path)
		}
	}
	sort.Strings(drift.Missing)
	sort.Strings(drift.Changed)
	sort.Strings(drift.Stale)
	return drift
}

func (u *CheckIndexUseCase) validate(ctx context.Context, drift entities.IndexDrift) (entities.IndexDrift, error) {
	if !drift.Committed {
		return drift, nil
	}
	_, issues, err := u.documents.Validate(ctx, policies.IndexCollection, entities.ScopeContext{})
	if err != nil {
		return entities.IndexDrift{}, err
	}
	for _, issue := range issues {
		if issue.Severity == entities.IssueBlocking {
			drift.Issues = append(drift.Issues, issue)
		}
	}
	return drift, nil
}

// sameResource compares two resources field by field. A missing list equals an empty one.
func sameResource(left entities.IndexResource, right entities.IndexResource) bool {
	return left.ID == right.ID && left.Kind == right.Kind && left.Loading == right.Loading && left.Description == right.Description &&
		sameList(left.Keywords, right.Keywords) && sameList(left.Capabilities, right.Capabilities)
}

func sameList(left []string, right []string) bool {
	return len(left) == len(right) && (len(left) == 0 || reflect.DeepEqual(left, right))
}
