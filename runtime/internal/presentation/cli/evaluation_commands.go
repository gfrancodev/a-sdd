package cli

import (
	"fmt"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/evaluation"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/responses"
	"github.com/spf13/cobra"
)

func init() { commandRegistrations = append(commandRegistrations, registerEvaluationCommands) }

func registerEvaluationCommands(root *cobra.Command, current *session) {
	commands := current.group(root, "eval", "Play the behavior scenarios of the plugin")
	commands.AddCommand(evaluationListCommand(current), evaluationRunCommand(current))
}

func evaluationListCommand(current *session) *cobra.Command {
	return &cobra.Command{
		Use: "list", Short: "List the datasets, their scenarios and the harnesses they can be played with", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			catalog, err := current.container.Evaluation().List.Execute(command.Context())
			if err != nil {
				return err
			}
			return current.printer.Print(responses.EvalMapper{}.ToCatalog(catalog))
		},
	}
}

func evaluationRunCommand(current *session) *cobra.Command {
	input := evaluation.RunEvaluationInput{}
	command := &cobra.Command{
		Use: "run", Short: "Play scenarios on disposable copies of their fixtures and judge them", Args: cobra.NoArgs,
		Long: "Each scenario runs this binary and git on a copy of its fixture, isolated from the project and from the machine state. " +
			"A scenario that hands a prompt to an agent is skipped unless --harness names one of the matrix; playing it starts that harness and spends what it costs.",
		RunE: func(command *cobra.Command, _ []string) error {
			report, err := current.container.Evaluation().Run.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.EvalMapper{}.ToReport(report)); err != nil {
				return err
			}
			return refusal(!report.Passed(), domainerrors.EvalFailed, fmt.Sprintf("%d failed, %d regressions", report.Count("failed"), len(report.Regressions)))
		},
	}
	command.Flags().StringVar(&input.Dataset, "dataset", "", "play only this dataset")
	command.Flags().StringVar(&input.Scenario, "scenario", "", "play only this scenario")
	command.Flags().StringVar(&input.Harness, "harness", "", "harness of the matrix that receives the prompts")
	command.Flags().StringVar(&input.Model, "model", "", "model of the matrix, or a model name the harness knows")
	command.Flags().StringVar(&input.Baseline, "baseline", "", "report of an earlier run; a scenario that passed there and does not pass now fails the run")
	command.Flags().StringVar(&input.Report, "report", "", "file to write the report to")
	return command
}
