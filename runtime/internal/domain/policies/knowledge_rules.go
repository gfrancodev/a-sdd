package policies

import (
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

const knowledgeConfidences = "high medium low"

// KnowledgeRules holds the rules of the knowledge base of a project.
type KnowledgeRules struct{}

// Add returns the base with the entry appended. It refuses an entry without a title or a
// fact, an unknown confidence and an identifier the domain already uses.
func (KnowledgeRules) Add(base entities.KnowledgeBase, entry entities.KnowledgeEntry) (entities.KnowledgeBase, error) {
	if entry.Title == "" || entry.Text == "" {
		return entities.KnowledgeBase{}, domainerrors.New(domainerrors.ArgumentInvalid, "a knowledge entry needs a title and the fact that was learned")
	}
	if entry.Confidence != "" && !specificationContains(strings.Fields(knowledgeConfidences), entry.Confidence) {
		return entities.KnowledgeBase{}, domainerrors.New(domainerrors.ArgumentInvalid, "confidence is one of: "+knowledgeConfidences)
	}
	if _, exists := base.Entry(entry.ID); exists {
		return entities.KnowledgeBase{}, domainerrors.New(domainerrors.RecordDuplicate, entry.ID+" already exists in the domain "+base.Domain+"; pass another --id")
	}
	base.Domain = entry.Domain
	base.Entries = append(append([]entities.KnowledgeEntry{}, base.Entries...), entry)
	return base, nil
}
