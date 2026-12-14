package cli

import (
	"os"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/agent"
	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/responses"
	"github.com/spf13/cobra"
)

const agentHarnessEnvironment = "ASDD_HARNESS"

func init() { commandRegistrations = append(commandRegistrations, registerAgentCommands) }

func registerAgentCommands(root *cobra.Command, current *session) {
	commands := current.group(root, "agent", "See which agents exist and who should take a piece of work")
	commands.AddCommand(agentListCommand(current), agentRouteCommand(current))
}

func agentListCommand(current *session) *cobra.Command {
	return &cobra.Command{
		Use: "list", Short: "List the agents of the plugin registry merged with the ones of the project", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			registry, err := current.container.Agent().List.Execute(command.Context())
			if err != nil {
				return err
			}
			return current.printer.Print(responses.AgentMapper{}.ToList(registry))
		},
	}
}

func agentRouteCommand(current *session) *cobra.Command {
	input := agent.RouteAgentInput{}
	command := &cobra.Command{
		Use: "route [task]", Short: "Recommend who should take a task or a capability, and say why; nothing is started", Args: cobra.MaximumNArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			for _, argument := range arguments {
				input.Task = argument
			}
			if input.Harness == "" {
				input.Harness = os.Getenv(agentHarnessEnvironment)
			}
			decision, err := current.container.Agent().Route.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.RoutingMapper{}.ToResponse(decision))
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", "demand of the task, defaults to the active one")
	command.Flags().StringVar(&input.Task, flagTask, "", "task to place")
	command.Flags().StringVar(&input.Capability, "capability", "", "capability the work needs, defaults to task.execution for a task")
	command.Flags().StringVar(&input.Harness, "harness", "", "harness that will run the executor, defaults to ASDD_HARNESS")
	return command
}
