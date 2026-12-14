package cli

import (
	"math"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/metrics"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/responses"
	"github.com/spf13/cobra"
)

const metricsMicrosPerDollar = 1_000_000

func init() { commandRegistrations = append(commandRegistrations, registerMetricsCommands) }

func registerMetricsCommands(root *cobra.Command, current *session) {
	commands := current.group(root, "metrics", "Measure demands and keep their budget")
	commands.AddCommand(metricsShowCommand(current), metricsRecordCommand(current), metricsToolsCommand(current))
}

func metricsShowCommand(current *session) *cobra.Command {
	input := metrics.ShowMetricsInput{}
	command := &cobra.Command{
		Use: "show", Short: "Time per phase, rework, evidence, human interventions, usage and budget of a demand", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			measured, err := current.container.Metrics().Show.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.MetricsMapper{}.ToList(measured))
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", "demand to measure, defaults to the active one")
	command.Flags().BoolVar(&input.All, "all", false, "measure every demand of the project")
	return command
}

func metricsRecordCommand(current *session) *cobra.Command {
	input := metrics.RecordUsageInput{}
	cost := 0.0
	command := &cobra.Command{
		Use: "record", Short: "Report tokens and cost consumed; the runtime compares them with the budget", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			input.CostMicros = int64(math.Round(cost * metricsMicrosPerDollar))
			outcome, err := current.container.Metrics().Record.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.MetricsMapper{}.ToUsage(outcome)); err != nil {
				return err
			}
			return refusal(outcome.Blocked, domainerrors.BudgetExhausted, outcome.Metrics.Demand)
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", "demand that consumed, defaults to the active one")
	command.Flags().StringVar(&input.Task, flagTask, "", "task that consumed")
	command.Flags().StringVar(&input.Model, "model", "", "model that did the work")
	command.Flags().Int64Var(&input.InputTokens, "input-tokens", 0, "input tokens consumed")
	command.Flags().Int64Var(&input.OutputTokens, "output-tokens", 0, "output tokens produced")
	command.Flags().Float64Var(&cost, "cost-usd", 0, "cost in dollars")
	return command
}

func metricsToolsCommand(current *session) *cobra.Command {
	input := metrics.ShowToolPerformanceInput{}
	command := &cobra.Command{
		Use: "tools", Short: "Success, failure, latency and repeated failures of each capability, and how debugging went", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			measured, err := current.container.Metrics().Tools.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.ToolPerformanceMapper{}.ToResponse(measured))
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", "demand to measure; the whole project when empty")
	return command
}
