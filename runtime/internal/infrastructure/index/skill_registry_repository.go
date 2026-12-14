package index

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// SkillRegistryPath is the path of the skill registry from the plugin root.
const SkillRegistryPath = "registries/skills.xml"

type skillRegistryModel struct {
	Skills []skillModel `xml:"skill"`
}

type skillModel struct {
	ID           string   `xml:"id,attr"`
	Path         string   `xml:"path,attr"`
	Category     string   `xml:"category,attr"`
	Visibility   string   `xml:"visibility,attr"`
	When         string   `xml:"when,attr"`
	Description  string   `xml:"description"`
	Keywords     []string `xml:"keywords>keyword"`
	Capabilities []string `xml:"capabilities>capability"`
}

// SkillRegistryRepository reads the skill registry from the plugin resources.
type SkillRegistryRepository struct {
	resources interfaces.ResourceStore
}

// NewSkillRegistryRepository creates the repository over the plugin resources.
func NewSkillRegistryRepository(resources interfaces.ResourceStore) *SkillRegistryRepository {
	return &SkillRegistryRepository{resources: resources}
}

// Skills returns every registered skill in registry order.
func (r *SkillRegistryRepository) Skills(ctx context.Context) ([]entities.KnowledgeSkill, error) {
	content, err := r.resources.Read(ctx, SkillRegistryPath)
	if err != nil {
		return nil, err
	}
	model := skillRegistryModel{}
	if err := decode(SkillRegistryPath, content, &model); err != nil {
		return nil, err
	}
	skills := make([]entities.KnowledgeSkill, 0, len(model.Skills))
	for _, skill := range model.Skills {
		skills = append(skills, entities.KnowledgeSkill{
			ID:           skill.ID,
			Path:         skill.Path,
			Category:     skill.Category,
			Visibility:   skill.Visibility,
			Condition:    skill.When,
			Description:  singleLine(skill.Description),
			Keywords:     trimmed(skill.Keywords),
			Capabilities: trimmed(skill.Capabilities),
		})
	}
	return skills, nil
}

func trimmed(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		result = append(result, singleLine(value))
	}
	return result
}
