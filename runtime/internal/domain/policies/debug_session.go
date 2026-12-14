package policies

import (
	"fmt"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

const hypothesisIdentifierForm = "HYP-%03d"

// closedDebugStatuses accept no change.
var closedDebugStatuses = map[string]bool{entities.DebugStatusVerified: true, entities.DebugStatusBlocked: true}

// testedHypothesisStatuses are the results a test of a hypothesis records.
var testedHypothesisStatuses = map[string]bool{entities.HypothesisConfirmed: true, entities.HypothesisRefuted: true, entities.HypothesisInconclusive: true}

// reproductionStatuses are the results a reproduction attempt records.
var reproductionStatuses = map[string]bool{entities.ReproductionConfirmed: true, entities.ReproductionNotReproduced: true}

// DebugSessionRules are the rules of a debug session: evidence before a hypothesis is settled,
// a root cause only from a confirmed hypothesis, a resolution only with a regression test,
// a verification only with evidence, and a budget of hypotheses.
type DebugSessionRules struct{}

// StrategyFor finds the strategy that declares a signal.
func (DebugSessionRules) StrategyFor(catalog entities.DebugCatalog, signal string) (entities.DebugStrategy, error) {
	for _, strategy := range catalog.Strategies {
		if containsFold(strategy.Signals, signal) {
			return strategy, nil
		}
	}
	return entities.DebugStrategy{}, domainerrors.New(domainerrors.DebugSignalUnknown, signal)
}

// Open refuses any change to a verified or blocked session.
func (DebugSessionRules) Open(session entities.DebugSession) error {
	if closedDebugStatuses[session.Status] {
		return domainerrors.New(domainerrors.DebugSessionClosed, session.ID+" is "+session.Status)
	}
	return nil
}

// Reproduce records a reproduction attempt; a confirmed one needs evidence.
func (DebugSessionRules) Reproduce(session entities.DebugSession, status string, evidence []string, note string) (entities.DebugSession, error) {
	if !reproductionStatuses[status] {
		return session, domainerrors.New(domainerrors.ArgumentInvalid, "the reproduction is confirmed or not-reproduced")
	}
	if status == entities.ReproductionConfirmed && len(evidence) == 0 {
		return session, domainerrors.New(domainerrors.DebugEvidenceRequired, "a confirmed reproduction cites the evidence that shows the failure")
	}
	session.Reproduction = &entities.DebugReproduction{Status: status, Evidence: evidence, Note: note}
	return session, nil
}

// DebugAllowance is the time and cost a session may spend and what it has spent.
type DebugAllowance struct {
	MaxMinutes      int
	MaxCostMicros   int64
	SpentMinutes    int
	SpentCostMicros int64
}

// Spend blocks a session that stayed open longer than its time budget or whose demand
// recorded more usage than its cost budget while it was open.
func (DebugSessionRules) Spend(session entities.DebugSession, allowance DebugAllowance) (entities.DebugSession, error) {
	if allowance.SpentMinutes > allowance.MaxMinutes {
		return exhaust(session, fmt.Sprintf("open for %d minutes, over the time budget of %d; escalate through the workflow of the strategy", allowance.SpentMinutes, allowance.MaxMinutes))
	}
	if allowance.SpentCostMicros > allowance.MaxCostMicros {
		return exhaust(session, fmt.Sprintf("%s spent while open, over the cost budget of %s; escalate through the workflow of the strategy", dollars(allowance.SpentCostMicros), dollars(allowance.MaxCostMicros)))
	}
	return session, nil
}

// Propose adds a hypothesis. When the budget is spent the session is blocked instead.
func (DebugSessionRules) Propose(session entities.DebugSession, description string, budget int) (entities.DebugSession, string, error) {
	if session.Reproduction == nil {
		return session, "", domainerrors.New(domainerrors.DebugOutOfOrder, "record the reproduction, or that the failure did not reproduce, before proposing a hypothesis")
	}
	if len(session.Hypotheses) >= budget {
		blocked, err := exhaust(session, fmt.Sprintf("%d hypotheses proposed without a confirmed cause; escalate through the workflow of the strategy", len(session.Hypotheses)))
		return blocked, "", err
	}
	id := fmt.Sprintf(hypothesisIdentifierForm, len(session.Hypotheses)+1)
	session.Hypotheses = append(session.Hypotheses, entities.DebugHypothesis{ID: id, Status: entities.HypothesisProposed, Description: description})
	return session, id, nil
}

// Test records what testing a hypothesis showed. A test without evidence is not a test.
func (DebugSessionRules) Test(session entities.DebugSession, hypothesis string, status string, evidence []string, note string) (entities.DebugSession, error) {
	if !testedHypothesisStatuses[status] {
		return session, domainerrors.New(domainerrors.ArgumentInvalid, "a tested hypothesis is confirmed, refuted or inconclusive")
	}
	if len(evidence) == 0 {
		return session, domainerrors.New(domainerrors.DebugEvidenceRequired, "testing "+hypothesis+" cites the evidence it produced")
	}
	position := hypothesisPosition(session, hypothesis)
	if position < 0 {
		return session, domainerrors.New(domainerrors.DebugHypothesisNotFound, hypothesis)
	}
	session.Hypotheses[position].Status = status
	session.Hypotheses[position].Evidence = evidence
	session.Hypotheses[position].Note = note
	return session, nil
}

// Diagnose records the root cause, which only a confirmed hypothesis establishes.
func (DebugSessionRules) Diagnose(session entities.DebugSession, hypothesis string, text string, at string) (entities.DebugSession, error) {
	position := hypothesisPosition(session, hypothesis)
	if position < 0 {
		return session, domainerrors.New(domainerrors.DebugHypothesisNotFound, hypothesis)
	}
	if session.Hypotheses[position].Status != entities.HypothesisConfirmed {
		return session, domainerrors.New(domainerrors.DebugRootCauseUnconfirmed, hypothesis+" is "+session.Hypotheses[position].Status)
	}
	session.RootCause = &entities.DebugRootCause{Hypothesis: hypothesis, Text: text, At: at}
	session.Status = entities.DebugStatusDiagnosed
	return session, nil
}

// Resolve records the correction of a diagnosed session with its regression test.
func (DebugSessionRules) Resolve(session entities.DebugSession, text string, regressionTest string, at string) (entities.DebugSession, error) {
	if session.RootCause == nil {
		return session, domainerrors.New(domainerrors.DebugOutOfOrder, "record the root cause before the resolution")
	}
	if regressionTest == "" {
		return session, domainerrors.New(domainerrors.DebugOutOfOrder, "a resolution names the regression test that would have caught the failure")
	}
	session.Resolution = &entities.DebugResolution{Text: text, RegressionTest: regressionTest, At: at}
	session.Status = entities.DebugStatusResolved
	return session, nil
}

// Verify closes a resolved session with the evidence that the failure is gone.
func (DebugSessionRules) Verify(session entities.DebugSession, evidence []string, at string) (entities.DebugSession, error) {
	if session.Resolution == nil {
		return session, domainerrors.New(domainerrors.DebugOutOfOrder, "resolve the session before verifying it")
	}
	if len(evidence) == 0 {
		return session, domainerrors.New(domainerrors.DebugEvidenceRequired, "a verification cites the evidence that the failure is gone")
	}
	session.Verification = evidence
	session.VerifiedAt = at
	session.Status = entities.DebugStatusVerified
	return session, nil
}

// Block stops a session that cannot go on, with the reason.
func (DebugSessionRules) Block(session entities.DebugSession, reason string) entities.DebugSession {
	session.Status = entities.DebugStatusBlocked
	session.Blocked = reason
	return session
}

func hypothesisPosition(session entities.DebugSession, hypothesis string) int {
	for position, candidate := range session.Hypotheses {
		if candidate.ID == hypothesis {
			return position
		}
	}
	return -1
}

// exhaust blocks a session that spent one of its budgets.
func exhaust(session entities.DebugSession, reason string) (entities.DebugSession, error) {
	session.Status = entities.DebugStatusBlocked
	session.Blocked = reason
	return session, domainerrors.New(domainerrors.DebugBudgetExhausted, reason)
}

// dollars writes an amount in millionths of a dollar with cents.
func dollars(micros int64) string {
	return fmt.Sprintf("$%d.%02d", micros/1000000, micros%1000000/10000)
}
