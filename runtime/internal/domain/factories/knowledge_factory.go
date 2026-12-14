package factories

import (
	"strings"
	"unicode"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	knowledgeDefaultDomain = "general"
	knowledgeFallbackSlug  = "entry"
	knowledgeLetterPrefix  = "k-"
	knowledgeSeparator     = '-'
)

// KnowledgeFactory builds the entries of the knowledge base of a project.
type KnowledgeFactory struct{}

// Entry builds a knowledge entry. The domain and the identifier are normalized to
// identifiers, and the identifier comes from the title when none is stated.
func (f KnowledgeFactory) Entry(entry entities.KnowledgeEntry) entities.KnowledgeEntry {
	entry.Title, entry.Text, entry.Source = strings.TrimSpace(entry.Title), strings.TrimSpace(entry.Text), strings.TrimSpace(entry.Source)
	entry.Domain = f.Domain(entry.Domain)
	if strings.TrimSpace(entry.ID) == "" {
		entry.ID = entry.Title
	}
	entry.ID = f.slug(entry.ID, knowledgeFallbackSlug)
	return entry
}

// Domain normalizes the name of a knowledge domain.
func (f KnowledgeFactory) Domain(domain string) string {
	return f.slug(domain, knowledgeDefaultDomain)
}

// slug turns free text into an identifier: lower case letters and digits joined by hyphens,
// starting with a letter.
func (KnowledgeFactory) slug(text string, fallback string) string {
	builder := strings.Builder{}
	pending := false
	for _, character := range strings.ToLower(strings.TrimSpace(text)) {
		if character > unicode.MaxASCII || (!unicode.IsLetter(character) && !unicode.IsDigit(character)) {
			pending = builder.Len() > 0
			continue
		}
		if pending {
			builder.WriteRune(knowledgeSeparator)
			pending = false
		}
		builder.WriteRune(character)
	}
	slug := builder.String()
	if slug == "" {
		return fallback
	}
	if unicode.IsDigit(rune(slug[0])) {
		return knowledgeLetterPrefix + slug
	}
	return slug
}
