package responses

import (
	"fmt"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	knowledgeFooterPrefix = "-- "
	knowledgeDriftSample  = 8
	knowledgeListingMode  = "listing"
)

// KnowledgeSkillResponse is one skill of the registry.
type KnowledgeSkillResponse struct {
	ID           string   `json:"id"`
	Path         string   `json:"path"`
	Category     string   `json:"category"`
	Visibility   string   `json:"visibility"`
	When         string   `json:"when,omitempty"`
	Description  string   `json:"description"`
	Keywords     []string `json:"keywords,omitempty"`
	Capabilities []string `json:"capabilities,omitempty"`
}

// KnowledgeSkillListResponse is the output contract of the skill listing.
type KnowledgeSkillListResponse struct {
	Category string                   `json:"category,omitempty"`
	Count    int                      `json:"count"`
	Skills   []KnowledgeSkillResponse `json:"skills"`
}

// Lines renders one line per skill: identifier, category and what it is for.
func (r KnowledgeSkillListResponse) Lines() []string {
	lines := make([]string, 0, len(r.Skills)+1)
	for _, skill := range r.Skills {
		lines = append(lines, fmt.Sprintf("%s  [%s]  %s", skill.ID, skill.Category, skill.Description))
	}
	if r.Count == 0 {
		return append(lines, knowledgeFooterPrefix+"no skill in category "+r.Category+"; list the categories with asdd query run skills.categories")
	}
	return append(lines, fmt.Sprintf("%s%s; read one with asdd skill show ID", knowledgeFooterPrefix, queryCount(r.Count, "skill")))
}

// KnowledgeSkillListMapper builds the output contract of the skill listing.
type KnowledgeSkillListMapper struct{}

// ToResponse maps the skills to their output contract.
func (KnowledgeSkillListMapper) ToResponse(category string, skills []entities.KnowledgeSkill) KnowledgeSkillListResponse {
	response := KnowledgeSkillListResponse{Category: category, Count: len(skills), Skills: make([]KnowledgeSkillResponse, 0, len(skills))}
	for _, skill := range skills {
		response.Skills = append(response.Skills, knowledgeSkill(skill))
	}
	return response
}

func knowledgeSkill(skill entities.KnowledgeSkill) KnowledgeSkillResponse {
	return KnowledgeSkillResponse{ID: skill.ID, Path: skill.Path, Category: skill.Category, Visibility: skill.Visibility, When: skill.Condition, Description: skill.Description, Keywords: skill.Keywords, Capabilities: skill.Capabilities}
}

// KnowledgeSectionResponse is one section of a skill. Content is empty in the outline.
type KnowledgeSectionResponse struct {
	Name    string `json:"name"`
	Line    int    `json:"line"`
	Bytes   int    `json:"bytes"`
	Content string `json:"content,omitempty"`
}

// KnowledgeSkillViewResponse is the output contract of a skill read by section.
type KnowledgeSkillViewResponse struct {
	Skill         KnowledgeSkillResponse     `json:"skill"`
	Role          string                     `json:"role,omitempty"`
	Sections      []KnowledgeSectionResponse `json:"sections"`
	Outline       []KnowledgeSectionResponse `json:"outline,omitempty"`
	Bytes         int                        `json:"bytes"`
	DocumentBytes int                        `json:"document_bytes"`
	Truncated     bool                       `json:"truncated"`
}

// Lines renders the skill header, the sections asked as they are and the outline of every
// section with its size.
func (r KnowledgeSkillViewResponse) Lines() []string {
	lines := []string{fmt.Sprintf("skill %s  [%s]  %s", r.Skill.ID, r.Skill.Category, r.Skill.Path), r.Skill.Description}
	for _, section := range r.Sections {
		lines = append(lines, section.Content)
	}
	outline := make([]string, 0, len(r.Outline))
	for _, section := range r.Outline {
		outline = append(outline, fmt.Sprintf("%s %d", section.Name, section.Bytes))
	}
	if len(outline) > 0 {
		lines = append(lines, knowledgeFooterPrefix+"sections and bytes: "+strings.Join(outline, ", "))
	}
	lines = append(lines, fmt.Sprintf("%sshown %d of %d bytes; read more with asdd skill show %s --section NAME", knowledgeFooterPrefix, r.Bytes, r.DocumentBytes, r.Skill.ID))
	if r.Truncated {
		lines = append(lines, knowledgeFooterPrefix+"truncated: the sections asked pass the byte limit; ask for fewer sections")
	}
	return lines
}

