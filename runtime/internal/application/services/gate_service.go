package services

import (
	"context"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	gateScopeTask     = "task"
	bindingSeparator  = "="
	booleanTrue       = "true"
	checkPassedText   = "passed"
	checkSkippedText  = "not applicable: the condition does not hold"
	probeMissingText  = "the probe is not available in this build, so the control cannot be evaluated"
	documentsMissing  = "no document exists yet"
	evidenceMissing   = "no evidence on the current revision"
	attestationAbsent = "no attestation was recorded"
)

// GateService evaluates gates. The agent never declares a gate passed.
type GateService struct {
	protocol    interfaces.ProtocolRepository
	project     interfaces.ProjectRepository
	store       interfaces.StateStore
	documents   interfaces.CollectionDocuments
	engine      interfaces.XMLEngine
	governance  *GovernanceService
	facts       *FactService
	hooks       *HookService
	evidence    *EvidenceService
	tasks       *TaskStateService
	revisions   interfaces.RevisionProvider
	probes      map[string]interfaces.Probe
	evaluations map[string]gateCheckEvaluation
}

// gateEvaluation carries what every check of one evaluation needs.
type gateEvaluation struct {
	gate       entities.Gate
	scope      entities.ScopeContext
	revision   entities.Revision
	governance entities.EffectiveGovernance
}

type gateCheckEvaluation func(ctx context.Context, evaluation gateEvaluation, check entities.GateCheck) (bool, string, error)

// NewGateService creates the service. Probes are indexed by identifier.
func NewGateService(protocol interfaces.ProtocolRepository, project interfaces.ProjectRepository, store interfaces.StateStore, documents interfaces.CollectionDocuments, engine interfaces.XMLEngine, governance *GovernanceService, facts *FactService, hooks *HookService, evidence *EvidenceService, tasks *TaskStateService, revisions interfaces.RevisionProvider, probes map[string]interfaces.Probe) *GateService {
	service := &GateService{protocol: protocol, project: project, store: store, documents: documents, engine: engine, governance: governance, facts: facts, hooks: hooks, evidence: evidence, tasks: tasks, revisions: revisions, probes: probes}
	service.evaluations = map[string]gateCheckEvaluation{
		"assert":            service.checkAssertion,
		"document-valid":    service.checkDocuments,
		"hooks-passed":      service.checkHooks,
		"evidence-complete": service.checkEvidence,
		"attestation":       service.checkAttestation,
		"state":             service.checkState,
		"policy":            service.checkPolicy,
		"condition-ref":     service.checkCondition,
		"workspace-check":   service.checkProbe,
	}
	return service
}

// Evaluate evaluates a gate in a scope.
func (s *GateService) Evaluate(ctx context.Context, gateID string, scope entities.ScopeContext) (entities.GateResult, error) {
	gates, err := s.protocol.Gates(ctx)
	if err != nil {
		return entities.GateResult{}, err
	}
	gate, declared := gates[gateID]
	if !declared {
		return entities.GateResult{}, domainerrors.New(domainerrors.GateUnknown, gateID)
	}
	revision, err := s.revisions.Current(ctx)
	if err != nil {
		return entities.GateResult{}, err
	}
	governance, err := s.governance.Effective(ctx, scope.DemandID)
	if err != nil {
		return entities.GateResult{}, err
	}
	evaluation := gateEvaluation{gate: gate, scope: scope, revision: revision, governance: governance}
	result := entities.GateResult{Gate: gate, Status: entities.OutcomePassed}
	for _, check := range gate.Checks {
		checked, err := s.evaluateCheck(ctx, evaluation, check)
		if err != nil {
			return entities.GateResult{}, err
		}
		result.Checks = append(result.Checks, checked)
		if checked.Status == entities.OutcomeFailed {
			result.Status = entities.OutcomeFailed
		}
	}
	return result, nil
}

// EvaluateAll evaluates several gates and reports whether every blocking one passed.
func (s *GateService) EvaluateAll(ctx context.Context, gateIDs []string, scope entities.ScopeContext) ([]entities.GateResult, bool, error) {
	results := []entities.GateResult{}
	passed := true
	for _, id := range gateIDs {
		result, err := s.Evaluate(ctx, id, scope)
		if err != nil {
			return nil, false, err
		}
		results = append(results, result)
		passed = passed && result.Passed()
	}
	return results, passed, nil
}

