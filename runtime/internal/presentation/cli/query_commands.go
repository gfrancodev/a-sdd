package cli

import (
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/query"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/responses"
	"github.com/spf13/cobra"
)

const (
	queryFlagTag        = "tag"
	queryFlagParameter  = "param"
	queryFlagDemand     = "demand"
	queryFlagTask       = "task"
	queryFlagLimit      = "limit"
	queryFlagCollection = "collection"
	queryFlagExpression = "xpath"
)

// queryRunOptions are the flags of a query run.
type queryRunOptions struct {
	parameters []string
	demand     string
	task       string
	limit      int
	collection string
	expression string
}

func init() { commandRegistrations = append(commandRegistrations, registerQueryCommands) }

func registerQueryCommands(root *cobra.Command, current *session) {
	commands := current.group(root, "query", "Read exact fragments of the semantic base with registered or ad hoc queries")
	tag := ""
	list := &cobra.Command{
		Use: "list", Short: "List the registered queries with their parameters", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			queries, err := current.container.Query().List.Execute(command.Context(), query.ListQueriesInput{Tag: tag})
			if err != nil {
				return err
			}
			return current.printer.Print(responses.QueryListMapper{}.ToResponse(tag, queries))
		},
	}
	list.Flags().StringVar(&tag, queryFlagTag, "", "list only the queries that carry this tag")
	options := queryRunOptions{}
	run := &cobra.Command{
		Use:   "run [query]",
		Short: "Run a registered query, or an expression over one collection with --collection and --xpath",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			return queryRun(command, current, options, arguments)
		},
	}
	run.Flags().StringArrayVar(&options.parameters, queryFlagParameter, nil, "parameter of the query as name=value, repeatable")
	run.Flags().StringVar(&options.demand, queryFlagDemand, "", "demand a demand collection is read for, defaults to the active one")
	run.Flags().StringVar(&options.task, queryFlagTask, "", "task a task collection is read for")
	run.Flags().IntVar(&options.limit, queryFlagLimit, 0, "most items to return, never more than the limit of the query policy")
	run.Flags().StringVar(&options.collection, queryFlagCollection, "", "collection an ad hoc expression reads")
	run.Flags().StringVar(&options.expression, queryFlagExpression, "", "ad hoc XPath 3.1 expression, read only")
	commands.AddCommand(list, run)
}

// queryRun runs the registered query named, or the ad hoc expression when none is named.
func queryRun(command *cobra.Command, current *session, options queryRunOptions, arguments []string) error {
	parameters, err := pairs(options.parameters)
	if err != nil {
		return err
	}
	adHoc := options.collection != "" || options.expression != ""
	if adHoc == (len(arguments) == 1) {
		return domainerrors.New(domainerrors.ArgumentInvalid, "give the identifier of a registered query, or --collection with --xpath, not both")
	}
	if adHoc && (options.collection == "" || options.expression == "") {
		return domainerrors.New(domainerrors.ArgumentInvalid, "an ad hoc query needs --collection and --xpath")
	}
	if adHoc {
		result, err := current.container.Query().RunExpression.Execute(command.Context(), query.RunExpressionInput{Collection: options.collection, Expression: options.expression, Parameters: parameters, Demand: options.demand, Task: options.task, Limit: options.limit})
		if err != nil {
			return err
		}
		return current.printer.Print(responses.QueryResultMapper{}.ToResponse(result))
	}
	result, err := current.container.Query().Run.Execute(command.Context(), query.RunQueryInput{ID: arguments[0], Parameters: parameters, Demand: options.demand, Task: options.task, Limit: options.limit})
	if err != nil {
		return err
	}
	return current.printer.Print(responses.QueryResultMapper{}.ToResponse(result))
}
