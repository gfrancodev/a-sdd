package xmlstore

import (
	"context"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	decisionRegisterName    = "decisions.xml"
	decisionMachineLocation = "machine:"
	decisionProjectLocation = ".sdd/"
)

// decisionRegisterSource is where the register of one kind lives.
type decisionRegisterSource struct {
	store  func(repository *DecisionRegisterRepository) interfaces.WorkspaceStore
	path   func(scope entities.DecisionRegisterScope) string
	prefix string
}

var decisionRegisterSources = map[entities.DecisionRegisterKind]decisionRegisterSource{
	entities.DecisionRegisterDemand: {
		store: func(repository *DecisionRegisterRepository) interfaces.WorkspaceStore { return repository.project },
		path: func(scope entities.DecisionRegisterScope) string {
			return demandPath(scope.Demand, decisionRegisterName)
		},
		prefix: decisionProjectLocation,
	},
	entities.DecisionRegisterProject: {
		store:  func(repository *DecisionRegisterRepository) interfaces.WorkspaceStore { return repository.project },
		path:   func(_ entities.DecisionRegisterScope) string { return decisionRegisterName },
		prefix: decisionProjectLocation,
	},
	entities.DecisionRegisterMachine: {
		store:  func(repository *DecisionRegisterRepository) interfaces.WorkspaceStore { return repository.machine },
		path:   func(_ entities.DecisionRegisterScope) string { return decisionRegisterName },
		prefix: decisionMachineLocation,
	},
}

// DecisionRegisterRepository reads and writes decision registers as XML documents.
type DecisionRegisterRepository struct {
	project interfaces.WorkspaceStore
	machine interfaces.WorkspaceStore
}

// NewDecisionRegisterRepository creates the repository over the state directory of a
// project and the directory of the machine.
func NewDecisionRegisterRepository(project interfaces.WorkspaceStore, machine interfaces.WorkspaceStore) *DecisionRegisterRepository {
	return &DecisionRegisterRepository{project: project, machine: machine}
}

// Load reads a register. A register that was never written is empty.
func (r *DecisionRegisterRepository) Load(ctx context.Context, scope entities.DecisionRegisterScope) (entities.DecisionRegister, error) {
	source := decisionRegisterSources[scope.Kind]
	store, location := source.store(r), source.path(scope)
	register := entities.DecisionRegister{Scope: scope, Decisions: []entities.Decision{}}
	if !store.Exists(ctx, location) {
		return register, nil
	}
	content, err := store.Read(ctx, location)
	if err != nil {
		return entities.DecisionRegister{}, err
	}
	model := decisionRegisterModel{}
	if err := decodeContent(location, content, &model); err != nil {
		return entities.DecisionRegister{}, err
	}
	for _, item := range model.Decisions {
		register.Decisions = append(register.Decisions, decisionFromModel(item))
	}
	return register, nil
}

// Save writes a register.
func (r *DecisionRegisterRepository) Save(ctx context.Context, register entities.DecisionRegister) error {
	source := decisionRegisterSources[register.Scope.Kind]
	location := source.path(register.Scope)
	model := decisionRegisterModel{Demand: register.Scope.Demand, Version: documentVersion}
	for _, decision := range register.Decisions {
		model.Decisions = append(model.Decisions, decisionToModel(decision))
	}
	content, err := encodeDocument(location, &model)
	if err != nil {
		return err
	}
	return source.store(r).Write(ctx, location, content)
}

// Location returns where a register is stored, for messages.
func (r *DecisionRegisterRepository) Location(scope entities.DecisionRegisterScope) string {
	source := decisionRegisterSources[scope.Kind]
	return source.prefix + source.path(scope)
}

func decisionFromModel(model decisionModel) entities.Decision {
	decision := entities.Decision{
		ID: model.ID, Domain: model.Domain, Severity: model.Severity, Status: entities.DecisionStatus(model.Status), Authority: model.Authority,
		Question: model.Question, DecidedAt: model.DecidedAt, Title: clean(model.Title), Context: clean(model.Context),
		Justification: clean(model.Justification), Evidence: questionTexts(model.Evidence),
	}
	if model.Alternatives != nil {
		for _, alternative := range model.Alternatives.Items {
			decision.Alternatives = append(decision.Alternatives, entities.DecisionAlternative{ID: alternative.ID, Name: clean(alternative.Name), Benefits: questionTexts(alternative.Benefits), TradeOffs: questionTexts(alternative.TradeOffs)})
		}
	}
	if model.Selected != nil {
		decision.Selected = entities.DecisionSelection{Present: true, Ref: model.Selected.Ref, Text: strings.TrimSpace(clean(model.Selected.Text)), Provisional: model.Selected.Provisional}
	}
	if model.Affects != nil {
		decision.Policies = questionTexts(model.Affects.Policies)
		for _, task := range model.Affects.Tasks {
			decision.Tasks = append(decision.Tasks, task.ID)
		}
	}
	return decision
}

func decisionToModel(decision entities.Decision) decisionModel {
	model := decisionModel{
		ID: decision.ID, Domain: decision.Domain, Severity: decision.Severity, Status: string(decision.Status), Authority: decision.Authority,
		Question: decision.Question, DecidedAt: decision.DecidedAt, Title: decision.Title, Context: decision.Context,
		Justification: decision.Justification, Evidence: decision.Evidence,
	}
	if len(decision.Alternatives) > 0 {
		model.Alternatives = &decisionAlternativesModel{}
		for _, alternative := range decision.Alternatives {
			model.Alternatives.Items = append(model.Alternatives.Items, decisionAlternativeModel{ID: alternative.ID, Name: alternative.Name, Benefits: alternative.Benefits, TradeOffs: alternative.TradeOffs})
		}
	}
	if decision.Selected.Present {
		model.Selected = &decisionSelectedModel{Ref: decision.Selected.Ref, Provisional: decision.Selected.Provisional, Text: decision.Selected.Text}
	}
	if len(decision.Tasks)+len(decision.Policies) > 0 {
		model.Affects = &decisionAffectsModel{Policies: decision.Policies}
		for _, task := range decision.Tasks {
			model.Affects.Tasks = append(model.Affects.Tasks, decisionTaskReferenceModel{ID: task})
		}
	}
	return model
}
