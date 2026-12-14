package demand

import (
	"context"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/factories"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// DemandSummary is one line of the list of demands.
type DemandSummary struct {
	Demand entities.Demand
	State  string
	Active bool
}

// ListDemandsUseCase lists the demands of the project with their state.
type ListDemandsUseCase struct {
	project     interfaces.ProjectRepository
	store       interfaces.StateStore
	transitions *services.TransitionService
}

// NewListDemandsUseCase creates the use case.
func NewListDemandsUseCase(project interfaces.ProjectRepository, store interfaces.StateStore, transitions *services.TransitionService) *ListDemandsUseCase {
	return &ListDemandsUseCase{project: project, store: store, transitions: transitions}
}

// Execute lists the demands.
func (u *ListDemandsUseCase) Execute(ctx context.Context) ([]DemandSummary, error) {
	identifiers, err := u.project.Demands(ctx)
	if err != nil {
		return nil, err
	}
	active, _, err := u.store.Setting(ctx, services.SettingActiveDemand)
	if err != nil {
		return nil, err
	}
	return u.summarize(ctx, identifiers, active)
}

func (u *ListDemandsUseCase) summarize(ctx context.Context, identifiers []string, active string) ([]DemandSummary, error) {
	summaries := []DemandSummary{}
	for _, id := range identifiers {
		demand, err := u.project.Demand(ctx, id)
		if err != nil {
			return nil, err
		}
		state, err := u.transitions.Current(ctx, services.EntityDemand, entities.ScopeContext{DemandID: id}, id)
		if err != nil {
			return nil, err
		}
		summaries = append(summaries, DemandSummary{Demand: demand, State: state, Active: id == active})
	}
	return summaries, nil
}

// SelectDemandUseCase makes a demand the active one.
type SelectDemandUseCase struct {
	project interfaces.ProjectRepository
	store   interfaces.StateStore
}

// NewSelectDemandUseCase creates the use case.
func NewSelectDemandUseCase(project interfaces.ProjectRepository, store interfaces.StateStore) *SelectDemandUseCase {
	return &SelectDemandUseCase{project: project, store: store}
}

// Execute selects the demand.
func (u *SelectDemandUseCase) Execute(ctx context.Context, id string) (entities.Demand, error) {
	demand, err := u.project.Demand(ctx, id)
	if err != nil {
		return entities.Demand{}, err
	}
	return demand, u.store.SetSetting(ctx, services.SettingActiveDemand, id)
}

// AddCriterionInput is an acceptance criterion stated before the demand is specified.
type AddCriterionInput struct {
	Demand     string
	Text       string
	Capability string
}

// AddCriterionUseCase adds an acceptance criterion to the record of a demand.
type AddCriterionUseCase struct {
	project interfaces.ProjectRepository
	flow    *services.DemandFlowService
	factory factories.DemandFactory
}

// NewAddCriterionUseCase creates the use case.
func NewAddCriterionUseCase(project interfaces.ProjectRepository, flow *services.DemandFlowService) *AddCriterionUseCase {
	return &AddCriterionUseCase{project: project, flow: flow}
}

// Execute adds the criterion.
func (u *AddCriterionUseCase) Execute(ctx context.Context, input AddCriterionInput) (entities.Demand, error) {
	position, err := u.locate(ctx, input)
	if err != nil {
		return entities.Demand{}, err
	}
	demand := u.factory.AddCriterion(position.Demand, entities.Criterion{Text: input.Text, Capability: input.Capability})
	demand.State, demand.Delivery = position.State, position.Delivery
	return demand, u.project.SaveDemand(ctx, demand)
}

func (u *AddCriterionUseCase) locate(ctx context.Context, input AddCriterionInput) (services.DemandPosition, error) {
	if strings.TrimSpace(input.Text) == "" {
		return services.DemandPosition{}, domainerrors.New(domainerrors.ArgumentInvalid, "a criterion needs a text")
	}
	id, err := u.flow.Active(ctx, input.Demand)
	if err != nil {
		return services.DemandPosition{}, err
	}
	position, err := u.flow.Position(ctx, id)
	if err != nil {
		return services.DemandPosition{}, err
	}
	if position.State != services.DemandCreated && position.State != demandClassified {
		return services.DemandPosition{}, domainerrors.New(domainerrors.DemandStateInvalid, "the demand is in "+position.State+"; a new criterion now is a scope change")
	}
	return position, nil
}
