package services

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/factories"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// ReadinessService writes what the runtime owes a demand before execution: the baseline
// and, for a demand that needs no planning, its single task. Both are written once.
type ReadinessService struct {
	project    interfaces.ProjectRepository
	store      interfaces.StateStore
	governance *GovernanceService
	revisions  interfaces.RevisionProvider
	clock      interfaces.Clock
	factory    factories.DemandFactory
}

// NewReadinessService creates the service.
func NewReadinessService(project interfaces.ProjectRepository, store interfaces.StateStore, governance *GovernanceService, revisions interfaces.RevisionProvider, clock interfaces.Clock) *ReadinessService {
	return &ReadinessService{project: project, store: store, governance: governance, revisions: revisions, clock: clock}
}

// EnsureBaseline captures the revision the demand starts from, unless it was captured already.
func (s *ReadinessService) EnsureBaseline(ctx context.Context, demand string) error {
	if _, captured, err := s.store.Setting(ctx, SettingBaselineTree+demand); err != nil || captured {
		return err
	}
	revision, err := s.revisions.Current(ctx)
	if err != nil {
		return err
	}
	governance, err := s.governance.Effective(ctx, demand)
	if err != nil {
		return err
	}
	if err := s.project.SaveBaseline(ctx, demand, revision, governance.Hash, s.clock.Now().Format(TimeFormat)); err != nil {
		return err
	}
	return s.store.SetSetting(ctx, SettingBaselineTree+demand, revision.Tree)
}

// EnsureSingleTask writes the task graph of a demand that needs no planning, unless one exists.
func (s *ReadinessService) EnsureSingleTask(ctx context.Context, demand entities.Demand) error {
	_, planned, err := s.project.TaskGraph(ctx, demand.ID)
	if err != nil || planned {
		return err
	}
	return s.project.SaveTaskGraph(ctx, s.factory.SingleTaskGraph(demand))
}