// KnowledgeSkillViewMapper builds the output contract of a skill read by section.
type KnowledgeSkillViewMapper struct{}

// ToResponse maps a skill view to its output contract.
func (KnowledgeSkillViewMapper) ToResponse(view entities.KnowledgeSkillView) KnowledgeSkillViewResponse {
	response := KnowledgeSkillViewResponse{
		Skill:         knowledgeSkill(view.Entry),
		Role:          view.Role,
		Sections:      make([]KnowledgeSectionResponse, 0, len(view.Sections)),
		Outline:       make([]KnowledgeSectionResponse, 0, len(view.Outline)),
		Bytes:         view.Bytes,
		DocumentBytes: view.DocumentBytes,
		Truncated:     view.Truncated,
	}
	for _, section := range view.Sections {
		response.Sections = append(response.Sections, KnowledgeSectionResponse{Name: section.Name, Line: section.Line, Bytes: section.Bytes, Content: section.Content})
	}
	for _, section := range view.Outline {
		response.Outline = append(response.Outline, KnowledgeSectionResponse{Name: section.Name, Line: section.Line, Bytes: section.Bytes})
	}
	return response
}

// KnowledgeOutlineResponse names one part of a document, or one document of a collection.
type KnowledgeOutlineResponse struct {
	Path     string `json:"path"`
	Line     int    `json:"line,omitempty"`
	Location string `json:"location"`
	Name     string `json:"name"`
	ID       string `json:"id,omitempty"`
	Bytes    int    `json:"bytes"`
}

// KnowledgeResourceResponse is the output contract of a resource read by reference.
type KnowledgeResourceResponse struct {
	Reference     string                     `json:"reference"`
	Resolution    string                     `json:"resolution"`
	Mode          string                     `json:"mode"`
	DocumentBytes int                        `json:"document_bytes,omitempty"`
	Result        QueryResultResponse        `json:"result"`
	Outline       []KnowledgeOutlineResponse `json:"outline,omitempty"`
}

// Lines renders the content of the resource, or its outline when the content passed the
// limits, then one footer line that says how the reference was resolved.
func (r KnowledgeResourceResponse) Lines() []string {
	lines := queryFragmentLines(r.Result.Items)
	for _, entry := range r.Outline {
		lines = append(lines, strings.TrimSpace(fmt.Sprintf("%s  %s %s  %d bytes", entry.Location, entry.Name, entry.ID, entry.Bytes)))
	}
	footer := fmt.Sprintf("%s%s: %s, %s, %s, %d bytes", knowledgeFooterPrefix, r.Reference, r.Resolution, r.Mode, queryCount(r.Result.Count+len(r.Outline), "item"), r.Result.Bytes)
	if r.DocumentBytes > 0 {
		footer += fmt.Sprintf(" of %d in the whole source", r.DocumentBytes)
	}
	lines = append(lines, footer)
	if len(r.Outline) > 0 {
		hints := map[bool]string{
			true:  "read one document with asdd resource show " + r.Outline[0].Path,
			false: "read one part with --xpath, for example --xpath '/*/" + r.Outline[0].Name + "'",
		}
		lines = append(lines, knowledgeFooterPrefix+"the content passes the byte limit, so only its parts are listed; "+hints[r.Mode == knowledgeListingMode])
	}
	if r.Result.Truncated && len(r.Outline) == 0 {
		lines = append(lines, knowledgeFooterPrefix+"truncated: "+r.Result.Truncation+"; narrow with --xpath")
	}
	return lines
}

// KnowledgeResourceMapper builds the output contract of a resource read by reference.
type KnowledgeResourceMapper struct{}