func (s *GateService) evaluateCheck(ctx context.Context, evaluation gateEvaluation, check entities.GateCheck) (entities.CheckResult, error) {
	if check.When != "" {
		applies, err := s.facts.Holds(ctx, check.When, evaluation.scope)
		if err != nil {
			return entities.CheckResult{}, err
		}
		if !applies {
			return entities.CheckResult{Check: check, Status: entities.OutcomeSkipped, Message: checkSkippedText}, nil
		}
	}
	evaluate, known := s.evaluations[check.Kind]
	if !known {
		return entities.CheckResult{Check: check, Status: entities.OutcomeFailed, Message: "the runtime does not know the check " + check.Kind}, nil
	}
	passed, message, err := evaluate(ctx, evaluation, check)
	if err != nil {
		return entities.CheckResult{}, err
	}
	if passed {
		return entities.CheckResult{Check: check, Status: entities.OutcomePassed, Message: message}, nil
	}
	return entities.CheckResult{Check: check, Status: entities.OutcomeFailed, Message: message}, nil
}

func (s *GateService) checkAssertion(ctx context.Context, evaluation gateEvaluation, check entities.GateCheck) (bool, string, error) {
	documents, err := s.documents.Documents(ctx, check.Collection, evaluation.scope)
	if err != nil {
		return false, "", err
	}
	bound := map[string][]interfaces.XMLDocument{}
	for _, pair := range strings.Fields(check.Bind) {
		name, collection, _ := strings.Cut(pair, bindingSeparator)
		related, err := s.documents.Documents(ctx, collection, evaluation.scope)
		if err != nil {
			return false, "", err
		}
		bound[name] = related
	}
	for _, document := range documents {
		items, err := s.engine.Evaluate(ctx, interfaces.XPathRequest{Expression: check.Test, Context: document, Documents: bound})
		if err != nil {
			return false, "", err
		}
		if len(items) != 1 || items[0].Value != booleanTrue {
			return false, document.Label() + ": " + check.Description, nil
		}
	}
	return true, checkPassedText, nil
}

func (s *GateService) checkDocuments(ctx context.Context, evaluation gateEvaluation, check entities.GateCheck) (bool, string, error) {
	count, issues, err := s.documents.Validate(ctx, check.Collection, evaluation.scope)
	if err != nil {
		return false, "", err
	}
	if count == 0 {
		return false, check.Collection + ": " + documentsMissing, nil
	}
	if len(issues) > 0 {
		return false, issues[0].Path + ": " + issues[0].Message, nil
	}
	return true, checkPassedText, nil
}

func (s *GateService) checkHooks(ctx context.Context, evaluation gateEvaluation, check entities.GateCheck) (bool, string, error) {
	hooks, err := s.hooks.Applicable(ctx, check.Event, evaluation.scope)
	if err != nil {
		return false, "", err
	}
	for _, hook := range hooks {
		if !hook.Blocking || hook.FailureAction == failureActionWarn {
			continue
		}
		records, err := s.store.Evidence(ctx, entities.EvidenceQuery{Demand: evaluation.scope.DemandID, Task: s.evidenceTask(evaluation), Event: check.Event, Hook: hook.ID, Revision: evaluation.revision.Tree})
		if err != nil {
			return false, "", err
		}
		if len(records) == 0 {
			return false, "hook " + hook.ID + ": " + evidenceMissing, nil
		}
		if records[0].Status == entities.OutcomeFailed || records[0].Status == entities.OutcomeNotVerified {
			return false, "hook " + hook.ID + " failed: " + records[0].Summary, nil
		}
	}
	return true, checkPassedText, nil
}

