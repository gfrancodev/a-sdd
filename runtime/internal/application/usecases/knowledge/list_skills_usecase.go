package knowledge

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// ListSkillsInput selects the skills to list. An empty category lists every skill.
type ListSkillsInput struct {
	Category string
}

// ListSkillsUseCase lists the registered skills with what each one is for, so an agent
// picks a skill without opening any.
type ListSkillsUseCase struct {
	skills interfaces.KnowledgeSkillRepository
}

// NewListSkillsUseCase creates the use case.
func NewListSkillsUseCase(skills interfaces.KnowledgeSkillRepository) *ListSkillsUseCase {
	return &ListSkillsUseCase{skills: skills}
}

// Execute returns the skills of the category, in registry order.
func (u *ListSkillsUseCase) Execute(ctx context.Context, input ListSkillsInput) ([]entities.KnowledgeSkill, error) {
	skills, err := u.load(ctx)
	if err != nil {
		return nil, err
	}
	return u.filter(skills, input), nil
}

func (u *ListSkillsUseCase) load(ctx context.Context) ([]entities.KnowledgeSkill, error) {
	return u.skills.Skills(ctx)
}

func (*ListSkillsUseCase) filter(skills []entities.KnowledgeSkill, input ListSkillsInput) []entities.KnowledgeSkill {
	selected := []entities.KnowledgeSkill{}
	for _, skill := range skills {
		if input.Category == "" || skill.Category == input.Category {
			selected = append(selected, skill)
		}
	}
	return selected
}
