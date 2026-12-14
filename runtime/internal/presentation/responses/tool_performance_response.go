package responses

import (
	"fmt"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// CapabilityPerformanceResponse is how one capability ran.
type CapabilityPerformanceResponse struct {
	Capability       string  `json:"capability"`
	Runs             int     `json:"runs"`
	Passed           int     `json:"passed"`
	Failed           int     `json:"failed"`
	RepeatedFailures int     `json:"repeated_failures"`
	SuccessRate      float64 `json:"success_rate"`
	FailureRate      float64 `json:"failure_rate"`
	AverageMS        int64   `json:"average_ms"`
}

// DebuggingPerformanceResponse is how the debug sessions went.
type DebuggingPerformanceResponse struct {
	Sessions                   int     `json:"sessions"`
	Verified                   int     `json:"verified"`
	Blocked                    int     `json:"blocked"`
	Open                       int     `json:"open"`
	Hypotheses                 int     `json:"hypotheses"`
	ResolutionRate             float64 `json:"resolution_rate"`
	RootCauseSamples           int     `json:"root_cause_samples"`
	AverageSecondsToRootCause  int64   `json:"average_seconds_to_root_cause"`
	ResolutionSamples          int     `json:"resolution_samples"`
	AverageSecondsToResolution int64   `json:"average_seconds_to_resolution"`
}

// ToolPerformanceResponse is what the runtime measured. Routing does not reorder by it.
type ToolPerformanceResponse struct {
	Demand       string                          `json:"demand,omitempty"`
	Capabilities []CapabilityPerformanceResponse `json:"capabilities"`
	Debugging    DebuggingPerformanceResponse    `json:"debugging"`
}

// Lines renders one row per capability and a summary of debugging.
func (r ToolPerformanceResponse) Lines() []string {
	scope := "project"
	if r.Demand != "" {
		scope = r.Demand
	}
	lines := []string{"tool performance of " + scope + " (measured from the records; routing does not reorder by it)"}
	for _, capability := range r.Capabilities {
		lines = append(lines, fmt.Sprintf("  %-28s runs %-4d success %5.1f%%  failure %5.1f%%  average %6d ms  repeated failures %d",
			capability.Capability, capability.Runs, capability.SuccessRate, capability.FailureRate, capability.AverageMS, capability.RepeatedFailures))
	}
	debugging := r.Debugging
	return append(lines,
		fmt.Sprintf("debugging: %d sessions, %d verified, %d blocked, %d open, %d hypotheses, resolution rate %.1f%%",
			debugging.Sessions, debugging.Verified, debugging.Blocked, debugging.Open, debugging.Hypotheses, debugging.ResolutionRate),
		fmt.Sprintf("  time to root cause %ds over %d sessions, time to resolution %ds over %d sessions",
			debugging.AverageSecondsToRootCause, debugging.RootCauseSamples, debugging.AverageSecondsToResolution, debugging.ResolutionSamples))
}

// ToolPerformanceMapper builds the response of the measures.
type ToolPerformanceMapper struct{}

// ToResponse maps the measures.
func (ToolPerformanceMapper) ToResponse(measured entities.ToolPerformance) ToolPerformanceResponse {
	response := ToolPerformanceResponse{Demand: measured.Demand, Capabilities: make([]CapabilityPerformanceResponse, 0, len(measured.Capabilities))}
	for _, capability := range measured.Capabilities {
		response.Capabilities = append(response.Capabilities, CapabilityPerformanceResponse(capability))
	}
	response.Debugging = DebuggingPerformanceResponse(measured.Debugging)
	return response
}
