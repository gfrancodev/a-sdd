package cli

import (
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/network"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/responses"
	"github.com/spf13/cobra"
)

func init() { commandRegistrations = append(commandRegistrations, registerNetworkCommands) }

func registerNetworkCommands(root *cobra.Command, current *session) {
	group := current.group(root, "har", "Import, analyze, compare and replay HTTP Archive captures, sanitized on import")
	group.AddCommand(harImportCommand(current), harListCommand(current), harSummaryCommand(current), harAnomaliesCommand(current),
		harQueryCommand(current), harRequestCommand(current), harWaterfallCommand(current), harCompareCommand(current),
		harReportCommand(current), harReplayCommand(current), harRemoveCommand(current))
}

func harImportCommand(current *session) *cobra.Command {
	input := network.ImportCaptureInput{}
	command := &cobra.Command{
		Use: "import FILE", Short: "Sanitize a HAR file and keep only the sanitized capture in .sdd/local/har", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			input.Path = arguments[0]
			imported, err := current.container.Network().Import.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.NetworkImportMapper{}.ToResponse(imported.Record, imported.Expired))
		},
	}
	command.Flags().StringVar(&input.Label, "label", "", "a short name for the scenario the capture shows")
	command.Flags().StringVar(&input.Demand, "demand", "", "the demand the capture belongs to")
	return command
}

func harListCommand(current *session) *cobra.Command {
	return &cobra.Command{
		Use: "list", Short: "List the stored captures", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			records, err := current.container.Network().List.Execute(command.Context())
			if err != nil {
				return err
			}
			return current.printer.Print(responses.NetworkCaptureListMapper{}.ToResponse(records))
		},
	}
}

func harSummaryCommand(current *session) *cobra.Command {
	return &cobra.Command{
		Use: "summary ID", Short: "Overview of a capture: counts, slowest requests, anomalies and correlation identifiers", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			analysis, err := current.container.Network().Analyze.Execute(command.Context(), arguments[0])
			if err != nil {
				return err
			}
			return current.printer.Print(responses.NetworkSummaryMapper{}.ToResponse(analysis.Summary))
		},
	}
}

func harAnomaliesCommand(current *session) *cobra.Command {
	return &cobra.Command{
		Use: "anomalies ID", Short: "The anomalies the rules of protocol/debugging/har-anomalies.xml find in a capture", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			analysis, err := current.container.Network().Analyze.Execute(command.Context(), arguments[0])
			if err != nil {
				return err
			}
			return current.printer.Print(responses.NetworkAnomaliesMapper{}.ToResponse(analysis.Summary))
		},
	}
}

func harQueryCommand(current *session) *cobra.Command {
	input := network.QueryCaptureInput{}
	command := &cobra.Command{
		Use: "query ID", Short: "Requests of a capture that pass every filter given", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			input.ID = arguments[0]
			selection, err := current.container.Network().Query.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.NetworkSelectionMapper{}.ToResponse(selection.Record, selection.Origin, selection.Requests))
		},
	}
	flags := command.Flags()
	flags.StringVar(&input.Query.Method, "method", "", "only this HTTP method")
	flags.IntVar(&input.Query.StatusMinimum, "status-min", 0, "only statuses from this one")
	flags.IntVar(&input.Query.StatusMaximum, "status-max", 0, "only statuses up to this one")
	flags.StringVar(&input.Query.URLContains, "url-contains", "", "only addresses that contain this text")
	flags.Float64Var(&input.Query.MinimumDuration, "min-duration-ms", 0, "only requests that took at least this long")
	flags.StringVar(&input.Query.ResourceType, "type", "", "only this resource type: document, script, stylesheet, image, font, fetch, xhr or other")
	flags.BoolVar(&input.Query.FailedOnly, "failed", false, "only requests that never got a response")
	flags.IntVar(&input.Query.Limit, "limit", 0, "how many requests to return; 0 returns 50, at most 500")
	return command
}

func harRequestCommand(current *session) *cobra.Command {
	return &cobra.Command{
		Use: "request ID REQUEST", Short: "One request of a capture with its sanitized headers, query, bodies and timings", Args: cobra.ExactArgs(2),
		RunE: func(command *cobra.Command, arguments []string) error {
			request, err := current.container.Network().Inspect.Execute(command.Context(), network.InspectRequestInput{ID: arguments[0], Request: arguments[1]})
			if err != nil {
				return err
			}
			return current.printer.Print(responses.NetworkRequestDetailMapper{}.ToResponse(request))
		},
	}
}

func harWaterfallCommand(current *session) *cobra.Command {
	return &cobra.Command{
		Use: "waterfall ID", Short: "Timeline of a capture, one bar per request", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			capture, record, err := current.container.Network().Show.Execute(command.Context(), arguments[0])
			if err != nil {
				return err
			}
			return current.printer.Print(responses.NetworkWaterfallMapper{}.ToResponse(record, capture, policies.CaptureDuration(capture)))
		},
	}
}

func harCompareCommand(current *session) *cobra.Command {
	return &cobra.Command{
		Use: "compare BEFORE AFTER", Short: "How a capture taken after a change differs from one taken before it", Args: cobra.ExactArgs(2),
		RunE: func(command *cobra.Command, arguments []string) error {
			comparison, err := current.container.Network().Compare.Execute(command.Context(), network.CompareCapturesInput{Before: arguments[0], After: arguments[1]})
			if err != nil {
				return err
			}
			return current.printer.Print(responses.NetworkComparisonMapper{}.ToResponse(comparison))
		},
	}
}

func harReportCommand(current *session) *cobra.Command {
	return &cobra.Command{
		Use: "report ID", Short: "Markdown report of a capture, safe to attach to a pull request", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			analysis, err := current.container.Network().Analyze.Execute(command.Context(), arguments[0])
			if err != nil {
				return err
			}
			return current.printer.Print(responses.NetworkReportMapper{}.ToResponse(analysis.Summary))
		},
	}
}

func harReplayCommand(current *session) *cobra.Command {
	pattern := ""
	command := &cobra.Command{
		Use: "replay ID", Short: "Playwright routeFromHAR snippet that serves a capture offline", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			_, record, err := current.container.Network().Show.Execute(command.Context(), arguments[0])
			if err != nil {
				return err
			}
			return current.printer.Print(responses.NetworkReplayMapper{}.ToResponse(record, pattern))
		},
	}
	command.Flags().StringVar(&pattern, "url-pattern", "", "glob of the addresses served from the capture; empty serves all")
	return command
}

func harRemoveCommand(current *session) *cobra.Command {
	return &cobra.Command{
		Use: "remove ID", Short: "Delete a capture from the local store", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			if err := current.container.Network().Remove.Execute(command.Context(), arguments[0]); err != nil {
				return err
			}
			return current.printer.Print(responses.NetworkRemovedMapper{}.ToResponse(arguments[0]))
		},
	}
}
