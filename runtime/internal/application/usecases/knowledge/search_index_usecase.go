package knowledge

import (
	"context"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	searchDefaultLimit = 10
	searchMaximumLimit = 50
	searchEveryScope   = ""
)

// searchScopes tell which indexes each scope searches.
var searchScopes = map[string][]string{
	searchEveryScope:           {entities.IndexScopePlugin, entities.IndexScopeProject},
	entities.IndexScopePlugin:  {entities.IndexScopePlugin},
	entities.IndexScopeProject: {entities.IndexScopeProject},
}

// SearchIndexInput is a full text search: the terms, the scope to search, empty for the
// plugin and the project, and how many matches to return.
type SearchIndexInput struct {
	Terms string
	Scope string
	Limit int
}

// SearchIndexUseCase searches the documents and the records of the plugin and of the
// project and returns the best matches with where each one lives.
type SearchIndexUseCase struct {
	generator *IndexGenerator
	project   *ProjectCatalog
}

// NewSearchIndexUseCase creates the use case.
func NewSearchIndexUseCase(generator *IndexGenerator, project *ProjectCatalog) *SearchIndexUseCase {
	return &SearchIndexUseCase{generator: generator, project: project}
}

// Execute validates the search, collects the entries of the scope and ranks them.
func (u *SearchIndexUseCase) Execute(ctx context.Context, input SearchIndexInput) (entities.IndexSearch, error) {
	search, err := u.validate(input)
	if err != nil {
		return entities.IndexSearch{}, err
	}
	entries, err := u.collect(ctx, input)
	if err != nil {
		return entities.IndexSearch{}, err
	}
	return u.rank(search, entries, input), nil
}

func (*SearchIndexUseCase) validate(input SearchIndexInput) (entities.IndexSearch, error) {
	terms := policies.IndexRanker{}.Terms(input.Terms)
	if len(terms) == 0 {
		return entities.IndexSearch{}, domainerrors.New(domainerrors.ArgumentInvalid, "give at least one search term of two characters or more")
	}
	if _, known := searchScopes[input.Scope]; !known {
		return entities.IndexSearch{}, domainerrors.New(domainerrors.ArgumentInvalid, "scope must be "+entities.IndexScopePlugin+" or "+entities.IndexScopeProject)
	}
	limit := searchDefaultLimit
	if input.Limit > 0 {
		limit = input.Limit
	}
	if limit > searchMaximumLimit {
		limit = searchMaximumLimit
	}
	return entities.IndexSearch{Terms: terms, Scope: strings.Join(searchScopes[input.Scope], " "), Limit: limit}, nil
}

func (u *SearchIndexUseCase) collect(ctx context.Context, input SearchIndexInput) ([]entities.IndexEntry, error) {
	sources := map[string]func(context.Context) ([]entities.IndexEntry, error){
		entities.IndexScopePlugin:  u.pluginEntries,
		entities.IndexScopeProject: u.project.Entries,
	}
	entries := []entities.IndexEntry{}
	for _, scope := range searchScopes[input.Scope] {
		found, err := sources[scope](ctx)
		if err != nil {
			return nil, err
		}
		entries = append(entries, found...)
	}
	return entries, nil
}

func (*SearchIndexUseCase) rank(search entities.IndexSearch, entries []entities.IndexEntry, input SearchIndexInput) entities.IndexSearch {
	search.Searched = len(entries)
	search.Matches = policies.IndexRanker{}.Rank(entries, input.Terms, search.Limit)
	return search
}

func (u *SearchIndexUseCase) pluginEntries(ctx context.Context) ([]entities.IndexEntry, error) {
	_, entries, err := u.generator.Entries(ctx)
	return entries, err
}
