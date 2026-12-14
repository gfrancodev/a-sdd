package entities

// CapabilityPerformance is how one capability behaved in the runs the evidence register holds.
type CapabilityPerformance struct {
	Capability       string
	Runs             int
	Passed           int
	Failed           int
	RepeatedFailures int
	SuccessRate      float64
	FailureRate      float64
	AverageMS        int64
}

// DebuggingPerformance is how the debug sessions went: how many closed verified and how long the
// cause and the correction took. Averages are in seconds over the sessions that reached the step.
type DebuggingPerformance struct {
	Sessions                   int
	Verified                   int
	Blocked                    int
	Open                       int
	Hypotheses                 int
	ResolutionRate             float64
	RootCauseSamples           int
	AverageSecondsToRootCause  int64
	ResolutionSamples          int
	AverageSecondsToResolution int64
}

// ToolPerformance is what the runtime measured for a demand, or for the project when Demand is empty.
// It informs the agent; routing never reorders by it.
type ToolPerformance struct {
	Demand       string
	Capabilities []CapabilityPerformance
	Debugging    DebuggingPerformance
}
