package composition

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/metrics"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/xmlstore"
)

const (
	metricsBudgetProbe     = "budget-available"
	metricsBudgetAvailable = "the budget of the demand is not exhausted"
	metricsBudgetExhausted = "the enforced budget of the demand is exhausted; the owner raises cost.budget.per-demand-usd"
)

func init() { controlExtensions = append(controlExtensions, extendMetricsControls) }

// extendMetricsControls registers the probe that keeps a demand blocked for cost from resuming.
func extendMetricsControls(c *Container) {
	meter := metrics.NewMeter(c.Kernel.Store, c.Kernel.Governance, c.Kernel.Tasks, c.Kernel.Clock)
	c.Kernel.Probes[metricsBudgetProbe] = func(ctx context.Context, input interfaces.ProbeInput) (bool, string, error) {
		measured, err := meter.Measure(ctx, input.Demand, "")
		if err != nil {
			return false, "", err
		}
		if measured.Budget.Enforced && measured.Budget.State == entities.BudgetExhausted {
			return false, metricsBudgetExhausted, nil
		}
		return true, metricsBudgetAvailable, nil
	}
}

// MetricsUseCases are the use cases of the metrics context.
type MetricsUseCases struct {
	Show   *metrics.ShowMetricsUseCase
	Record *metrics.RecordUsageUseCase
	Tools  *metrics.ShowToolPerformanceUseCase
}

// Metrics builds the use cases of the metrics context.
func (c *Container) Metrics() MetricsUseCases {
	k := c.Kernel
	meter := metrics.NewMeter(k.Store, k.Governance, k.Tasks, k.Clock)
	return MetricsUseCases{
		Show:   metrics.NewShowMetricsUseCase(k.Documents, k.Flow, meter),
		Record: metrics.NewRecordUsageUseCase(k.Store, k.Governance, k.Flow, meter, k.Clock),
		Tools:  metrics.NewShowToolPerformanceUseCase(k.Documents, k.Store, xmlstore.NewDebugSessionRepository(c.Project, c.Engine, c.SchemaCatalog)),
	}
}
