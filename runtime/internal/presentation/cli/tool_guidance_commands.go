package cli

import (
	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/responses"
	"github.com/spf13/cobra"
)

func init() { commandRegistrations = append(commandRegistrations, registerToolGuidanceCommands) }

func registerToolGuidanceCommands(root *cobra.Command, current *session) {
	group := current.group(root, "tool", "Route a need to the best capability of the project and recommend tools it lacks")
	group.AddCommand(&cobra.Command{
		Use: "route [need]", Short: "Which capability serves a need here, in the order of registries/tool-routing.xml, or the fallback", Args: cobra.MaximumNArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			need := ""
			if len(arguments) == 1 {
				need = arguments[0]
			}
			routes, err := current.container.ToolGuidance().Route.Execute(command.Context(), need)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.ToolRouteMapper{}.ToResponse(routes))
		},
	}, &cobra.Command{
		Use: "recommend", Short: "Tools for capabilities the project would use but cannot perform; nothing is installed", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			report, err := current.container.ToolGuidance().Recommend.Execute(command.Context())
			if err != nil {
				return err
			}
			return current.printer.Print(responses.ToolRecommendationMapper{}.ToResponse(report))
		},
	})
}
