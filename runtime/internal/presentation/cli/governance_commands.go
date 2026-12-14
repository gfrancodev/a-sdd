package cli

import (
	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/governance"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/responses"
	"github.com/spf13/cobra"
)

func registerGovernanceCommands(root *cobra.Command, current *session) {
	governanceCommand := current.group(root, "governance", "Read and change the governance of the project")
	selected := ""
	governanceCommand.PersistentFlags().StringVar(&selected, flagDemand, "", "read or change the governance of one demand")
	input := governance.SetPolicyInput{}
	set := &cobra.Command{
		Use: "set <policy> <value>", Short: "Record the value of a policy; a protected policy needs the owner", Args: cobra.ExactArgs(2),
		RunE: func(command *cobra.Command, arguments []string) error {
			input.Policy, input.Value, input.Demand = arguments[0], arguments[1], selected
			effective, err := current.container.Governance.Set.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			shown, err := current.container.Governance.Show.Execute(command.Context(), governance.ShowGovernanceInput{Demand: selected, Policy: arguments[0]})
			if err != nil {
				return err
			}
			shown.Conflicts = effective.Conflicts
			return current.printer.Print(responses.GovernanceMapper{}.ToResponse(shown))
		},
	}
	set.Flags().StringVar(&input.Authority, flagAuthority, services.ActorAgent, "who decided: agent or user")
	set.Flags().StringVar(&input.Status, "status", "", "detected, inferred, confirmed or delegated; defaults from the authority")
	set.Flags().StringVar(&input.Decision, "decision", "", "decision record that explains the value")
	governanceCommand.AddCommand(set, &cobra.Command{
		Use: "show [policy]", Short: "Show the effective governance or one policy", Args: cobra.MaximumNArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			policy := append(arguments, "")[0]
			effective, err := current.container.Governance.Show.Execute(command.Context(), governance.ShowGovernanceInput{Demand: selected, Policy: policy})
			if err != nil {
				return err
			}
			return current.printer.Print(responses.GovernanceMapper{}.ToResponse(effective))
		},
	}, &cobra.Command{
		Use: "compile", Short: "Compile the layers into the effective governance", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			effective, err := current.container.Governance.Compile.Execute(command.Context())
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.GovernanceMapper{}.ToResponse(effective)); err != nil {
				return err
			}
			return refusal(!effective.Valid(), domainerrors.GovernanceInvalid, "a layer holds a value governance does not accept")
		},
	})
	root.AddCommand(&cobra.Command{
		Use: "status", Short: "Orient the session: project, governance, active demand and next step", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			orientation, err := current.container.Orient.Execute(command.Context())
			if err != nil {
				return err
			}
			return current.printer.Print(responses.StatusMapper{}.ToResponse(orientation))
		},
	})
}
