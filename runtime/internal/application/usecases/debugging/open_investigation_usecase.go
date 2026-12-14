package debugging

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	policyRequiredFor        = "debugging.session.required-for"
	defaultRequiredFor       = "unknown-cause"
	verificationFailedSignal = "verification-failure"
)

// investigationThresholds is the failed verification of a task, counted from one, from which
// each value of debugging.session.required-for opens a session. A value absent here, such as
// never, opens none.
var investigationThresholds = map[string]int{"always": 1, "unknown-cause": 2}

// closedSessionStatuses are the statuses of a session that no longer investigates.
var closedSessionStatuses = map[string]bool{entities.DebugStatusVerified: true, entities.DebugStatusBlocked: true}

// OpenInvestigationUseCase opens, by itself, the debug session of a task that failed its
// verification, as governance decides, and reuses the session already investigating the task.
type OpenInvestigationUseCase struct {
	keeper     SessionKeeper
	governance *services.GovernanceService
	starter    *StartDebugSessionUseCase
}

// NewOpenInvestigationUseCase creates the use case.
func NewOpenInvestigationUseCase(keeper SessionKeeper, governance *services.GovernanceService, starter *StartDebugSessionUseCase) *OpenInvestigationUseCase {
	return &OpenInvestigationUseCase{keeper: keeper, governance: governance, starter: starter}
}

// Execute returns the session investigating the failure, or an empty identifier when
// governance does not ask for one yet.
func (u *OpenInvestigationUseCase) Execute(ctx context.Context, request entities.InvestigationRequest) (string, error) {
	required, err := u.required(ctx, request)
	if err != nil || !required {
		return "", err
	}
	existing, err := u.existing(ctx, request)
	if err != nil || existing != "" {
		return existing, err
	}
	return u.open(ctx, request)
}

func (u *OpenInvestigationUseCase) required(ctx context.Context, request entities.InvestigationRequest) (bool, error) {
	governance, err := u.governance.Effective(ctx, request.Demand)
	if err != nil {
		return false, err
	}
	value, defined := governance.Value(policyRequiredFor)
	if !defined {
		value = defaultRequiredFor
	}
	threshold, opens := investigationThresholds[value]
	return opens && request.Failures >= threshold, nil
}

func (u *OpenInvestigationUseCase) existing(ctx context.Context, request entities.InvestigationRequest) (string, error) {
	sessions, err := u.keeper.sessions.Sessions(ctx, request.Demand)
	if err != nil {
		return "", err
	}
	for _, session := range sessions {
		if session.Task == request.Task && !closedSessionStatuses[session.Status] {
			return session.ID, nil
		}
	}
	return "", nil
}

func (u *OpenInvestigationUseCase) open(ctx context.Context, request entities.InvestigationRequest) (string, error) {
	result, err := u.starter.Execute(ctx, StartDebugSessionInput{Demand: request.Demand, Task: request.Task, Signal: verificationFailedSignal, Symptom: request.Symptom})
	return result.Session.ID, err
}
