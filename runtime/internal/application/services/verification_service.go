package services

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	traceVerified  = "verified"
	tracePending   = "pending"
	traceUncovered = "uncovered"
	traceFailed    = "failed"

	linkObjective = "objective"
	linkTask      = "task"
	linkCriterion = "criterion"
	linkEvidence  = "evidence"
)

var tasksThatCount = map[string]bool{policies.TaskVerified: true, policies.TaskCompleted: true, policies.TaskSkipped: true}

// VerificationService runs what the acceptance criteria name and writes the records that
// prove them: the verification record and the traceability matrix.
type VerificationService struct {
	project      interfaces.ProjectRepository
	store        interfaces.StateStore
	governance   *GovernanceService
	capabilities *CapabilityService
	evidence     *EvidenceService
	tasks        *TaskStateService
	revisions    interfaces.RevisionProvider
	clock        interfaces.Clock
}

// NewVerificationService creates the service.
func NewVerificationService(project interfaces.ProjectRepository, store interfaces.StateStore, governance *GovernanceService, capabilities *CapabilityService, evidence *EvidenceService, tasks *TaskStateService, revisions interfaces.RevisionProvider, clock interfaces.Clock) *VerificationService {
	return &VerificationService{project: project, store: store, governance: governance, capabilities: capabilities, evidence: evidence, tasks: tasks, revisions: revisions, clock: clock}
}

// RunCriteria performs every capability an acceptance criterion names that has no evidence
// on the current revision yet.
func (s *VerificationService) RunCriteria(ctx context.Context, scope entities.ScopeContext) error {
	criteria, err := s.project.Criteria(ctx, scope.DemandID, scope.TaskID)
	if err != nil {
		return err
	}
	revision, err := s.revisions.Current(ctx)
	if err != nil {
		return err
	}
	governance, err := s.governance.Effective(ctx, scope.DemandID)
	if err != nil {
		return err
	}
	performed := map[string]bool{}
	for _, criterion := range criteria {
		if criterion.Capability == "" || performed[criterion.Capability] {
			continue
		}
		performed[criterion.Capability] = true
		existing, err := s.store.Evidence(ctx, entities.EvidenceQuery{Demand: scope.DemandID, Type: entities.EvidenceCommand, Capability: criterion.Capability, Revision: revision.Tree})
		if err != nil {
			return err
		}
		if len(existing) > 0 {
			continue
		}
		run, err := s.capabilities.Run(ctx, criterion.Capability, interfaces.BuiltinInput{Demand: scope.DemandID, Task: scope.TaskID, Revision: revision, Governance: governance})
		if err != nil {
			return err
		}
		if _, err := s.evidence.RecordRun(ctx, RunRecord{Scope: scope, Run: run, Revision: revision}); err != nil {
			return err
		}
	}
	return s.evidence.Publish(ctx, scope.DemandID)
}

// Refresh writes the verification record of the scope and, for a demand, its traceability.
func (s *VerificationService) Refresh(ctx context.Context, scope entities.ScopeContext) (entities.VerificationRecord, error) {
	revision, err := s.revisions.Current(ctx)
	if err != nil {
		return entities.VerificationRecord{}, err
	}
	record, err := s.evidence.Verification(ctx, scope, revision)
	if err != nil {
		return entities.VerificationRecord{}, err
	}
	if err := s.project.SaveVerification(ctx, record); err != nil {
		return entities.VerificationRecord{}, err
	}
	if scope.TaskID != "" {
		return record, nil
	}
	return record, s.Trace(ctx, scope.DemandID, record)
}

// Trace writes the traceability matrix of a demand that has a master specification.
func (s *VerificationService) Trace(ctx context.Context, demand string, record entities.VerificationRecord) error {
	outline, specified, err := s.project.Specification(ctx, demand)
	if err != nil || !specified {
		return err
	}
	graph, states, err := s.tasks.Snapshot(ctx, demand)
	if err != nil {
		return err
	}
	criteria := map[string]entities.CriterionResult{}
	for _, criterion := range record.Criteria {
		criteria[criterion.Criterion.ID] = criterion
	}
	traceability := entities.Traceability{Demand: demand, GeneratedAt: s.clock.Now().Format(TimeFormat), Revision: record.Revision}
	for _, requirement := range outline.Requirements {
		traceability.Traces = append(traceability.Traces, traceRequirement(requirement, graph, states, criteria))
	}
	return s.project.SaveTraceability(ctx, traceability)
}

// traceRequirement follows a requirement to its tasks, criteria and evidence. It is verified
// only when it has a task and a criterion, every task is done and every criterion passed.
func traceRequirement(requirement entities.SpecifiedRequirement, graph entities.TaskGraph, states map[string]string, criteria map[string]entities.CriterionResult) entities.Trace {
	trace := entities.Trace{Requirement: requirement.ID, Status: traceVerified}
	for _, objective := range requirement.Objectives {
		trace.Links = append(trace.Links, entities.TraceLink{Kind: linkObjective, Ref: objective})
	}
	tasks := 0
	for _, task := range graph.Tasks {
		if !containsValue(task.Requirements, requirement.ID) {
			continue
		}
		tasks++
		trace.Links = append(trace.Links, entities.TraceLink{Kind: linkTask, Ref: task.ID, Status: states[task.ID]})
		if !tasksThatCount[states[task.ID]] {
			trace.Status = tracePending
		}
	}
	for _, id := range requirement.Criteria {
		result := criteria[id]
		trace.Links = append(trace.Links, entities.TraceLink{Kind: linkCriterion, Ref: id, Status: result.Status})
		for _, evidence := range result.Evidence {
			trace.Links = append(trace.Links, entities.TraceLink{Kind: linkEvidence, Ref: evidence, Status: result.Status})
		}
		if result.Status == entities.OutcomeFailed {
			trace.Status = traceFailed
		}
		if result.Status != entities.OutcomePassed && trace.Status == traceVerified {
			trace.Status = tracePending
		}
	}
	if tasks == 0 || len(requirement.Criteria) == 0 {
		trace.Status = traceUncovered
	}
	return trace
}

func containsValue(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}
