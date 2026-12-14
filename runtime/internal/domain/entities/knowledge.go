package entities

// KnowledgeEntry is one durable fact learned about a project.
type KnowledgeEntry struct {
	ID         string
	Domain     string
	Title      string
	Source     string
	Confidence string
	Text       string
}

// KnowledgeBase holds the entries of one knowledge domain of a project.
type KnowledgeBase struct {
	Domain  string
	Entries []KnowledgeEntry
}

// Entry returns an entry by identifier.
func (b KnowledgeBase) Entry(id string) (KnowledgeEntry, bool) {
	for _, entry := range b.Entries {
		if entry.ID == id {
			return entry, true
		}
	}
	return KnowledgeEntry{}, false
}
