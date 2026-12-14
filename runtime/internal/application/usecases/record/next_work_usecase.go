package record

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// ProjectAgenda is what should be worked on now across every demand of a project.
type ProjectAgenda struct {
	Recommended string
	Steps       []entities.NextStep
}

// NextWorkUseCase orients a session across every demand of the project: one next step per
// demand with its exact command, and the reason of the ones that cannot continue.
type NextWorkUseCase struct {
	project interfaces.ProjectRepository
	advisor *NextStepAdvisor
}

// NewNextWorkUseCase creates the use case.
func NewNextWorkUseCase(project interfaces.ProjectRepository, advisor *NextStepAdvisor) *NextWorkUseCase {
	return &NextWorkUseCase{project: project, advisor: advisor}
}

// Execute returns the agenda of the project.
func (u *NextWorkUseCase) Execute(ctx context.Context) (ProjectAgenda, error) {
	demands, err := u.list(ctx)
	if err != nil {
		return ProjectAgenda{}, err
	}
	agenda, err := u.advise(ctx, demands)
	if err != nil {
		return ProjectAgenda{}, err
	}
	return u.recommend(agenda), nil
}

func (u *NextWorkUseCase) list(ctx context.Context) ([]string, error) {
	if !u.project.Initialized(ctx) {
		return nil, domainerrors.New(domainerrors.ProjectNotInitialized, initializeFirst)
	}
	return u.project.Demands(ctx)
}

func (u *NextWorkUseCase) advise(ctx context.Context, demands []string) (ProjectAgenda, error) {
	agenda := ProjectAgenda{Steps: []entities.NextStep{}}
	for _, demand := range demands {
		step, err := u.advisor.Advise(ctx, demand)
		if err != nil {
			return ProjectAgenda{}, err
		}
		agenda.Steps = append(agenda.Steps, step)
	}
	return agenda, nil
}

// recommend picks the demand to work on now: the active one when it can continue, otherwise
// the oldest demand that can.
func (u *NextWorkUseCase) recommend(agenda ProjectAgenda) ProjectAgenda {
	for _, step := range agenda.Steps {
		workable := !step.Blocked && !step.Finished
		if workable && (step.Active || agenda.Recommended == "") {
			agenda.Recommended = step.Demand
		}
	}
	return agenda
}
