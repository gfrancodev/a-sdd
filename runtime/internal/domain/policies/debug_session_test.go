package policies

import (
	"strings"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

const testInstant = "2026-01-10T09:30:00Z"

func openSession() entities.DebugSession {
	return entities.DebugSession{ID: "DEBUG-001", Demand: "DEMAND-001", Strategy: "web-network", Status: entities.DebugStatusOpen}
}

// reproducedSession is an open session whose failure was reproduced, where hypotheses start.
func reproducedSession() entities.DebugSession {
	session := openSession()
	session.Reproduction = &entities.DebugReproduction{Status: entities.ReproductionConfirmed, Evidence: []string{"HAR-001"}}
	return session
}

func TestHypothesisWaitsForTheReproduction(t *testing.T) {
	rules := DebugSessionRules{}
	if _, _, err := rules.Propose(openSession(), "a guess before looking", 5); !domainerrors.Is(err, domainerrors.DebugOutOfOrder) {
		t.Fatalf("a hypothesis was accepted before any reproduction: %v", err)
	}
	reproduced, err := rules.Reproduce(openSession(), entities.ReproductionNotReproduced, nil, "tried twice on the current revision")
	if err != nil {
		t.Fatalf("recording that the failure did not reproduce: %v", err)
	}
	if _, id, err := rules.Propose(reproduced, "the failure depends on the data", 5); err != nil || id != "HYP-001" {
		t.Fatalf("proposal after a recorded reproduction = %q, %v", id, err)
	}
}

func TestBudgetBlocksTheSessionInsteadOfAnotherGuess(t *testing.T) {
	rules, session := DebugSessionRules{}, reproducedSession()
	for attempt := 0; attempt < 2; attempt++ {
		changed, _, err := rules.Propose(session, "a candidate", 2)
		if err != nil {
			t.Fatalf("proposal %d: %v", attempt+1, err)
		}
		session = changed
	}
	blocked, id, err := rules.Propose(session, "one more guess", 2)
	if !domainerrors.Is(err, domainerrors.DebugBudgetExhausted) || id != "" || blocked.Status != entities.DebugStatusBlocked || blocked.Blocked == "" {
		t.Fatalf("third proposal = %q %q %v", blocked.Status, id, err)
	}
	if err := rules.Open(blocked); !domainerrors.Is(err, domainerrors.DebugSessionClosed) {
		t.Fatalf("a blocked session still accepts changes: %v", err)
	}
}

func TestSessionFollowsTheProtocolOrder(t *testing.T) {
	rules := DebugSessionRules{}
	session, id, _ := rules.Propose(reproducedSession(), "the header is dropped", 5)
	refusals := []struct {
		name       string
		identifier domainerrors.Identifier
		err        error
	}{
		{"root cause before a confirmed hypothesis", domainerrors.DebugRootCauseUnconfirmed, second(rules.Diagnose(session, id, "cause", testInstant))},
		{"test without evidence", domainerrors.DebugEvidenceRequired, second(rules.Test(session, id, entities.HypothesisConfirmed, nil, ""))},
		{"test of an unknown hypothesis", domainerrors.DebugHypothesisNotFound, second(rules.Test(session, "HYP-009", entities.HypothesisConfirmed, []string{"EV-1"}, ""))},
		{"resolution before the root cause", domainerrors.DebugOutOfOrder, second(rules.Resolve(session, "fix", "TestFix", testInstant))},
		{"verification before the resolution", domainerrors.DebugOutOfOrder, second(rules.Verify(session, []string{"EV-1"}, testInstant))},
		{"confirmed reproduction without evidence", domainerrors.DebugEvidenceRequired, second(rules.Reproduce(session, entities.ReproductionConfirmed, nil, ""))},
	}
	for _, refusal := range refusals {
		if !domainerrors.Is(refusal.err, refusal.identifier) {
			t.Errorf("%s: got %v, want %s", refusal.name, refusal.err, refusal.identifier)
		}
	}
	session, _ = rules.Test(session, id, entities.HypothesisConfirmed, []string{"HAR-001"}, "")
	session, _ = rules.Diagnose(session, id, "the gateway drops the header", testInstant)
	if second(rules.Resolve(session, "fix", "", testInstant)) == nil {
		t.Error("a resolution without a regression test was accepted")
	}
	session, _ = rules.Resolve(session, "forward the header", "TestGatewayForwardsAuthorization", testInstant)
	session, err := rules.Verify(session, []string{"HAR-002"}, testInstant)
	if err != nil || session.Status != entities.DebugStatusVerified {
		t.Fatalf("verify = %q, %v", session.Status, err)
	}
	if session.RootCause.At != testInstant || session.Resolution.At != testInstant || session.VerifiedAt != testInstant {
		t.Fatalf("the steps lost their time: %q %q %q", session.RootCause.At, session.Resolution.At, session.VerifiedAt)
	}
}

func TestStrategyIsChosenBySignal(t *testing.T) {
	catalog := entities.DebugCatalog{Strategies: []entities.DebugStrategy{{ID: "compilation", Signals: []string{"compile-error"}}, {ID: "web-network", Signals: []string{"http-error"}}}}
	strategy, err := (DebugSessionRules{}).StrategyFor(catalog, "http-error")
	if err != nil || strategy.ID != "web-network" {
		t.Fatalf("strategy = %q, %v", strategy.ID, err)
	}
	if _, err := (DebugSessionRules{}).StrategyFor(catalog, "guess"); !domainerrors.Is(err, domainerrors.DebugSignalUnknown) {
		t.Fatalf("an unknown signal chose a strategy: %v", err)
	}
}

func second(_ entities.DebugSession, err error) error { return err }

func TestTimeAndCostBudgetsBlockTheSession(t *testing.T) {
	rules := DebugSessionRules{}
	limits := DebugAllowance{MaxMinutes: 120, MaxCostMicros: 5000000}
	cases := []struct {
		name      string
		allowance DebugAllowance
		blocked   bool
		reason    string
	}{
		{"within both budgets", DebugAllowance{MaxMinutes: limits.MaxMinutes, MaxCostMicros: limits.MaxCostMicros, SpentMinutes: 120, SpentCostMicros: 5000000}, false, ""},
		{"over the time budget", DebugAllowance{MaxMinutes: limits.MaxMinutes, MaxCostMicros: limits.MaxCostMicros, SpentMinutes: 121}, true, "open for 121 minutes, over the time budget of 120"},
		{"over the cost budget", DebugAllowance{MaxMinutes: limits.MaxMinutes, MaxCostMicros: limits.MaxCostMicros, SpentCostMicros: 5010000}, true, "$5.01 spent while open, over the cost budget of $5.00"},
	}
	for _, current := range cases {
		session, err := rules.Spend(reproducedSession(), current.allowance)
		if current.blocked != domainerrors.Is(err, domainerrors.DebugBudgetExhausted) {
			t.Fatalf("%s: got %v", current.name, err)
		}
		if current.blocked && (session.Status != entities.DebugStatusBlocked || !strings.HasPrefix(session.Blocked, current.reason)) {
			t.Fatalf("%s: status %s, reason %q", current.name, session.Status, session.Blocked)
		}
		if !current.blocked && session.Status != entities.DebugStatusOpen {
			t.Fatalf("%s: a session within its budgets was changed to %s", current.name, session.Status)
		}
	}
}
