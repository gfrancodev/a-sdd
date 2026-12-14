// Package metrics measures demands from the history the runtime records and keeps the budget.
package metrics

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	// EventUsageRecorded is the lifecycle event that carries reported usage.
	EventUsageRecorded    = "usage.recorded"
	eventHistoryLimit     = 100000
	budgetEnforcedPolicy  = "cost.budget.enforced"
	budgetLimitPolicy     = "cost.budget.per-demand-usd"
	budgetWarningPolicy   = "cost.budget.warning-percent"
	budgetExhaustedPolicy = "cost.budget.on-exhausted"
	budgetActionBlock     = "checkpoint-and-block"
	policyEnabled         = "true"
	budgetBlockReason     = "the budget of the demand is exhausted; the owner raises cost.budget.per-demand-usd or closes the demand"
)

// Meter reads what a demand consumed and how it went. Both use cases share it.
type Meter struct {
	store      interfaces.StateStore
	governance *services.GovernanceService
	tasks      *services.TaskStateService
	clock      interfaces.Clock
	calculator policies.MetricsCalculator
}

// NewMeter creates the meter.
func NewMeter(store interfaces.StateStore, governance *services.GovernanceService, tasks *services.TaskStateService, clock interfaces.Clock) *Meter {
	return &Meter{store: store, governance: governance, tasks: tasks, clock: clock}
}

// Measure returns the metrics of a demand in a state.
func (m *Meter) Measure(ctx context.Context, demand string, state string) (entities.DemandMetrics, error) {
	measured := entities.DemandMetrics{Demand: demand, State: state}
	history, err := m.store.History(ctx, services.EntityDemand, "", demand)
	if err != nil {
		return entities.DemandMetrics{}, err
	}
	measured.Phases = m.calculator.Phases(history, services.TimeFormat, m.clock.Now())
	for _, change := range history {
		measured.Blocks += blocked(change)
	}
	if measured.Tasks, err = m.taskMetrics(ctx, demand); err != nil {
		return entities.DemandMetrics{}, err
	}
	records, err := m.store.Evidence(ctx, entities.EvidenceQuery{Demand: demand})
	if err != nil {
		return entities.DemandMetrics{}, err
	}
	measured.Evidence, measured.Interventions = m.calculator.Evidence(records)
	usage, err := m.Usage(ctx, demand)
	if err != nil {
		return entities.DemandMetrics{}, err
	}
	spent := int64(0)
	for _, record := range usage {
		measured.InputTokens += record.InputTokens
		measured.OutputTokens += record.OutputTokens
		spent += record.CostMicros
	}
	measured.Budget, err = m.budget(ctx, demand, spent)
	return measured, err
}

// Usage returns the usage reported for a demand, oldest first.
func (m *Meter) Usage(ctx context.Context, demand string) ([]entities.Usage, error) {
	events, err := m.store.Events(ctx, demand, eventHistoryLimit)
	if err != nil {
		return nil, err
	}
	usage := []entities.Usage{}
	for index := len(events) - 1; index >= 0; index-- {
		record := entities.Usage{}
		if events[index].Event != EventUsageRecorded || json.Unmarshal([]byte(events[index].Payload), &record) != nil {
			continue
		}
		usage = append(usage, record)
	}
	return usage, nil
}

func (m *Meter) taskMetrics(ctx context.Context, demand string) (entities.TaskMetrics, error) {
	_, states, err := m.tasks.Snapshot(ctx, demand)
	if err != nil {
		return entities.TaskMetrics{}, err
	}
	histories := map[string][]entities.StateChange{}
	for task := range states {
		history, err := m.store.History(ctx, services.EntityTask, demand, task)
		if err != nil {
			return entities.TaskMetrics{}, err
		}
		histories[task] = history
	}
	return m.calculator.Tasks(states, histories), nil
}

func (m *Meter) budget(ctx context.Context, demand string, spentMicros int64) (entities.BudgetStatus, error) {
	governance, err := m.governance.Effective(ctx, demand)
	if err != nil {
		return entities.BudgetStatus{}, err
	}
	limit, _ := governance.Value(budgetLimitPolicy)
	warning, _ := governance.Value(budgetWarningPolicy)
	limitDollars, _ := strconv.ParseInt(limit, 10, 64)
	warningPercent, _ := strconv.Atoi(warning)
	return m.calculator.Budget(spentMicros, limitDollars, warningPercent, governance.Is(budgetEnforcedPolicy, policyEnabled)), nil
}

func blocked(change entities.StateChange) int {
	if change.To == services.DemandBlocked {
		return 1
	}
	return 0
}

// ShowMetricsInput selects the demand to measure. All measures every demand of the project.
type ShowMetricsInput struct {
	Demand string
	All    bool
}

// ShowMetricsUseCase reports what the runtime measured.
type ShowMetricsUseCase struct {
	project interfaces.ProjectRepository
	flow    *services.DemandFlowService
	meter   *Meter
}

// NewShowMetricsUseCase creates the use case.
func NewShowMetricsUseCase(project interfaces.ProjectRepository, flow *services.DemandFlowService, meter *Meter) *ShowMetricsUseCase {
	return &ShowMetricsUseCase{project: project, flow: flow, meter: meter}
}

