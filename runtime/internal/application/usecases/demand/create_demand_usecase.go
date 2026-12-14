// Package demand holds the use cases that drive a demand through its workflow.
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

const (
	demandSequence       = "demand"
	deliveryTargetPolicy = "engineering.delivery-target"
	createTransition     = "create"
	eventDemandReceived  = "demand.received"
)

// CreateDemandInput describes a new demand.
type CreateDemandInput struct {
	Title     string
	Request   string
	Objective string
	Criteria  []entities.Criterion
}

// CreateDemandUseCase records a new demand and makes it the active one.
type CreateDemandUseCase struct {
	project    interfaces.ProjectRepository
	store      interfaces.StateStore
	governance *services.GovernanceService
	hooks      *services.HookService
	clock      interfaces.Clock
	factory    factories.DemandFactory
}

// NewCreateDemandUseCase creates the use case.
func NewCreateDemandUseCase(project interfaces.ProjectRepository, store interfaces.StateStore, governance *services.GovernanceService, hooks *services.HookService, clock interfaces.Clock) *CreateDemandUseCase {
	return &CreateDemandUseCase{project: project, store: store, governance: governance, hooks: hooks, clock: clock}
}

// Execute creates the demand.
func (u *CreateDemandUseCase) Execute(ctx context.Context, input CreateDemandInput) (entities.Demand, error) {
	if err := u.checkInput(ctx, input); err != nil {
		return entities.Demand{}, err
	}
	id, err := u.nextIdentifier(ctx)
	if err != nil {
		return entities.Demand{}, err
	}
	demand, err := u.build(ctx, id, input)
	if err != nil {
		return entities.Demand{}, err
	}
	if err := u.persist(ctx, demand); err != nil {
		return entities.Demand{}, err
	}
	return demand, u.announce(ctx, demand)
}

func (u *CreateDemandUseCase) checkInput(ctx context.Context, input CreateDemandInput) error {
	if !u.project.Initialized(ctx) {
		return domainerrors.New(domainerrors.ProjectNotInitialized, "run asdd init")
	}
	if strings.TrimSpace(input.Title) == "" {
		return domainerrors.New(domainerrors.ArgumentInvalid, "a demand needs a title")
	}
	governance, err := u.governance.Effective(ctx, "")
	if err != nil {
		return err
	}
	if !governance.Valid() {
		return domainerrors.New(domainerrors.GovernanceInvalid, "run asdd governance compile to see which layer holds a value governance does not accept")
	}
	return nil
}

func (u *CreateDemandUseCase) nextIdentifier(ctx context.Context) (string, error) {
	existing, err := u.project.Demands(ctx)
	if err != nil {
		return "", err
	}
	taken := map[string]bool{}
	for _, id := range existing {
		taken[id] = true
	}
	for {
		sequence, err := u.store.NextIdentifier(ctx, demandSequence)
		if err != nil {
			return "", err
		}
		if id := u.factory.Identifier(sequence); !taken[id] {
			return id, nil
		}
	}
}

func (u *CreateDemandUseCase) build(ctx context.Context, id string, input CreateDemandInput) (entities.Demand, error) {
	governance, err := u.governance.Effective(ctx, "")
	if err != nil {
		return entities.Demand{}, err
	}
	target, _ := governance.Value(deliveryTargetPolicy)
	return u.factory.Create(id, input.Title, input.Request, input.Objective, input.Criteria, target, u.clock.Now().Format(services.TimeFormat)), nil
}

func (u *CreateDemandUseCase) persist(ctx context.Context, demand entities.Demand) error {
	if err := u.project.SaveDemand(ctx, demand); err != nil {
		return err
	}
	change := entities.StateChange{Entity: services.EntityDemand, ID: demand.ID, To: demand.State, Transition: createTransition, Actor: services.ActorAgent, At: demand.CreatedAt}
	if err := u.store.Transition(ctx, change); err != nil {
		return err
	}
	return u.store.SetSetting(ctx, services.SettingActiveDemand, demand.ID)
}

func (u *CreateDemandUseCase) announce(ctx context.Context, demand entities.Demand) error {
	_, err := u.hooks.Emit(ctx, eventDemandReceived, entities.ScopeContext{DemandID: demand.ID}, nil)
	return err
}
