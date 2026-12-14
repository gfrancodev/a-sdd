package policies

import (
	"math"
	"sort"
	"time"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// ToolPerformanceRules measures capabilities and debugging from what the runtime recorded. The
// measures are deterministic: the same records always give the same numbers.
type ToolPerformanceRules struct{}

// capabilityTally accumulates the runs of one capability in the order they started.
type capabilityTally struct {
	performance   entities.CapabilityPerformance
	totalMS       int64
	lastRevision  string
	lastWasFailed bool
}

// Capabilities measures each capability that ran. A repeated failure is a failure that follows a
// failure of the same capability on the same revision: the same thing run again without a change.
func (ToolPerformanceRules) Capabilities(records []entities.Evidence) []entities.CapabilityPerformance {
	ordered := append([]entities.Evidence{}, records...)
	sort.SliceStable(ordered, func(left int, right int) bool { return ordered[left].StartedAt < ordered[right].StartedAt })
	tallies := map[string]*capabilityTally{}
	for _, record := range ordered {
		if record.Capability == "" {
			continue
		}
		tally := tallyOf(tallies, record.Capability)
		countRun(tally, record)
	}
	measured := make([]entities.CapabilityPerformance, 0, len(tallies))
	for _, tally := range tallies {
		measured = append(measured, finishTally(tally))
	}
	sort.Slice(measured, func(left int, right int) bool { return measured[left].Capability < measured[right].Capability })
	return measured
}

func tallyOf(tallies map[string]*capabilityTally, capability string) *capabilityTally {
	tally, found := tallies[capability]
	if found {
		return tally
	}
	tally = &capabilityTally{performance: entities.CapabilityPerformance{Capability: capability}}
	tallies[capability] = tally
	return tally
}

func countRun(tally *capabilityTally, record entities.Evidence) {
	failed := record.Status == entities.OutcomeFailed
	tally.performance.Runs++
	tally.totalMS += record.DurationMS
	if record.Status == entities.OutcomePassed {
		tally.performance.Passed++
	}
	if failed {
		tally.performance.Failed++
	}
	if failed && tally.lastWasFailed && tally.lastRevision == record.Revision {
		tally.performance.RepeatedFailures++
	}
	tally.lastWasFailed, tally.lastRevision = failed, record.Revision
}

func finishTally(tally *capabilityTally) entities.CapabilityPerformance {
	performance := tally.performance
	performance.SuccessRate = ratePercent(performance.Passed, performance.Runs)
	performance.FailureRate = ratePercent(performance.Failed, performance.Runs)
	performance.AverageMS = tally.totalMS / int64(performance.Runs)
	return performance
}

// debugTally accumulates the durations of the sessions that reached a step.
type debugTally struct {
	rootCauseSeconds  int64
	resolutionSeconds int64
}

// Debugging measures the sessions: how many ended verified or blocked, how many hypotheses they
// needed and how long the root cause and the resolution took from the opening of the session.
func (ToolPerformanceRules) Debugging(sessions []entities.DebugSession) entities.DebuggingPerformance {
	measured := entities.DebuggingPerformance{Sessions: len(sessions)}
	tally := debugTally{}
	for _, session := range sessions {
		measured.Hypotheses += len(session.Hypotheses)
		countStatus(&measured, session.Status)
		measureSteps(&measured, &tally, session)
	}
	measured.ResolutionRate = ratePercent(measured.Verified, measured.Verified+measured.Blocked)
	measured.AverageSecondsToRootCause = averageSeconds(tally.rootCauseSeconds, measured.RootCauseSamples)
	measured.AverageSecondsToResolution = averageSeconds(tally.resolutionSeconds, measured.ResolutionSamples)
	return measured
}

func countStatus(measured *entities.DebuggingPerformance, status string) {
	if status == entities.DebugStatusVerified {
		measured.Verified++
		return
	}
	if status == entities.DebugStatusBlocked {
		measured.Blocked++
		return
	}
	measured.Open++
}

func measureSteps(measured *entities.DebuggingPerformance, tally *debugTally, session entities.DebugSession) {
	if session.RootCause != nil {
		seconds, known := elapsed(session.CreatedAt, session.RootCause.At)
		tally.rootCauseSeconds += seconds
		measured.RootCauseSamples += sampleOf(known)
	}
	if session.Resolution != nil {
		seconds, known := elapsed(session.CreatedAt, session.Resolution.At)
		tally.resolutionSeconds += seconds
		measured.ResolutionSamples += sampleOf(known)
	}
}

// elapsed is the time between two instants in seconds. A session written before the steps kept
// their time has no instant, and is not a sample.
func elapsed(from string, to string) (int64, bool) {
	start, startError := time.Parse(time.RFC3339, from)
	end, endError := time.Parse(time.RFC3339, to)
	if startError != nil || endError != nil || end.Before(start) {
		return 0, false
	}
	return int64(end.Sub(start).Seconds()), true
}

func sampleOf(known bool) int {
	if known {
		return 1
	}
	return 0
}

func ratePercent(part int, whole int) float64 {
	if whole == 0 {
		return 0
	}
	return math.Round(float64(part)*1000/float64(whole)) / 10
}

func averageSeconds(total int64, samples int) int64 {
	if samples == 0 {
		return 0
	}
	return total / int64(samples)
}
