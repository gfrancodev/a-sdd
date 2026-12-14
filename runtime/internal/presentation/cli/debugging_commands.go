package cli

import (
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/debugging"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/responses"
	"github.com/spf13/cobra"
)

func init() { commandRegistrations = append(commandRegistrations, registerDebuggingCommands) }

func registerDebuggingCommands(root *cobra.Command, current *session) {
	group := current.group(root, "debug", "Hypothesis-driven debug sessions: reproduce, propose, test, diagnose, resolve and verify with evidence")
	demand := group.PersistentFlags().String("demand", "", "the demand of the session; the active demand when omitted")
	hypothesis := &cobra.Command{Use: "hypothesis", Short: "Propose and test the hypotheses of a session"}
	hypothesis.AddCommand(debugChangeCommand(current, demand, debugChangeSpecification{use: "add SESSION", short: "Propose one hypothesis; the budget of governance blocks the session when it runs out", kind: debugging.ChangePropose, text: "description"}))
	hypothesis.AddCommand(debugChangeCommand(current, demand, debugChangeSpecification{use: "test SESSION HYPOTHESIS", short: "Record what testing a hypothesis showed, with the evidence it produced", kind: debugging.ChangeTest, text: "note", status: "confirmed, refuted or inconclusive", evidence: true, hypothesis: true}))
	group.AddCommand(debugStartCommand(current, demand), debugListCommand(current, demand), debugShowCommand(current, demand), debugStrategyCommand(current), hypothesis,
		debugChangeCommand(current, demand, debugChangeSpecification{use: "reproduce SESSION", short: "Record a reproduction attempt; a confirmed one cites the evidence of the failure", kind: debugging.ChangeReproduce, text: "note", status: "confirmed or not-reproduced", evidence: true}),
		debugChangeCommand(current, demand, debugChangeSpecification{use: "root-cause SESSION HYPOTHESIS", short: "Record the root cause a confirmed hypothesis established", kind: debugging.ChangeDiagnose, text: "cause", hypothesis: true}),
		debugChangeCommand(current, demand, debugChangeSpecification{use: "resolve SESSION", short: "Record the correction with the regression test that would have caught the failure", kind: debugging.ChangeResolve, text: "summary", test: true}),
		debugChangeCommand(current, demand, debugChangeSpecification{use: "verify SESSION", short: "Close a resolved session with the evidence that the failure is gone", kind: debugging.ChangeVerify, evidence: true}),
		debugChangeCommand(current, demand, debugChangeSpecification{use: "block SESSION", short: "Stop a session that cannot go on, with the reason, and escalate", kind: debugging.ChangeBlock, text: "reason"}))
}

func debugStartCommand(current *session, demand *string) *cobra.Command {
	input := debugging.StartDebugSessionInput{}
	command := &cobra.Command{
		Use: "start", Short: "Open a session with the strategy the signal selects", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			input.Demand = *demand
			result, err := current.container.Debugging().Start.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.DebugSessionDetailMapper{}.ToResponse(result.Session, result.Strategy, result.Path, ""))
		},
	}
	command.Flags().StringVar(&input.Signal, "signal", "", "what the failure looks like, one of the signals of asdd debug strategy")
	command.Flags().StringVar(&input.Symptom, "symptom", "", "what fails, observed")
	command.Flags().StringVar(&input.Expected, "expected", "", "what should happen instead")
	command.Flags().StringVar(&input.Task, "task", "", "the task the failure belongs to")
	_ = command.MarkFlagRequired("signal")
	_ = command.MarkFlagRequired("symptom")
	return command
}

type debugChangeSpecification struct {
	use        string
	short      string
	kind       string
	text       string
	status     string
	evidence   bool
	hypothesis bool
	test       bool
}

func debugChangeCommand(current *session, demand *string, specification debugChangeSpecification) *cobra.Command {
	change := debugging.DebugChange{Kind: specification.kind}
	arguments := 1 + boolArgument(specification.hypothesis)
	command := &cobra.Command{
		Use: specification.use, Short: specification.short, Args: cobra.ExactArgs(arguments),
		RunE: func(command *cobra.Command, values []string) error {
			if specification.hypothesis {
				change.Hypothesis = values[1]
			}
			result, err := current.container.Debugging().Change.Execute(command.Context(), debugging.ChangeDebugSessionInput{Demand: *demand, Session: values[0], Change: change})
			if result.Session.ID == "" {
				return err
			}
			if printError := current.printer.Print(responses.DebugSessionDetailMapper{}.ToResponse(result.Session, entities.DebugStrategy{ID: result.Session.Strategy}, result.Path, result.Hypothesis)); printError != nil {
				return printError
			}
			return err
		},
	}
	debugChangeFlags(command, &change, specification)
	return command
}

func debugChangeFlags(command *cobra.Command, change *debugging.DebugChange, specification debugChangeSpecification) {
	flags := command.Flags()
	if specification.text != "" {
		flags.StringVar(&change.Text, specification.text, "", "the "+specification.text+", in plain words; secrets are redacted before it is written")
	}
	if specification.status != "" {
		flags.StringVar(&change.Status, "status", "", specification.status)
		_ = command.MarkFlagRequired("status")
	}
	if specification.evidence {
		flags.StringSliceVar(&change.Evidence, "evidence", nil, "evidence identifiers, EV-... from the runtime or HAR-... from asdd har import")
	}
	if specification.test {
		flags.StringVar(&change.Test, "regression-test", "", "the test that fails without the correction and passes with it")
		_ = command.MarkFlagRequired("regression-test")
	}
}

func debugListCommand(current *session, demand *string) *cobra.Command {
	return &cobra.Command{
		Use: "list", Short: "List the debug sessions of a demand", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			sessions, err := current.container.Debugging().List.Execute(command.Context(), *demand)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.DebugSessionListMapper{}.ToResponse(sessions))
		},
	}
}

func debugShowCommand(current *session, demand *string) *cobra.Command {
	return &cobra.Command{
		Use: "show SESSION", Short: "A session with its hypotheses, its strategy and the next step the protocol expects", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, values []string) error {
			result, err := current.container.Debugging().Show.Execute(command.Context(), *demand, values[0])
			if err != nil {
				return err
			}
			return current.printer.Print(responses.DebugSessionDetailMapper{}.ToResponse(result.Session, result.Strategy, "", ""))
		},
	}
}

func debugStrategyCommand(current *session) *cobra.Command {
	return &cobra.Command{
		Use: "strategy", Short: "The debugging strategies with their signals, and what a debugging agent never does", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			catalog, err := current.container.Debugging().Strategies.Execute(command.Context())
			if err != nil {
				return err
			}
			return current.printer.Print(responses.DebugCatalogMapper{}.ToResponse(catalog))
		},
	}
}

func boolArgument(value bool) int {
	if value {
		return 1
	}
	return 0
}
