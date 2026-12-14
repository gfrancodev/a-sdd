package policies

import (
	"time"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	microsPerDollar       = 1_000_000
	percentBase           = 100
	transitionFailed      = "fail-verification"
	transitionPassed      = "pass-verification"
	authorityUser         = "user"
	millisecondsPerSecond = 1000
)

// MetricsCalculator derives measurements from the recorded history. It never estimates:
// what was not recorded is reported as zero.
type MetricsCalculator struct{}

// Phases returns the time a demand spent in each state, in the order the states were first entered.
func (MetricsCalculator) Phases(history []entities.StateChange, layout string, now time.Time) []entities.PhaseDuration {
	durations := []entities.PhaseDuration{}
	position := map[string]int{}
	for index, change := range history {
		entered, err := time.Parse(layout, change.At)
		if err != nil {
			continue
		}
		left := now
		if index+1 < len(history) {
			next, err := time.Parse(layout, history[index+1].At)
			if err == nil {
				left = next
			}
		}
		slot, known := position[change.To]
		if !known {
			slot = len(durations)
			position[change.To] = slot
			durations = append(durations, entities.PhaseDuration{State: change.To})
		}
		durations[slot].Seconds += int64(left.Sub(entered).Seconds())
		durations[slot].Visits++
	}
	return durations
}

// Tasks summarizes the tasks from their states and their histories.
func (MetricsCalculator) Tasks(states map[string]string, histories map[string][]entities.StateChange) entities.TaskMetrics {
	metrics := entities.TaskMetrics{Total: len(states)}
	for task, state := range states {
		metrics.Done += count(satisfiedDependencyStates[state])
		metrics.Failed += count(state == TaskFailed)
		metrics.Blocked += count(state == TaskBlocked)
		failures, passes := 0, 0
		for _, change := range histories[task] {
			failures += count(change.Transition == transitionFailed)
			passes += count(change.Transition == transitionPassed)
		}
		metrics.Reworks += failures
		metrics.Verified += count(passes > 0)
		metrics.FirstPassVerified += count(passes > 0 && failures == 0)
	}
	return metrics
}

// Evidence summarizes the evidence and counts what a person decided.
func (MetricsCalculator) Evidence(records []entities.Evidence) (entities.EvidenceMetrics, int) {
	metrics := entities.EvidenceMetrics{}
	interventions := 0
	milliseconds := int64(0)
	for _, record := range records {
		metrics.Passed += count(record.Status == entities.OutcomePassed)
		metrics.Failed += count(record.Status == entities.OutcomeFailed)
		metrics.NotVerified += count(record.Status == entities.OutcomeNotVerified)
		interventions += count(record.Authority == authorityUser)
		milliseconds += record.DurationMS
	}
	metrics.CommandSeconds = milliseconds / millisecondsPerSecond
	return metrics, interventions
}

// Budget compares the spent amount with the limit governance sets.
func (MetricsCalculator) Budget(spentMicros int64, limitDollars int64, warningPercent int, enforced bool) entities.BudgetStatus {
	status := entities.BudgetStatus{Enforced: enforced, LimitMicros: limitDollars * microsPerDollar, SpentMicros: spentMicros, State: entities.BudgetWithin}
	if status.LimitMicros <= 0 {
		return status
	}
	status.Percent = int(spentMicros * percentBase / status.LimitMicros)
	if status.Percent >= warningPercent {
		status.State = entities.BudgetWarning
	}
	if spentMicros >= status.LimitMicros {
		status.State = entities.BudgetExhausted
	}
	return status
}

func count(holds bool) int {
	if holds {
		return 1
	}
	return 0
}
