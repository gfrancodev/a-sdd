package entities

const (
	IndexScopePlugin  = "plugin"
	IndexScopeProject = "project"

	IndexLoadingMandatory = "mandatory"
	IndexLoadingOnDemand  = "on-demand"

	IndexLevelDocument = "document"
	IndexLevelRecord   = "record"
)

// IndexResource is one addressable document of the plugin as the index file lists it.
type IndexResource struct {
	ID           string
	Path         string
	Kind         string
	Loading      string
	Description  string
	Keywords     []string
	Capabilities []string
}

// IndexEntry is one searchable unit: a document, or a record inside a document.
type IndexEntry struct {
	ID       string
	Kind     string
	Title    string
	Summary  string
	Path     string
	Line     int
	Scope    string
	Level    string
	Keywords []string
}

// IndexMatch is one entry ranked against the search terms.
type IndexMatch struct {
	Entry IndexEntry
	Score float64
	Terms []string
}

// IndexKindCount tells how many entries of one kind an index holds.
type IndexKindCount struct {
	Kind  string
	Count int
}

// IndexSummary describes a built index: what was indexed and whether the committed index
// file of the plugin still matches it.
type IndexSummary struct {
	Origin    string
	Resources int
	Records   int
	Kinds     []IndexKindCount
	Project   int
	Bytes     int
	Committed bool
	Current   bool
	Written   string
}

// IndexSearch is the ranked answer to a search.
type IndexSearch struct {
	Terms    []string
	Scope    string
	Searched int
	Limit    int
	Matches  []IndexMatch
}

// IndexDrift is the comparison of the committed index file with the generated one.
type IndexDrift struct {
	Path      string
	Committed bool
	Current   bool
	Missing   []string
	Stale     []string
	Changed   []string
	Issues    []ValidationIssue
}

// Clean reports whether the committed index equals the generated one and is valid.
func (d IndexDrift) Clean() bool {
	return d.Committed && d.Current && len(d.Issues) == 0
}

// KnowledgeSkill is one skill of the registry.
type KnowledgeSkill struct {
	ID           string
	Path         string
	Category     string
	Visibility   string
	Condition    string
	Description  string
	Keywords     []string
	Capabilities []string
}

// KnowledgeSkillSection is one section of the body of a skill.
type KnowledgeSkillSection struct {
	Name    string
	Content string
	Line    int
	Bytes   int
}

// KnowledgeSkillView is what the runtime returns of a skill: the sections asked and the outline of the rest.
type KnowledgeSkillView struct {
	Entry         KnowledgeSkill
	Name          string
	Role          string
	Sections      []KnowledgeSkillSection
	Outline       []KnowledgeSkillSection
	DocumentBytes int
	Bytes         int
	Truncated     bool
}

// KnowledgeReference is a parsed reference to a document or to a record of the semantic base.
type KnowledgeReference struct {
	Text string
	Type string
	ID   string
}

// Typed reports whether the reference names a record through a type, as in gate:task.verification.
func (r KnowledgeReference) Typed() bool {
	return r.Type != ""
}

const (
	KnowledgeModeFragment = "fragment"
	KnowledgeModeDocument = "document"
	KnowledgeModeOutline  = "outline"
	KnowledgeModeListing  = "listing"
	KnowledgeModeText     = "text"
)

// KnowledgeOutlineEntry names one part of a document, or one document of a collection,
// with its size, so the reader asks only for the part it needs.
type KnowledgeOutlineEntry struct {
	Path  string
	Name  string
	ID    string
	Line  int
	Bytes int
}

// KnowledgeResourceView is the bounded content of a resolved reference. A fragment or a
// document carries its content in Result. A source larger than the budget carries an
// outline instead.
type KnowledgeResourceView struct {
	Reference     string
	Resolution    string
	Mode          string
	DocumentBytes int
	Result        QueryResult
	Outline       []KnowledgeOutlineEntry
}