// ToResponse maps a resource view to its output contract.
func (KnowledgeResourceMapper) ToResponse(view entities.KnowledgeResourceView) KnowledgeResourceResponse {
	outline := make([]KnowledgeOutlineResponse, 0, len(view.Outline))
	for _, entry := range view.Outline {
		outline = append(outline, KnowledgeOutlineResponse{Path: entry.Path, Line: entry.Line, Location: queryLocation(entry.Path, entry.Line), Name: entry.Name, ID: entry.ID, Bytes: entry.Bytes})
	}
	return KnowledgeResourceResponse{Reference: view.Reference, Resolution: view.Resolution, Mode: view.Mode, DocumentBytes: view.DocumentBytes, Result: QueryResultMapper{}.ToResponse(view.Result), Outline: outline}
}

// KnowledgeKindResponse tells how many resources of one kind the index holds.
type KnowledgeKindResponse struct {
	Kind  string `json:"kind"`
	Count int    `json:"count"`
}

// KnowledgeIndexResponse is the output contract of an index build.
type KnowledgeIndexResponse struct {
	Origin    string                  `json:"origin"`
	Resources int                     `json:"resources"`
	Records   int                     `json:"records"`
	Project   int                     `json:"project_entries"`
	Bytes     int                     `json:"index_bytes"`
	Committed bool                    `json:"committed"`
	Current   bool                    `json:"current"`
	Written   string                  `json:"written,omitempty"`
	Kinds     []KnowledgeKindResponse `json:"kinds"`
}

// Lines renders what the index holds and whether the committed index file matches it.
func (r KnowledgeIndexResponse) Lines() []string {
	kinds := make([]string, 0, len(r.Kinds))
	for _, kind := range r.Kinds {
		kinds = append(kinds, fmt.Sprintf("%s %d", kind.Kind, kind.Count))
	}
	lines := []string{
		fmt.Sprintf("index of the %s plugin: %d resources, %d records, %d project entries", r.Origin, r.Resources, r.Records, r.Project),
		"kinds: " + strings.Join(kinds, ", "),
	}
	if r.Written != "" {
		return append(lines, fmt.Sprintf("written: %s, %d bytes", r.Written, r.Bytes))
	}
	state := map[bool]string{true: "current", false: "differs from the sources, generate it with asdd index build --plugin-root DIRECTORY --write"}[r.Current]
	if !r.Committed {
		state = "missing, generate it with asdd index build --plugin-root DIRECTORY --write"
	}
	return append(lines, fmt.Sprintf("index.xml: %s (%d bytes generated)", state, r.Bytes))
}

// KnowledgeIndexMapper builds the output contract of an index build.
type KnowledgeIndexMapper struct{}

// ToResponse maps an index summary to its output contract.
func (KnowledgeIndexMapper) ToResponse(summary entities.IndexSummary) KnowledgeIndexResponse {
	kinds := make([]KnowledgeKindResponse, 0, len(summary.Kinds))
	for _, kind := range summary.Kinds {
		kinds = append(kinds, KnowledgeKindResponse{Kind: kind.Kind, Count: kind.Count})
	}
	return KnowledgeIndexResponse{Origin: summary.Origin, Resources: summary.Resources, Records: summary.Records, Project: summary.Project, Bytes: summary.Bytes, Committed: summary.Committed, Current: summary.Current, Written: summary.Written, Kinds: kinds}
}

// KnowledgeDriftResponse is the output contract of the comparison of the committed index
// file with the generated one.
type KnowledgeDriftResponse struct {
	Path      string                    `json:"path"`
	Committed bool                      `json:"committed"`
	Current   bool                      `json:"current"`
	Clean     bool                      `json:"clean"`
	Missing   []string                  `json:"missing"`
	Stale     []string                  `json:"stale"`
	Changed   []string                  `json:"changed"`
	Issues    []ValidationIssueResponse `json:"issues"`
}

