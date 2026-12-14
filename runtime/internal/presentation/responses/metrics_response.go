package responses

import (
	"fmt"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/metrics"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const metricsMicrosPerDollar = 1_000_000

// MetricsPhaseResponse is the time a demand spent in one state.
type MetricsPhaseResponse struct {
	State   string `json:"state"`
	Seconds int64  `json:"seconds"`
	Visits  int    `json:"visits"`
}

// MetricsTasksResponse summarizes the tasks of a demand.
type MetricsTasksResponse struct {
	Total             int `json:"total"`
	Done              int `json:"done"`
	Verified          int `json:"verified"`
	FirstPassVerified int `json:"first_pass_verified"`
	Reworks           int `json:"reworks"`
	Failed            int `json:"failed"`
	Blocked           int `json:"blocked"`
}

// MetricsEvidenceResponse summarizes the evidence of a demand.
type MetricsEvidenceResponse struct {
	Passed         int   `json:"passed"`
	Failed         int   `json:"failed"`
	NotVerified    int   `json:"not_verified"`
	CommandSeconds int64 `json:"command_seconds"`
}

// MetricsBudgetResponse compares what was spent with the budget.
type MetricsBudgetResponse struct {
	Enforced bool    `json:"enforced"`
	LimitUSD float64 `json:"limit_usd"`
	SpentUSD float64 `json:"spent_usd"`
	Percent  int     `json:"percent"`
	State    string  `json:"state"`
}

// MetricsResponse is what the runtime measured about one demand.
type MetricsResponse struct {
	Demand        string                  `json:"demand"`
	State         string                  `json:"state"`
	Phases        []MetricsPhaseResponse  `json:"phases"`
	Tasks         MetricsTasksResponse    `json:"tasks"`
	Evidence      MetricsEvidenceResponse `json:"evidence"`
	Interventions int                     `json:"human_interventions"`
	Blocks        int                     `json:"blocks"`
	InputTokens   int64                   `json:"input_tokens"`
	OutputTokens  int64                   `json:"output_tokens"`
	Budget        MetricsBudgetResponse   `json:"budget"`
	Blocked       bool                    `json:"blocked_by_budget"`
}

// Lines renders the metrics as text.
func (r MetricsResponse) Lines() []string {
	lines := []string{fmt.Sprintf("%s [%s]", r.Demand, r.State)}
	for _, phase := range r.Phases {
		lines = append(lines, fmt.Sprintf("  phase %-14s %6ds  visits=%d", phase.State, phase.Seconds, phase.Visits))
	}
	lines = append(lines,
		fmt.Sprintf("  tasks: %d total, %d done, %d verified, %d verified at the first attempt, %d reworks, %d failed, %d blocked", r.Tasks.Total, r.Tasks.Done, r.Tasks.Verified, r.Tasks.FirstPassVerified, r.Tasks.Reworks, r.Tasks.Failed, r.Tasks.Blocked),
		fmt.Sprintf("  evidence: %d passed, %d failed, %d not verified, %ds running commands", r.Evidence.Passed, r.Evidence.Failed, r.Evidence.NotVerified, r.Evidence.CommandSeconds),
		fmt.Sprintf("  human interventions: %d  blocks: %d", r.Interventions, r.Blocks),
		fmt.Sprintf("  usage: %d input tokens, %d output tokens", r.InputTokens, r.OutputTokens),
		fmt.Sprintf("  budget: %s, %.4f of %.2f USD (%d%%), enforced=%t", r.Budget.State, r.Budget.SpentUSD, r.Budget.LimitUSD, r.Budget.Percent, r.Budget.Enforced),
	)
	if r.Blocked {
		lines = append(lines, "  the runtime blocked the demand: the budget is exhausted")
	}
	return lines
}

// MetricsListResponse is the metrics of several demands.
type MetricsListResponse struct {
	Demands []MetricsResponse `json:"demands"`
}

// Lines renders the list as text.
func (r MetricsListResponse) Lines() []string {
	lines := []string{}
	for _, demand := range r.Demands {
		lines = append(lines, demand.Lines()...)
	}
	return lines
}

// MetricsMapper builds the output contract of metrics.
type MetricsMapper struct{}

// ToResponse maps the metrics of one demand.
func (MetricsMapper) ToResponse(measured entities.DemandMetrics) MetricsResponse {
	response := MetricsResponse{
		Demand: measured.Demand, State: measured.State, Phases: make([]MetricsPhaseResponse, 0, len(measured.Phases)),
		Tasks:         MetricsTasksResponse{Total: measured.Tasks.Total, Done: measured.Tasks.Done, Verified: measured.Tasks.Verified, FirstPassVerified: measured.Tasks.FirstPassVerified, Reworks: measured.Tasks.Reworks, Failed: measured.Tasks.Failed, Blocked: measured.Tasks.Blocked},
		Evidence:      MetricsEvidenceResponse{Passed: measured.Evidence.Passed, Failed: measured.Evidence.Failed, NotVerified: measured.Evidence.NotVerified, CommandSeconds: measured.Evidence.CommandSeconds},
		Interventions: measured.Interventions, Blocks: measured.Blocks, InputTokens: measured.InputTokens, OutputTokens: measured.OutputTokens,
		Budget: MetricsBudgetResponse{Enforced: measured.Budget.Enforced, LimitUSD: float64(measured.Budget.LimitMicros) / metricsMicrosPerDollar, SpentUSD: float64(measured.Budget.SpentMicros) / metricsMicrosPerDollar, Percent: measured.Budget.Percent, State: measured.Budget.State},
	}
	for _, phase := range measured.Phases {
		response.Phases = append(response.Phases, MetricsPhaseResponse{State: phase.State, Seconds: phase.Seconds, Visits: phase.Visits})
	}
	return response
}

// ToList maps the metrics of several demands.
func (m MetricsMapper) ToList(measured []entities.DemandMetrics) MetricsListResponse {
	list := MetricsListResponse{Demands: make([]MetricsResponse, 0, len(measured))}
	for _, demand := range measured {
		list.Demands = append(list.Demands, m.ToResponse(demand))
	}
	return list
}

// ToUsage maps the outcome of a usage report.
func (m MetricsMapper) ToUsage(outcome metrics.UsageOutcome) MetricsResponse {
	response := m.ToResponse(outcome.Metrics)
	response.Blocked = outcome.Blocked
	return response
}
