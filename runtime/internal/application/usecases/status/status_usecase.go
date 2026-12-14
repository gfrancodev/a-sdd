// Package status holds the use case that orients an agent at the start of a session.
package status

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	conditionBootstrapRequired = "bootstrap-required"
	conditionGovernanceDrifted = "governance-drifted"

	nextBootstrap = "run the bootstrap skill: asdd init, then asdd discover"
	nextReconcile = "governance drifted from the project; run the governance-drift skill"
	nextCreate    = "no active demand; create one with asdd demand create"
	nextClassify  = "classify the demand with asdd demand classify"
	nextFollow    = "run asdd demand next and follow the phase"
	nextBlocked   = "the demand is blocked; resolve the reason and run asdd demand resume"
	nextClosed    = "the active demand is closed; create or select another demand"
)

// Orientation is what an agent needs to decide its first step in a session.
type Orientation struct {
	Initialized bool
	Project     entities.ProjectRecord
	ProjectRoot string
	Repository  bool
	Revision    entities.Revision
	Governance  entities.EffectiveGovernance
	Drifted     bool
	Active      string
	Position    services.DemandPosition
	OpenTasks   int
	Next        string
}

// OrientUseCase reads the state of the project and names the next step.
type OrientUseCase struct {
	project     interfaces.ProjectRepository
	store       interfaces.StateStore
	governance  *services.GovernanceService
	facts       *services.FactService
	flow        *services.DemandFlowService
	tasks       *services.TaskStateService
	revisions   interfaces.RevisionProvider
	projectRoot string
	rules       policies.TaskRules
}

// NewOrientUseCase creates the use case.
func NewOrientUseCase(project interfaces.ProjectRepository, store interfaces.StateStore, governance *services.GovernanceService, facts *services.FactService, flow *services.DemandFlowService, tasks *services.TaskStateService, revisions interfaces.RevisionProvider, projectRoot string) *OrientUseCase {
	return &OrientUseCase{project: project, store: store, governance: governance, facts: facts, flow: flow, tasks: tasks, revisions: revisions, projectRoot: projectRoot}
}

// Execute reads the orientation.
func (u *OrientUseCase) Execute(ctx context.Context) (Orientation, error) {
	orientation, err := u.readWorkspace(ctx)
	if err != nil {
		return Orientation{}, err
	}
	if !orientation.Initialized {
		orientation.Next = nextBootstrap
		return orientation, nil
	}
	orientation, err = u.readProject(ctx, orientation)
	if err != nil {
		return Orientation{}, err
	}
	orientation, err = u.readDemand(ctx, orientation)
	if err != nil {
		return Orientation{}, err
	}
	return u.nameNextStep(ctx, orientation)
}

func (u *OrientUseCase) readWorkspace(ctx context.Context) (Orientation, error) {
	orientation := Orientation{Initialized: u.project.Initialized(ctx), ProjectRoot: u.projectRoot, Repository: u.revisions.Repository(ctx)}
	revision, err := u.revisions.Current(ctx)
	orientation.Revision = revision
	return orientation, err
}

func (u *OrientUseCase) readProject(ctx context.Context, orientation Orientation) (Orientation, error) {
	record, err := u.project.Record(ctx)
	if err != nil {
		return Orientation{}, err
	}
	governance, err := u.governance.Effective(ctx, "")
	if err != nil {
		return Orientation{}, err
	}
	state, found, err := u.store.State(ctx, services.EntityProject, "", services.EntityProject)
	if err != nil {
		return Orientation{}, err
	}
	if found {
		record.State = state
	}
	orientation.Project, orientation.Governance = record, governance
	return orientation, nil
}

func (u *OrientUseCase) readDemand(ctx context.Context, orientation Orientation) (Orientation, error) {
	active, found, err := u.store.Setting(ctx, services.SettingActiveDemand)
	if err != nil || !found || active == "" {
		return orientation, err
	}
	position, err := u.flow.Position(ctx, active)
	if err != nil {
		return Orientation{}, err
	}
	graph, states, err := u.tasks.Snapshot(ctx, active)
	if err != nil {
		return Orientation{}, err
	}
	orientation.Active, orientation.Position, orientation.OpenTasks = active, position, len(u.rules.Open(graph, states))
	return orientation, nil
}

func (u *OrientUseCase) nameNextStep(ctx context.Context, orientation Orientation) (Orientation, error) {
	scope := entities.ScopeContext{DemandID: orientation.Active}
	bootstrap, err := u.facts.Holds(ctx, conditionBootstrapRequired, scope)
	if err != nil {
		return Orientation{}, err
	}
	drifted, err := u.facts.Holds(ctx, conditionGovernanceDrifted, scope)
	if err != nil {
		return Orientation{}, err
	}
	orientation.Drifted = drifted
	byState := map[string]string{services.DemandCreated: nextClassify, services.DemandBlocked: nextBlocked, services.DemandClosed: nextClosed, services.DemandCancelled: nextClosed}
	steps := []struct {
		applies bool
		next    string
	}{
		{bootstrap, nextBootstrap},
		{drifted, nextReconcile},
		{orientation.Active == "", nextCreate},
		{byState[orientation.Position.State] != "", byState[orientation.Position.State]},
		{true, nextFollow},
	}
	for _, step := range steps {
		if step.applies {
			orientation.Next = step.next
			return orientation, nil
		}
	}
	return orientation, nil
}
