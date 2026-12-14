package metrics

import (
	"context"
	"slices"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// ShowToolPerformanceInput selects a demand. Empty measures the whole project.
type ShowToolPerformanceInput struct {
	Demand string
}

// ShowToolPerformanceUseCase measures how each capability ran and how debugging went, from the
// evidence register and the debug sessions. The measures inform the agent; routing never uses them.
type ShowToolPerformanceUseCase struct {
	project  interfaces.ProjectRepository
	store    interfaces.StateStore
	sessions interfaces.DebugSessionRepository
	rules    policies.ToolPerformanceRules
}

// NewShowToolPerformanceUseCase creates the use case.
func NewShowToolPerformanceUseCase(project interfaces.ProjectRepository, store interfaces.StateStore, sessions interfaces.DebugSessionRepository) *ShowToolPerformanceUseCase {
	return &ShowToolPerformanceUseCase{project: project, store: store, sessions: sessions}
}

// Execute selects the demands, reads their evidence and sessions, and measures them.
func (u *ShowToolPerformanceUseCase) Execute(ctx context.Context, input ShowToolPerformanceInput) (entities.ToolPerformance, error) {
	demands, err := u.demands(ctx, input.Demand)
	if err != nil {
		return entities.ToolPerformance{}, err
	}
	records, err := u.evidence(ctx, input.Demand)
	if err != nil {
		return entities.ToolPerformance{}, err
	}
	sessions, err := u.debugSessions(ctx, demands)
	if err != nil {
		return entities.ToolPerformance{}, err
	}
	return u.measure(input.Demand, records, sessions), nil
}

func (u *ShowToolPerformanceUseCase) demands(ctx context.Context, demand string) ([]string, error) {
	demands, err := u.project.Demands(ctx)
	if err != nil || demand == "" {
		return demands, err
	}
	if !slices.Contains(demands, demand) {
		return nil, domainerrors.New(domainerrors.DemandNotFound, demand)
	}
	return []string{demand}, nil
}

func (u *ShowToolPerformanceUseCase) evidence(ctx context.Context, demand string) ([]entities.Evidence, error) {
	return u.store.Evidence(ctx, entities.EvidenceQuery{Demand: demand})
}

func (u *ShowToolPerformanceUseCase) debugSessions(ctx context.Context, demands []string) ([]entities.DebugSession, error) {
	sessions := []entities.DebugSession{}
	for _, demand := range demands {
		found, err := u.sessions.Sessions(ctx, demand)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, found...)
	}
	return sessions, nil
}

func (u *ShowToolPerformanceUseCase) measure(demand string, records []entities.Evidence, sessions []entities.DebugSession) entities.ToolPerformance {
	return entities.ToolPerformance{Demand: demand, Capabilities: u.rules.Capabilities(records), Debugging: u.rules.Debugging(sessions)}
}
