package cli

import (
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/audit"
	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/responses"
	"github.com/spf13/cobra"
)

func init() { commandRegistrations = append(commandRegistrations, registerAuditCommand) }

func registerAuditCommand(root *cobra.Command, current *session) {
	input := audit.ShowAuditInput{}
	command := &cobra.Command{
		Use: "audit", Short: "Show what happened: state changes and lifecycle events, newest first", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			trail, err := current.container.Audit().Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.AuditMapper{}.ToResponse(trail))
		},
	}
	command.Flags().StringVar(&input.Demand, "demand", "", "keep only this demand and its tasks")
	command.Flags().IntVar(&input.Limit, "limit", 0, "how many changes and how many events to read; 0 reads 300")
	root.AddCommand(command)
}