func (s *GateService) checkEvidence(ctx context.Context, evaluation gateEvaluation, _ entities.GateCheck) (bool, string, error) {
	scope := evaluation.scope
	scope.TaskID = s.evidenceTask(evaluation)
	record, err := s.evidence.Verification(ctx, scope, evaluation.revision)
	if err != nil {
		return false, "", err
	}
	if len(record.Criteria) == 0 {
		return false, "no acceptance criterion is declared", nil
	}
	for _, criterion := range record.Criteria {
		if criterion.Status != entities.OutcomePassed {
			return false, "criterion " + criterion.Criterion.ID + " is " + criterion.Status + ": " + criterion.Notes, nil
		}
	}
	return true, checkPassedText, nil
}

func (s *GateService) checkAttestation(ctx context.Context, evaluation gateEvaluation, check entities.GateCheck) (bool, string, error) {
	records, err := s.store.Evidence(ctx, entities.EvidenceQuery{Demand: evaluation.scope.DemandID, Task: s.evidenceTask(evaluation), Type: entities.EvidenceAttestation, Subject: check.Subject})
	if err != nil {
		return false, "", err
	}
	for _, record := range records {
		if record.Status == entities.OutcomePassed && record.Authority == check.Authority {
			return true, checkPassedText, nil
		}
	}
	return false, check.Subject + " by " + check.Authority + ": " + attestationAbsent, nil
}

func (s *GateService) checkState(ctx context.Context, evaluation gateEvaluation, check entities.GateCheck) (bool, string, error) {
	accepted := map[string]bool{}
	for _, state := range check.In {
		accepted[state] = true
	}
	if check.Entity != EntityTask {
		state, _, err := s.store.State(ctx, check.Entity, "", s.entityIdentifier(check.Entity, evaluation.scope))
		return accepted[state], check.Entity + " is " + state, err
	}
	graph, states, err := s.tasks.Snapshot(ctx, evaluation.scope.DemandID)
	if err != nil {
		return false, "", err
	}
	if evaluation.gate.Scope == gateScopeTask {
		return accepted[states[evaluation.scope.TaskID]], "task " + evaluation.scope.TaskID + " is " + states[evaluation.scope.TaskID], nil
	}
	for _, task := range graph.Tasks {
		if task.Required && !accepted[states[task.ID]] {
			return false, "task " + task.ID + " is " + states[task.ID], nil
		}
	}
	return len(graph.Tasks) > 0, checkPassedText, nil
}

func (s *GateService) checkPolicy(_ context.Context, evaluation gateEvaluation, check entities.GateCheck) (bool, string, error) {
	policy, defined := evaluation.governance.Policies[check.Policy]
	if !defined {
		return false, "the policy " + check.Policy + " is not defined", nil
	}
	if check.Resolved && (policy.Status == entities.StatusUnresolved || policy.Status == entities.StatusConflicting) {
		return false, "the policy " + check.Policy + " is " + string(policy.Status), nil
	}
	if check.Equals != "" && policy.Value != check.Equals {
		return false, "the policy " + check.Policy + " is " + policy.Value, nil
	}
	return true, check.Policy + " is " + policy.Value, nil
}

func (s *GateService) checkCondition(ctx context.Context, evaluation gateEvaluation, check entities.GateCheck) (bool, string, error) {
	holds, err := s.facts.Holds(ctx, check.Ref, evaluation.scope)
	return holds, "condition " + check.Ref, err
}

func (s *GateService) checkProbe(ctx context.Context, evaluation gateEvaluation, check entities.GateCheck) (bool, string, error) {
	probe, known := s.probes[check.Probe]
	if !known {
		return false, check.Probe + ": " + probeMissingText, nil
	}
	return probe(ctx, interfaces.ProbeInput{Demand: evaluation.scope.DemandID, Task: evaluation.scope.TaskID, Resource: evaluation.scope.ResourceID, Revision: evaluation.revision, Governance: evaluation.governance})
}

// evidenceTask returns the task whose evidence a check reads: the task for task gates and
// none for demand gates, where evidence belongs to the demand as a whole.
func (s *GateService) evidenceTask(evaluation gateEvaluation) string {
	if evaluation.gate.Scope == gateScopeTask {
		return evaluation.scope.TaskID
	}
	return ""
}

func (s *GateService) entityIdentifier(entity string, scope entities.ScopeContext) string {
	identifiers := map[string]string{EntityProject: projectIdentifier, EntityDemand: scope.DemandID}
	return identifiers[entity]
}
