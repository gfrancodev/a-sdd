package cli

import (
	"os"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/task"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/responses"
	"github.com/spf13/cobra"
)

const (
	ownerEnvironment = "ASDD_AGENT"
	defaultOwner     = "agent"
)

func registerTaskCommands(root *cobra.Command, current *session) {
	commands := current.group(root, "task", "Drive the tasks of a demand")
	selected := ""
	commands.PersistentFlags().StringVar(&selected, flagDemand, "", "demand to act on, defaults to the active one")
	commands.AddCommand(
		taskListCommand(current, &selected),
		taskNextCommand(current, &selected),
		taskStartCommand(current, &selected),
		taskVerifyCommand(current, &selected),
		taskCompleteCommand(current, &selected),
		taskBlockCommand(current, &selected),
		taskSkipCommand(current, &selected),
	)
}

func taskListCommand(current *session, selected *string) *cobra.Command {
	return &cobra.Command{
		Use: "list", Short: "List the tasks of the demand with their state", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			board, err := current.container.Task.List.Execute(command.Context(), *selected)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.TaskBoardMapper{}.ToResponse(board))
		},
	}
}

func taskNextCommand(current *session, selected *string) *cobra.Command {
	return &cobra.Command{
		Use: "next", Short: "Make ready the tasks whose dependencies are verified and list what can be worked on", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			board, err := current.container.Task.Prepare.Execute(command.Context(), *selected)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.TaskBoardMapper{}.ToResponse(board))
		},
	}
}

func taskStartCommand(current *session, selected *string) *cobra.Command {
	owner := ""
	command := &cobra.Command{
		Use: "start <task>", Short: "Reserve a task and move it toward implementation", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			outcome, err := current.container.Task.Start.Execute(command.Context(), task.StartTaskInput{Demand: *selected, Task: arguments[0], Owner: taskOwner(owner)})
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.TaskOutcomeMapper{}.ToResponse(outcome)); err != nil {
				return err
			}
			return refusal(len(outcome.Refusals()) > 0, domainerrors.GateFailed, gatesRefused)
		},
	}
	command.Flags().StringVar(&owner, "owner", "", "who works on the task, defaults to ASDD_AGENT")
	return command
}

func taskVerifyCommand(current *session, selected *string) *cobra.Command {
	return &cobra.Command{
		Use: "verify <task>", Short: "Run the controls of a task and let the verification gate decide", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			outcome, err := current.container.Task.Verify.Execute(command.Context(), task.VerifyTaskInput{Demand: *selected, Task: arguments[0]})
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.TaskOutcomeMapper{}.ToResponse(outcome)); err != nil {
				return err
			}
			return refusal(outcome.State != policies.TaskVerified, domainerrors.GateFailed, "the task is not verified on the current revision")
		},
	}
}

func taskCompleteCommand(current *session, selected *string) *cobra.Command {
	return &cobra.Command{
		Use: "complete <task>", Short: "Close a verified task", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			outcome, err := current.container.Task.Complete.Execute(command.Context(), task.CompleteTaskInput{Demand: *selected, Task: arguments[0]})
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.TaskOutcomeMapper{}.ToResponse(outcome)); err != nil {
				return err
			}
			return refusal(outcome.State != policies.TaskCompleted, domainerrors.GateFailed, gatesRefused)
		},
	}
}

func taskBlockCommand(current *session, selected *string) *cobra.Command {
	reason := ""
	command := &cobra.Command{
		Use: "block <task>", Short: "Park a task with the reason it cannot continue", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			outcome, err := current.container.Task.Block.Execute(command.Context(), task.BlockTaskInput{Demand: *selected, Task: arguments[0], Reason: reason})
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.TaskOutcomeMapper{}.ToResponse(outcome)); err != nil {
				return err
			}
			return refusal(len(outcome.Refusals()) > 0, domainerrors.GateFailed, gatesRefused)
		},
	}
	command.Flags().StringVar(&reason, "reason", "", "what is missing and who can provide it")
	return command
}

func taskSkipCommand(current *session, selected *string) *cobra.Command {
	input := task.SkipTaskInput{}
	command := &cobra.Command{
		Use: "skip <task>", Short: "Skip a task; only the owner can authorize it", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			input.Demand, input.Task = *selected, arguments[0]
			outcome, err := current.container.Task.Skip.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.TaskOutcomeMapper{}.ToResponse(outcome)); err != nil {
				return err
			}
			return refusal(outcome.State != policies.TaskSkipped, domainerrors.GateFailed, gatesRefused)
		},
	}
	command.Flags().StringVar(&input.Authority, flagAuthority, services.ActorAgent, "who authorizes: only user is accepted")
	command.Flags().StringVar(&input.Reason, "reason", "skipped by the owner", "why the task is skipped")
	return command
}

func taskOwner(named string) string {
	for _, candidate := range []string{named, os.Getenv(ownerEnvironment)} {
		if candidate != "" {
			return candidate
		}
	}
	return defaultOwner
}
