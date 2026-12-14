package services

import (
	"context"
	"strconv"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	EntityProject = "project"
	EntityDemand  = "demand"
	EntityTask    = "task"

	SettingActiveDemand       = "demand.active"
	SettingFingerprintCurrent = "project.fingerprint-current"
	SettingOpenQuestions      = "project.unresolved-critical-questions"
	SettingOpenDecisions      = "demand.unresolved-critical-decisions."
	SettingBaselineTree       = "demand.baseline-tree."
	SettingTaskStartTree      = "task.start-tree."

	projectIdentifier   = "project"
	governanceFactSpace = "governance."
	trueText            = "true"
	falseText           = "false"
	zeroText            = "0"
)

// classificationDefaults are the facts assumed when the classification does not state them.
var classificationDefaults = entities.Facts{
	"demand.critical-decisions": zeroText,
	"demand.breaking-change":    falseText,
	"demand.security-sensitive": falseText,
	"demand.data-migration":     falseText,
	"demand.user-interface":     falseText,
	"demand.milestones":         falseText,
}

// FactService observes the facts that conditions are evaluated against.
type FactService struct {
	protocol   interfaces.ProtocolRepository
	project    interfaces.ProjectRepository
	store      interfaces.StateStore
	governance *GovernanceService
	tasks      *TaskStateService
	revisions  interfaces.RevisionProvider
	rules      policies.TaskRules
}

// NewFactService creates the service.
func NewFactService(protocol interfaces.ProtocolRepository, project interfaces.ProjectRepository, store interfaces.StateStore, governance *GovernanceService, tasks *TaskStateService, revisions interfaces.RevisionProvider) *FactService {
	return &FactService{protocol: protocol, project: project, store: store, governance: governance, tasks: tasks, revisions: revisions}
}

// Facts returns the facts of the project and, when the scope names them, of the demand and of the task.
func (s *FactService) Facts(ctx context.Context, scope entities.ScopeContext) (entities.Facts, error) {
	facts, err := s.projectFacts(ctx)
	if err != nil {
		return nil, err
	}
	governanceFacts, err := s.governanceFacts(ctx, scope.DemandID)
	if err != nil {
		return nil, err
	}
	demandFacts, err := s.demandFacts(ctx, scope)
	if err != nil {
		return nil, err
	}
	return facts.Merge(governanceFacts, demandFacts), nil
}

// Evaluator returns the evaluator of the named conditions.
func (s *FactService) Evaluator(ctx context.Context) (policies.ConditionEvaluator, error) {
	conditions, err := s.protocol.Conditions(ctx)
	if err != nil {
		return policies.ConditionEvaluator{}, err
	}
	return policies.NewConditionEvaluator(conditions), nil
}

// Holds reports whether a named condition is true in a scope.
func (s *FactService) Holds(ctx context.Context, condition string, scope entities.ScopeContext) (bool, error) {
	evaluator, err := s.Evaluator(ctx)
	if err != nil {
		return false, err
	}
	facts, err := s.Facts(ctx, scope)
	if err != nil {
		return false, err
	}
	return evaluator.Holds(condition, facts), nil
}

func (s *FactService) projectFacts(ctx context.Context) (entities.Facts, error) {
	facts := entities.Facts{
		"project.initialized":                   strconv.FormatBool(s.project.Initialized(ctx)),
		"project.protocol-current":              trueText,
		"project.vcs":                           "none",
		"project.fingerprint-current":           trueText,
		"project.unresolved-critical-questions": zeroText,
	}
	if s.revisions.Repository(ctx) {
		facts["project.vcs"] = "git"
	}
	if !s.project.Initialized(ctx) {
		return facts, nil
	}
	state, _, err := s.store.State(ctx, EntityProject, "", projectIdentifier)
	if err != nil {
		return nil, err
	}
	facts["project.state"] = state
	for fact, setting := range map[string]string{"project.fingerprint-current": SettingFingerprintCurrent, "project.unresolved-critical-questions": SettingOpenQuestions} {
		value, found, err := s.store.Setting(ctx, setting)
		if err != nil {
			return nil, err
		}
		if found {
			facts[fact] = value
		}
	}
	return facts, nil
}

func (s *FactService) governanceFacts(ctx context.Context, demand string) (entities.Facts, error) {
	governance, err := s.governance.Effective(ctx, demand)
	if err != nil {
		return nil, err
	}
	facts := entities.Facts{}
	for id, policy := range governance.Policies {
		facts[governanceFactSpace+id] = policy.Value
	}
	return facts, nil
}

func (s *FactService) demandFacts(ctx context.Context, scope entities.ScopeContext) (entities.Facts, error) {
	if scope.DemandID == "" {
		return entities.Facts{}, nil
	}
	demand, err := s.project.Demand(ctx, scope.DemandID)
	if err != nil {
		return nil, err
	}
	facts := classificationDefaults.Merge(entities.Facts{
		"demand.id": demand.ID, "demand.type": demand.Classification.Type, "demand.complexity": demand.Classification.Complexity,
		"demand.risk": demand.Classification.Risk, "demand.workflow": demand.Classification.Workflow,
		"demand.unresolved-critical-decisions": zeroText,
	})
	for field, value := range demand.Classification.Fields {
		facts["demand."+field] = value
	}
	state, found, err := s.store.State(ctx, EntityDemand, "", scope.DemandID)
	if err != nil {
		return nil, err
	}
	facts["demand.state"] = DemandCreated
	if found {
		facts["demand.state"] = state
	}
	if open, found, err := s.store.Setting(ctx, SettingOpenDecisions+scope.DemandID); err == nil && found {
		facts["demand.unresolved-critical-decisions"] = open
	}
	graph, states, err := s.tasks.Snapshot(ctx, scope.DemandID)
	if err != nil {
		return nil, err
	}
	facts["demand.open-tasks"] = strconv.Itoa(len(s.rules.Open(graph, states)))
	if scope.TaskID != "" {
		facts["task.id"] = scope.TaskID
		facts["task.state"] = states[scope.TaskID]
	}
	return facts, nil
}
