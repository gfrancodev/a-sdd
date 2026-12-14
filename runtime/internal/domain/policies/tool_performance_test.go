package policies

import (
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

func TestCapabilitiesAreMeasuredFromTheirRuns(t *testing.T) {
	records := []entities.Evidence{
		{Capability: "test.unit", Status: entities.OutcomeFailed, Revision: "a1", StartedAt: "2026-01-10T09:00:00Z", DurationMS: 400},
		{Capability: "test.unit", Status: entities.OutcomeFailed, Revision: "a1", StartedAt: "2026-01-10T09:01:00Z", DurationMS: 600},
		{Capability: "test.unit", Status: entities.OutcomePassed, Revision: "b2", StartedAt: "2026-01-10T09:05:00Z", DurationMS: 500},
		{Capability: "test.unit", Status: entities.OutcomeFailed, Revision: "c3", StartedAt: "2026-01-10T09:09:00Z", DurationMS: 500},
		{Capability: "build", Status: entities.OutcomePassed, Revision: "a1", StartedAt: "2026-01-10T08:59:00Z", DurationMS: 1500},
		{Type: entities.EvidenceAttestation, Status: entities.OutcomePassed, StartedAt: "2026-01-10T09:10:00Z"},
	}
	measured := ToolPerformanceRules{}.Capabilities(records)
	if len(measured) != 2 || measured[0].Capability != "build" || measured[1].Capability != "test.unit" {
		t.Fatalf("capabilities = %+v", measured)
	}
	unit := measured[1]
	if unit.Runs != 4 || unit.Passed != 1 || unit.Failed != 3 || unit.SuccessRate != 25 || unit.FailureRate != 75 || unit.AverageMS != 500 {
		t.Fatalf("test.unit = %+v", unit)
	}
	if unit.RepeatedFailures != 1 {
		t.Fatalf("only the second failure on revision a1 repeats the first; got %d", unit.RepeatedFailures)
	}
	if measured[0].SuccessRate != 100 || measured[0].AverageMS != 1500 {
		t.Fatalf("build = %+v", measured[0])
	}
}

func TestDebuggingIsMeasuredFromTheSessions(t *testing.T) {
	sessions := []entities.DebugSession{
		{Status: entities.DebugStatusVerified, CreatedAt: "2026-01-10T09:00:00Z", Hypotheses: make([]entities.DebugHypothesis, 2),
			RootCause: &entities.DebugRootCause{At: "2026-01-10T09:10:00Z"}, Resolution: &entities.DebugResolution{At: "2026-01-10T09:30:00Z"}},
		{Status: entities.DebugStatusVerified, CreatedAt: "2026-01-10T10:00:00Z", Hypotheses: make([]entities.DebugHypothesis, 1),
			RootCause: &entities.DebugRootCause{At: "2026-01-10T10:20:00Z"}, Resolution: &entities.DebugResolution{At: "2026-01-10T10:50:00Z"}},
		{Status: entities.DebugStatusBlocked, CreatedAt: "2026-01-10T11:00:00Z", Hypotheses: make([]entities.DebugHypothesis, 5)},
		{Status: entities.DebugStatusDiagnosed, CreatedAt: "2026-01-10T12:00:00Z", RootCause: &entities.DebugRootCause{}},
	}
	measured := ToolPerformanceRules{}.Debugging(sessions)
	if measured.Sessions != 4 || measured.Verified != 2 || measured.Blocked != 1 || measured.Open != 1 || measured.Hypotheses != 8 {
		t.Fatalf("counts = %+v", measured)
	}
	if measured.ResolutionRate != 66.7 {
		t.Fatalf("resolution rate = %v, want 66.7 (two verified of three closed)", measured.ResolutionRate)
	}
	if measured.RootCauseSamples != 2 || measured.AverageSecondsToRootCause != 900 {
		t.Fatalf("root cause = %d samples, %d seconds; a cause without its time is not a sample", measured.RootCauseSamples, measured.AverageSecondsToRootCause)
	}
	if measured.ResolutionSamples != 2 || measured.AverageSecondsToResolution != 2400 {
		t.Fatalf("resolution = %d samples, %d seconds", measured.ResolutionSamples, measured.AverageSecondsToResolution)
	}
}

func TestNothingMeasuredIsZeroNotAnError(t *testing.T) {
	if measured := (ToolPerformanceRules{}).Capabilities(nil); len(measured) != 0 {
		t.Fatalf("capabilities = %+v", measured)
	}
	if measured := (ToolPerformanceRules{}).Debugging(nil); measured.ResolutionRate != 0 || measured.AverageSecondsToRootCause != 0 {
		t.Fatalf("debugging = %+v", measured)
	}
}