// Execute measures the selected demands.
func (u *ShowMetricsUseCase) Execute(ctx context.Context, input ShowMetricsInput) ([]entities.DemandMetrics, error) {
	demands, err := u.selectDemands(ctx, input)
	if err != nil {
		return nil, err
	}
	return u.measure(ctx, demands)
}

func (u *ShowMetricsUseCase) selectDemands(ctx context.Context, input ShowMetricsInput) ([]string, error) {
	if !input.All {
		demand, err := u.flow.Active(ctx, input.Demand)
		return []string{demand}, err
	}
	return u.project.Demands(ctx)
}

func (u *ShowMetricsUseCase) measure(ctx context.Context, demands []string) ([]entities.DemandMetrics, error) {
	measured := make([]entities.DemandMetrics, 0, len(demands))
	for _, demand := range demands {
		position, err := u.flow.Position(ctx, demand)
		if err != nil {
			return nil, err
		}
		metrics, err := u.meter.Measure(ctx, demand, position.State)
		if err != nil {
			return nil, err
		}
		measured = append(measured, metrics)
	}
	return measured, nil
}

// RecordUsageInput is what a piece of work consumed.
type RecordUsageInput struct {
	Demand       string
	Task         string
	Model        string
	InputTokens  int64
	OutputTokens int64
	CostMicros   int64
}

// UsageOutcome is the budget after a usage report and what the runtime did about it.
type UsageOutcome struct {
	Metrics entities.DemandMetrics
	Blocked bool
}

// RecordUsageUseCase records reported usage and enforces the budget of the demand.
type RecordUsageUseCase struct {
	store      interfaces.StateStore
	governance *services.GovernanceService
	flow       *services.DemandFlowService
	meter      *Meter
	clock      interfaces.Clock
}

// NewRecordUsageUseCase creates the use case.
func NewRecordUsageUseCase(store interfaces.StateStore, governance *services.GovernanceService, flow *services.DemandFlowService, meter *Meter, clock interfaces.Clock) *RecordUsageUseCase {
	return &RecordUsageUseCase{store: store, governance: governance, flow: flow, meter: meter, clock: clock}
}

// Execute records the usage, measures the demand and blocks it when the budget is exhausted
// and governance says so.
func (u *RecordUsageUseCase) Execute(ctx context.Context, input RecordUsageInput) (UsageOutcome, error) {
	position, err := u.locate(ctx, input)
	if err != nil {
		return UsageOutcome{}, err
	}
	if err := u.record(ctx, position, input); err != nil {
		return UsageOutcome{}, err
	}
	measured, err := u.meter.Measure(ctx, position.Demand.ID, position.State)
	if err != nil {
		return UsageOutcome{}, err
	}
	return u.enforce(ctx, position, measured)
}

func (u *RecordUsageUseCase) locate(ctx context.Context, input RecordUsageInput) (services.DemandPosition, error) {
	if input.InputTokens < 0 || input.OutputTokens < 0 || input.CostMicros < 0 {
		return services.DemandPosition{}, domainerrors.New(domainerrors.ArgumentInvalid, "usage is never negative")
	}
	demand, err := u.flow.Active(ctx, input.Demand)
	if err != nil {
		return services.DemandPosition{}, err
	}
	return u.flow.Position(ctx, demand)
}

func (u *RecordUsageUseCase) record(ctx context.Context, position services.DemandPosition, input RecordUsageInput) error {
	at := u.clock.Now().Format(services.TimeFormat)
	payload, err := json.Marshal(entities.Usage{Demand: position.Demand.ID, Task: input.Task, Model: input.Model, InputTokens: input.InputTokens, OutputTokens: input.OutputTokens, CostMicros: input.CostMicros, At: at})
	if err != nil {
		return domainerrors.Wrap(domainerrors.ArgumentInvalid, err, "the usage cannot be recorded")
	}
	return u.store.RecordEvent(ctx, entities.EventRecord{Event: EventUsageRecorded, Demand: position.Demand.ID, Task: input.Task, Payload: string(payload), At: at})
}

func (u *RecordUsageUseCase) enforce(ctx context.Context, position services.DemandPosition, measured entities.DemandMetrics) (UsageOutcome, error) {
	outcome := UsageOutcome{Metrics: measured}
	governance, err := u.governance.Effective(ctx, position.Demand.ID)
	if err != nil {
		return UsageOutcome{}, err
	}
	stop := measured.Budget.Enforced && measured.Budget.State == entities.BudgetExhausted && governance.Is(budgetExhaustedPolicy, budgetActionBlock)
	if !stop || position.State == services.DemandBlocked || position.State == services.DemandClosed || position.State == services.DemandCancelled {
		return outcome, nil
	}
	moved, err := u.flow.Block(ctx, position, budgetBlockReason, services.ActorRuntime)
	if err != nil {
		return UsageOutcome{}, err
	}
	outcome.Blocked = moved.Moved
	outcome.Metrics.State = moved.To
	return outcome, nil
}
