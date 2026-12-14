package validation

import (
	"context"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	skillCheck             = "skills"
	skillRoot              = "skill"
	agentRoot              = "agent"
	skillRegistryRoot      = "skill-registry"
	skillsPrefix           = "skills/"
	agentsPrefix           = "agents/"
	identifierAttribute    = "id"
	registeredSkillPaths   = `/skill-registry/skill/@path`
	publicSkills           = `/skill-registry/skill[@visibility = 'public']/@id`
	maximumDescriptionSize = 1024
)

// SkillChecker verifies the native header of skills and agents and their registration.
type SkillChecker struct {
	query services.DocumentQuery
}

// NewSkillChecker creates the checker.
func NewSkillChecker(engine interfaces.XMLEngine) *SkillChecker {
	return &SkillChecker{query: services.NewDocumentQuery(engine)}
}

// Name identifies the check.
func (c *SkillChecker) Name() string { return skillCheck }

// Check inspects skill files, agent files and the skill registry.
func (c *SkillChecker) Check(ctx context.Context, set PluginDocumentSet, _ entities.CollectionSet) ([]entities.ValidationIssue, error) {
	issues := []entities.ValidationIssue{}
	registered := map[string]bool{}
	public := []string{}
	for _, registry := range set.WithRoot(skillRegistryRoot) {
		paths, err := c.query.Values(ctx, registry.Document, registeredSkillPaths)
		if err != nil {
			return nil, err
		}
		visible, err := c.query.Values(ctx, registry.Document, publicSkills)
		if err != nil {
			return nil, err
		}
		public = append(public, visible...)
		for _, path := range paths {
			registered[path] = true
			if !set.HasFile(path) {
				issues = append(issues, entities.NewBlockingIssue(skillCheck, registry.Path, 0, "registered skill file "+path+" does not exist"))
			}
		}
	}
	if len(set.WithRoot(skillRegistryRoot)) > 0 && len(public) != 1 {
		issues = append(issues, entities.NewBlockingIssue(skillCheck, "registries/skills.xml", 0, "exactly one skill must be public, found "+strings.Join(public, ", ")))
	}
	for _, document := range set.Documents {
		if document.Format != policies.FormatMarkdownXML {
			continue
		}
		directory := directoryOf(document.Path)
		identifier, _ := document.Document.RootAttribute(identifierAttribute)
		if document.Frontmatter.Name == "" || document.Frontmatter.Description == "" {
			issues = append(issues, entities.NewBlockingIssue(skillCheck, document.Path, 1, "the frontmatter needs name and description"))
		}
		if len(document.Frontmatter.Description) > maximumDescriptionSize {
			issues = append(issues, entities.NewBlockingIssue(skillCheck, document.Path, 1, "the frontmatter description is longer than 1024 characters"))
		}
		if strings.HasPrefix(document.Path, skillsPrefix) && (document.Document.RootName() != skillRoot || document.Frontmatter.Name != directory || identifier != directory) {
			issues = append(issues, entities.NewBlockingIssue(skillCheck, document.Path, 1, "directory name, frontmatter name and skill id must be equal"))
		}
		if strings.HasPrefix(document.Path, skillsPrefix) && !registered[document.Path] {
			issues = append(issues, entities.NewBlockingIssue(skillCheck, document.Path, 1, "the skill is not registered in registries/skills.xml"))
		}
		if strings.HasPrefix(document.Path, agentsPrefix) && document.Document.RootName() != agentRoot {
			issues = append(issues, entities.NewBlockingIssue(skillCheck, document.Path, 1, "an agent file must hold an agent element"))
		}
	}
	return issues, nil
}
