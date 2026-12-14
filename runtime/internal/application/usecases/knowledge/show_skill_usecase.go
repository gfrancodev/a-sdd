package knowledge

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	// SkillSectionSummary is the section returned when none is asked: who the skill is and
	// what it is for.
	SkillSectionSummary = "summary"
	// SkillSectionAll asks for every section of the skill.
	SkillSectionAll = "all"

	sectionsExpression = "/*/*"
	roleExpression     = "normalize-space(string(/*/identity/role))"
	sectionSeparator   = ","
)

// summarySections are the sections that make the summary of a skill.
var summarySections = []string{"identity", "purpose"}

// ShowSkillInput names a skill and the sections wanted. No section means the summary.
type ShowSkillInput struct {
	ID       string
	Sections []string
}

// ShowSkillUseCase returns only the sections of a skill that were asked, with the outline of
// the rest, so an agent loads a skill progressively.
type ShowSkillUseCase struct {
	skills    interfaces.KnowledgeSkillRepository
	documents *PluginDocuments
	engine    interfaces.XMLEngine
	limits    policies.QueryLimits
}

// NewShowSkillUseCase creates the use case.
func NewShowSkillUseCase(skills interfaces.KnowledgeSkillRepository, documents *PluginDocuments, engine interfaces.XMLEngine, limits policies.QueryLimits) *ShowSkillUseCase {
	return &ShowSkillUseCase{skills: skills, documents: documents, engine: engine, limits: limits}
}

// Execute finds the skill, reads its sections, selects the ones asked and bounds them.
func (u *ShowSkillUseCase) Execute(ctx context.Context, input ShowSkillInput) (entities.KnowledgeSkillView, error) {
	skill, err := u.find(ctx, input)
	if err != nil {
		return entities.KnowledgeSkillView{}, err
	}
	view, err := u.read(ctx, skill)
	if err != nil {
		return entities.KnowledgeSkillView{}, err
	}
	view, err = u.selectSections(view, input)
	if err != nil {
		return entities.KnowledgeSkillView{}, err
	}
	return u.bound(view), nil
}

func (u *ShowSkillUseCase) find(ctx context.Context, input ShowSkillInput) (entities.KnowledgeSkill, error) {
	skills, err := u.skills.Skills(ctx)
	if err != nil {
		return entities.KnowledgeSkill{}, err
	}
	for _, skill := range skills {
		if skill.ID == input.ID {
			return skill, nil
		}
	}
	return entities.KnowledgeSkill{}, domainerrors.New(domainerrors.SkillUnknown, input.ID+": list the skills with asdd skill list")
}

// read parses the skill and returns the view with every section in the outline.
func (u *ShowSkillUseCase) read(ctx context.Context, skill entities.KnowledgeSkill) (entities.KnowledgeSkillView, error) {
	source, err := u.documents.Load(ctx, skill.Path)
	if err != nil {
		return entities.KnowledgeSkillView{}, err
	}
	items, err := u.engine.Evaluate(ctx, interfaces.XPathRequest{Expression: sectionsExpression, Context: source.Document})
	if err != nil {
		return entities.KnowledgeSkillView{}, err
	}
	role, err := u.engine.Evaluate(ctx, interfaces.XPathRequest{Expression: roleExpression, Context: source.Document})
	if err != nil {
		return entities.KnowledgeSkillView{}, err
	}
	view := entities.KnowledgeSkillView{Entry: skill, Name: source.Frontmatter.Name, DocumentBytes: source.Bytes, Outline: make([]entities.KnowledgeSkillSection, 0, len(items))}
	for _, item := range role {
		view.Role = item.Value
	}
	for _, item := range items {
		view.Outline = append(view.Outline, entities.KnowledgeSkillSection{Name: item.Name, Content: item.Markup, Line: item.Line, Bytes: len(item.Markup)})
	}
	return view, nil
}

// selectSections keeps the content of the sections asked. The outline, every section by
// name and size, stays only with the summary, where the reader decides what to load next.
func (u *ShowSkillUseCase) selectSections(view entities.KnowledgeSkillView, input ShowSkillInput) (entities.KnowledgeSkillView, error) {
	wanted, err := u.wanted(view, input)
	if err != nil {
		return entities.KnowledgeSkillView{}, err
	}
	view.Sections = []entities.KnowledgeSkillSection{}
	outline := []entities.KnowledgeSkillSection{}
	for _, section := range view.Outline {
		if wanted[section.Name] {
			view.Sections = append(view.Sections, section)
		}
		if wanted[SkillSectionSummary] {
			outline = append(outline, entities.KnowledgeSkillSection{Name: section.Name, Line: section.Line, Bytes: section.Bytes})
		}
	}
	view.Outline = outline
	return view, nil
}

// bound cuts the selected sections to the byte limit of the query policy.
func (u *ShowSkillUseCase) bound(view entities.KnowledgeSkillView) entities.KnowledgeSkillView {
	kept := []entities.KnowledgeSkillSection{}
	for _, section := range view.Sections {
		remaining := u.limits.MaximumBytes - view.Bytes
		if remaining <= 0 {
			view.Truncated = true
			break
		}
		if section.Bytes > remaining {
			section.Content = cutText(section.Content, remaining)
			section.Bytes = len(section.Content)
			view.Truncated = true
		}
		kept = append(kept, section)
		view.Bytes += section.Bytes
	}
	view.Sections = kept
	return view
}

// wanted resolves the names asked into the set of sections to return.
func (*ShowSkillUseCase) wanted(view entities.KnowledgeSkillView, input ShowSkillInput) (map[string]bool, error) {
	available := map[string]bool{}
	names := make([]string, 0, len(view.Outline))
	for _, section := range view.Outline {
		available[section.Name] = true
		names = append(names, section.Name)
	}
	aliases := map[string][]string{SkillSectionSummary: summarySections, SkillSectionAll: names}
	asked := sectionNames(input.Sections)
	if len(asked) == 0 {
		asked = []string{SkillSectionSummary}
	}
	wanted := map[string]bool{}
	for _, name := range asked {
		expanded, aliased := aliases[name]
		if !aliased && !available[name] {
			return nil, domainerrors.New(domainerrors.SkillSectionUnknown, name+": "+view.Entry.ID+" has "+strings.Join(names, ", "))
		}
		if !aliased {
			expanded = []string{name}
		}
		for _, section := range expanded {
			wanted[section] = true
		}
		wanted[name] = true
	}
	return wanted, nil
}

// sectionNames splits repeated and comma separated section names.
func sectionNames(values []string) []string {
	names := []string{}
	for _, value := range values {
		for _, name := range strings.Split(value, sectionSeparator) {
			if strings.TrimSpace(name) != "" {
				names = append(names, strings.TrimSpace(name))
			}
		}
	}
	return names
}

// cutText shortens a text to a number of bytes without splitting a character.
func cutText(text string, size int) string {
	if size >= len(text) {
		return text
	}
	end := size
	for end > 0 && !utf8.RuneStart(text[end]) {
		end--
	}
	return text[:end]
}
