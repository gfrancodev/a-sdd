package xmlstore

import (
	"context"
	"sort"
	"strings"
	"sync"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	questionCatalogPath      = "questionnaires/catalog.xml"
	questionDependenciesPath = "questionnaires/dependencies.xml"
	questionCatalogMismatch  = " is listed in the catalog as "
	questionCatalogDeclares  = " and declares itself as "
)

// QuestionCatalogRepository reads the questionnaires of the plugin and keeps them in memory.
type QuestionCatalogRepository struct {
	resources interfaces.ResourceStore
	mutex     sync.Mutex
	loaded    bool
	catalog   entities.QuestionCatalog
}

// NewQuestionCatalogRepository creates the repository over the plugin sources.
func NewQuestionCatalogRepository(resources interfaces.ResourceStore) *QuestionCatalogRepository {
	return &QuestionCatalogRepository{resources: resources}
}

// Load returns every question, in the order of the catalog, with the dependencies among them.
func (r *QuestionCatalogRepository) Load(ctx context.Context) (entities.QuestionCatalog, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if r.loaded {
		return r.catalog, nil
	}
	catalog, err := r.read(ctx)
	if err != nil {
		return entities.QuestionCatalog{}, err
	}
	r.catalog, r.loaded = catalog, true
	return catalog, nil
}

func (r *QuestionCatalogRepository) read(ctx context.Context) (entities.QuestionCatalog, error) {
	references, err := r.references(ctx)
	if err != nil {
		return entities.QuestionCatalog{}, err
	}
	catalog := entities.QuestionCatalog{Questionnaires: references}
	for _, reference := range references {
		questions, err := r.questions(ctx, reference)
		if err != nil {
			return entities.QuestionCatalog{}, err
		}
		catalog.Questions = append(catalog.Questions, questions...)
	}
	catalog.Dependencies, err = r.dependencies(ctx)
	return catalog, err
}

func (r *QuestionCatalogRepository) references(ctx context.Context) ([]entities.QuestionnaireReference, error) {
	model := questionCatalogModel{}
	if err := decodeResource(ctx, r.resources, questionCatalogPath, &model); err != nil {
		return nil, err
	}
	references := []entities.QuestionnaireReference{}
	for _, item := range model.References {
		references = append(references, entities.QuestionnaireReference{ID: item.ID, Path: item.Path, Scope: entities.QuestionScope(item.Scope), Order: item.Order, Description: clean(item.Text)})
	}
	sort.SliceStable(references, func(left int, right int) bool { return references[left].Order < references[right].Order })
	return references, nil
}

func (r *QuestionCatalogRepository) questions(ctx context.Context, reference entities.QuestionnaireReference) ([]entities.Question, error) {
	model := questionnaireModel{}
	if err := decodeResource(ctx, r.resources, reference.Path, &model); err != nil {
		return nil, domainerrors.Wrap(domainerrors.QuestionCatalogInvalid, err, reference.Path+": "+err.Error())
	}
	if model.ID != reference.ID || model.Scope != string(reference.Scope) {
		return nil, domainerrors.New(domainerrors.QuestionCatalogInvalid, reference.Path+questionCatalogMismatch+reference.ID+" "+string(reference.Scope)+questionCatalogDeclares+model.ID+" "+model.Scope)
	}
	questions := []entities.Question{}
	for _, item := range model.Questions {
		questions = append(questions, questionFromModel(item, reference, model.Domain))
	}
	return questions, nil
}

func (r *QuestionCatalogRepository) dependencies(ctx context.Context) ([]entities.QuestionDependency, error) {
	model := questionDependenciesModel{}
	if err := decodeResource(ctx, r.resources, questionDependenciesPath, &model); err != nil {
		return nil, err
	}
	dependencies := []entities.QuestionDependency{}
	for _, item := range model.Dependencies {
		dependencies = append(dependencies, entities.QuestionDependency{Question: item.Question, Requires: item.Requires, WhenOption: item.WhenOption, Reason: clean(item.Text)})
	}
	return dependencies, nil
}

func questionFromModel(model questionModel, reference entities.QuestionnaireReference, domain string) entities.Question {
	question := entities.Question{
		ID: model.ID, Questionnaire: reference.ID, Domain: domain, Scope: reference.Scope, Order: reference.Order,
		Policy: model.Policy, Severity: model.Severity, Persistence: model.Persistence, Authority: model.Authority,
		Title: clean(model.Title), Context: clean(model.Context), Inspect: questionTexts(model.Inspect), SkipWhen: questionTexts(model.SkipWhen),
		AllowCustom: model.Alternatives.AllowCustom, Impact: questionTexts(model.Impact),
		Recommendation: entities.QuestionRecommendation{Strategy: model.Recommendation.Strategy, Option: model.Recommendation.Option, Text: clean(model.Recommendation.Text)},
	}
	for _, requirement := range model.Applicability {
		question.Applicability = append(question.Applicability, entities.QuestionRequirement{Condition: requirement.When, Text: clean(requirement.Text)})
	}
	for _, option := range model.Alternatives.Options {
		question.Options = append(question.Options, entities.QuestionOption{ID: option.ID, Value: option.Value, Label: clean(option.Label), Benefits: questionTexts(option.Benefits), TradeOffs: questionTexts(option.TradeOffs)})
	}
	for _, followUp := range model.FollowUps {
		question.FollowUps = append(question.FollowUps, entities.QuestionFollowUp{Question: followUp.ID, WhenOption: followUp.WhenOption})
	}
	return question
}

func questionTexts(values []string) []string {
	texts := []string{}
	for _, value := range values {
		if text := strings.TrimSpace(clean(value)); text != "" {
			texts = append(texts, text)
		}
	}
	return texts
}