// Lines renders what differs, a few paths of each kind, and the verdict of the comparison.
func (r KnowledgeDriftResponse) Lines() []string {
	lines := []string{}
	for _, group := range []struct {
		label string
		paths []string
	}{{"not listed", r.Missing}, {"no longer exists", r.Stale}, {"changed", r.Changed}} {
		if len(group.paths) == 0 || !r.Committed {
			continue
		}
		sample := group.paths
		if len(sample) > knowledgeDriftSample {
			sample = sample[:knowledgeDriftSample]
		}
		lines = append(lines, fmt.Sprintf("%s (%d): %s", group.label, len(group.paths), strings.Join(sample, ", ")))
	}
	for _, issue := range r.Issues {
		lines = append(lines, fmt.Sprintf("%s:%d: [%s] %s", issue.Path, issue.Line, issue.Check, issue.Message))
	}
	verdict := map[bool]string{true: "matches the sources", false: "differs from the sources"}[r.Clean]
	if !r.Committed {
		verdict = "is missing"
	}
	return append(lines, r.Path+": "+verdict)
}

// KnowledgeDriftMapper builds the output contract of an index comparison.
type KnowledgeDriftMapper struct{}

// ToResponse maps an index comparison to its output contract.
func (KnowledgeDriftMapper) ToResponse(drift entities.IndexDrift) KnowledgeDriftResponse {
	issues := make([]ValidationIssueResponse, 0, len(drift.Issues))
	for _, issue := range drift.Issues {
		issues = append(issues, ValidationIssueResponse{Check: issue.Check, Severity: string(issue.Severity), Path: issue.Path, Line: issue.Line, Message: issue.Message})
	}
	return KnowledgeDriftResponse{Path: drift.Path, Committed: drift.Committed, Current: drift.Current, Clean: drift.Clean(), Missing: drift.Missing, Stale: drift.Stale, Changed: drift.Changed, Issues: issues}
}

// KnowledgeMatchResponse is one ranked match of a search.
type KnowledgeMatchResponse struct {
	ID       string  `json:"id"`
	Kind     string  `json:"kind"`
	Title    string  `json:"title,omitempty"`
	Summary  string  `json:"summary,omitempty"`
	Path     string  `json:"path"`
	Line     int     `json:"line,omitempty"`
	Location string  `json:"location"`
	Scope    string  `json:"scope"`
	Level    string  `json:"level"`
	Score    float64 `json:"score"`
}

// KnowledgeSearchResponse is the output contract of an index search.
type KnowledgeSearchResponse struct {
	Terms    []string                 `json:"terms"`
	Scope    string                   `json:"scope"`
	Searched int                      `json:"searched"`
	Limit    int                      `json:"limit"`
	Count    int                      `json:"count"`
	Matches  []KnowledgeMatchResponse `json:"matches"`
}

// Lines renders one line per match, best first: score, kind, identifier, place and summary.
func (r KnowledgeSearchResponse) Lines() []string {
	lines := make([]string, 0, len(r.Matches)+1)
	for position, match := range r.Matches {
		text := strings.TrimSpace(match.Title + " " + match.Summary)
		lines = append(lines, strings.TrimSpace(fmt.Sprintf("%d. %.2f  %s %s  %s  %s", position+1, match.Score, match.Kind, match.ID, match.Location, text)))
	}
	return append(lines, fmt.Sprintf("%s%d of %d entries match %s in %s; open one with asdd resource show PATH --xpath EXPRESSION", knowledgeFooterPrefix, r.Count, r.Searched, strings.Join(r.Terms, " "), r.Scope))
}

// KnowledgeSearchMapper builds the output contract of an index search.
type KnowledgeSearchMapper struct{}

// ToResponse maps a search to its output contract.
func (KnowledgeSearchMapper) ToResponse(search entities.IndexSearch) KnowledgeSearchResponse {
	matches := make([]KnowledgeMatchResponse, 0, len(search.Matches))
	for _, match := range search.Matches {
		entry := match.Entry
		matches = append(matches, KnowledgeMatchResponse{ID: entry.ID, Kind: entry.Kind, Title: entry.Title, Summary: entry.Summary, Path: entry.Path, Line: entry.Line, Location: queryLocation(entry.Path, entry.Line), Scope: entry.Scope, Level: entry.Level, Score: match.Score})
	}
	return KnowledgeSearchResponse{Terms: search.Terms, Scope: search.Scope, Searched: search.Searched, Limit: search.Limit, Count: len(matches), Matches: matches}
}
