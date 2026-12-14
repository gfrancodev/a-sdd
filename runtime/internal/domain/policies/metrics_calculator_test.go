package policies

import (
	"testing"
	"time"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

func TestMetricsCalculatorPhasesAddsRevisitedStates(t *testing.T) {
	layout := time.RFC3339
	now := time.Date(2026, 12, 14, 12, 10, 0, 0, time.UTC)
	history := []entities.StateChange{
		{To: "execution", At: "2026-12-14T12:00:00Z"},
		{To: "blocked", At: "2026-12-14T12:02:00Z"},
		{To: "execution", At: "2026-12-14T12:05:00Z"},
		{To: "verification", At: "2026-12-14T12:09:00Z"},
	}

	phases := MetricsCalculator{}.Phases(history, layout, now)

	expected := []entities.PhaseDuration{{State: "execution", Seconds: 360, Visits: 2}, {State: "blocked", Seconds: 180, Visits: 1}, {State: "verification", Seconds: 60, Visits: 1}}
	if len(phases) != len(expected) {
		t.Fatalf("expected %d phases, got %d: %+v", len(expected), len(phases), phases)
	}
	for index, phase := range expected {
		if phases[index] != phase {
			t.Errorf("phase %d: expected %+v, got %+v", index, phase, phases[index])
		}
	}
}

func TestMetricsCalculatorPhasesIgnoresUnreadableTimes(t *testing.T) {
	history := []entities.StateChange{{To: "execution", At: "not a time"}}

	phases := MetricsCalculator{}.Phases(history, time.RFC3339, time.Now())

	if len(phases) != 0 {
		t.Fatalf("expected no phase for an unreadable time, got %+v", phases)
	}
}

func TestMetricsCalculatorTasksCountsReworkAndFirstPass(t *testing.T) {
	states := map[string]string{"TASK-001": TaskCompleted, "TASK-002": TaskVerified, "TASK-003": TaskFailed, "TASK-004": TaskBlocked, "TASK-005": TaskPending}
	histories := map[string][]entities.StateChange{
		"TASK-001": {{Transition: "pass-verification"}},
		"TASK-002": {{Transition: "fail-verification"}, {Transition: "fail-verification"}, {Transition: "pass-verification"}},
		"TASK-003": {{Transition: "fail-verification"}, {Transition: "fail-verification"}, {Transition: "fail-verification"}},
	}

	metrics := MetricsCalculator{}.Tasks(states, histories)

	expected := entities.TaskMetrics{Total: 5, Done: 2, Reworks: 5, FirstPassVerified: 1, Verified: 2, Failed: 1, Blocked: 1}
	if metrics != expected {
		t.Fatalf("expected %+v, got %+v", expected, metrics)
	}
}

func TestMetricsCalculatorEvidenceCountsOwnerDecisions(t *testing.T) {
	records := []entities.Evidence{
		{Status: entities.OutcomePassed, DurationMS: 1500},
		{Status: entities.OutcomeFailed, DurationMS: 700},
		{Status: entities.OutcomeNotVerified},
		{Status: entities.OutcomePassed, Authority: "user"},
		{Status: entities.OutcomePassed, Authority: "agent"},
	}

	metrics, interventions := MetricsCalculator{}.Evidence(records)

	expected := entities.EvidenceMetrics{Passed: 3, Failed: 1, NotVerified: 1, CommandSeconds: 2}
	if metrics != expected || interventions != 1 {
		t.Fatalf("expected %+v with 1 intervention, got %+v with %d", expected, metrics, interventions)
	}
}

func TestMetricsCalculatorBudget(t *testing.T) {
	cases := []struct {
		name    string
		spent   int64
		limit   int64
		warning int
		state   string
		percent int
	}{
		{name: "nothing spent", spent: 0, limit: 10, warning: 80, state: entities.BudgetWithin, percent: 0},
		{name: "below the warning", spent: 7_990_000, limit: 10, warning: 80, state: entities.BudgetWithin, percent: 79},
		{name: "at the warning", spent: 8_000_000, limit: 10, warning: 80, state: entities.BudgetWarning, percent: 80},
		{name: "exactly the limit", spent: 10_000_000, limit: 10, warning: 80, state: entities.BudgetExhausted, percent: 100},
		{name: "over the limit", spent: 15_000_000, limit: 10, warning: 80, state: entities.BudgetExhausted, percent: 150},
		{name: "no limit declared", spent: 15_000_000, limit: 0, warning: 80, state: entities.BudgetWithin, percent: 0},
	}
	for _, current := range cases {
		t.Run(current.name, func(t *testing.T) {
			status := MetricsCalculator{}.Budget(current.spent, current.limit, current.warning, true)
			if status.State != current.state || status.Percent != current.percent {
				t.Fatalf("expected %s at %d%%, got %s at %d%%", current.state, current.percent, status.State, status.Percent)
			}
		})
	}
}
