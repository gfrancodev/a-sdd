package cli

import (
	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/demand"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/responses"
	"github.com/spf13/cobra"
)

const (
	flagDemand    = "demand"
	flagAuthority = "authority"
	gatesRefused  = "a blocking gate refused the transition"
)

func registerDemandCommands(root *cobra.Command, current *session) {
	commands := current.group(root, "demand", "Drive a demand through its workflow")
	selected := ""
	commands.PersistentFlags().StringVar(&selected, flagDemand, "", "demand to act on, defaults to the active one")
	commands.AddCommand(
		demandCreateCommand(current),
		demandClassifyCommand(current, &selected),
		demandInspectCommand(current, &selected, "next", "Show the phase, its instructions, the exit gates and the workable tasks", true),
		demandInspectCommand(current, &selected, "status", "Show where the demand is without evaluating gates", false),
		demandAdvanceCommand(current, &selected),
		demandVerifyCommand(current, &selected),
		demandReportCommand(current, &selected),
		demandApproveCommand(current, &selected),
		demandCriterionCommand(current, &selected),
		demandBlockCommand(current, &selected),
		demandResumeCommand(current, &selected),
		demandListCommand(current),
		demandUseCommand(current),
	)
}

func demandCreateCommand(current *session) *cobra.Command {
	input := demand.CreateDemandInput{}
	criteria := []string{}
	command := &cobra.Command{
		Use: "create", Short: "Record a new demand and make it the active one", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			for _, text := range criteria {
				input.Criteria = append(input.Criteria, entities.Criterion{Text: text})
			}
			created, err := current.container.Demand.Create.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.DemandMapper{}.ToResponse(created))
		},
	}
	command.Flags().StringVar(&input.Title, "title", "", "short title of the demand")
	command.Flags().StringVar(&input.Objective, "objective", "", "what must be true when the demand is done")
	command.Flags().StringVar(&input.Request, "request", "", "the request as the user stated it")
	command.Flags().StringArrayVar(&criteria, "criterion", nil, "acceptance criterion, repeatable")
	return command
}

func demandClassifyCommand(current *session, selected *string) *cobra.Command {
	input := demand.ClassifyDemandInput{}
	fields := []string{}
	command := &cobra.Command{
		Use: "classify", Short: "Record type, complexity and risk; the runtime selects the workflow", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			parsed, err := pairs(fields)
			if err != nil {
				return err
			}
			input.Demand, input.Fields = *selected, parsed
			outcome, err := current.container.Demand.Classify.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.TransitionMapper{}.ToResponse(outcome)); err != nil {
				return err
			}
			return refusal(!outcome.Moved, domainerrors.GateFailed, gatesRefused)
		},
	}
	command.Flags().StringVar(&input.Type, "type", "", "kind of demand, for example feature-development or bug-fix")
	command.Flags().StringVar(&input.Complexity, "complexity", "", "XS, S, M, L or XL")
	command.Flags().StringVar(&input.Risk, "risk", "", "low, medium, high or critical")
	command.Flags().StringVar(&input.Rationale, "rationale", "", "why this classification")
	command.Flags().StringArrayVar(&fields, "field", nil, "extra fact as key=value, for example security-sensitive=true")
	return command
}

func demandInspectCommand(current *session, selected *string, use string, short string, evaluate bool) *cobra.Command {
	return &cobra.Command{
		Use: use, Short: short, Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			view, err := current.container.Demand.Inspect.Execute(command.Context(), demand.InspectDemandInput{Demand: *selected, EvaluateGates: evaluate})
			if err != nil {
				return err
			}
			return current.printer.Print(responses.DemandViewMapper{}.ToResponse(view))
		},
	}
}

func demandAdvanceCommand(current *session, selected *string) *cobra.Command {
	return &cobra.Command{
		Use: "advance", Short: "Move the demand to the next phase when its gates pass", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			outcome, err := current.container.Demand.Advance.Execute(command.Context(), demand.AdvanceDemandInput{Demand: *selected})
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.TransitionMapper{}.ToResponse(outcome)); err != nil {
				return err
			}
			return refusal(!outcome.Moved, domainerrors.GateFailed, gatesRefused)
		},
	}
}

func demandVerifyCommand(current *session, selected *string) *cobra.Command {
	return &cobra.Command{
		Use: "verify", Short: "Run the controls of the whole demand and write its verification record", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			verification, err := current.container.Demand.Verify.Execute(command.Context(), demand.VerifyDemandInput{Demand: *selected})
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.VerificationMapper{}.ToResponse(verification)); err != nil {
				return err
			}
			return refusal(!verification.Passed, domainerrors.GateFailed, "the demand is not verified on the current revision")
		},
	}
}

func demandReportCommand(current *session, selected *string) *cobra.Command {
	input := demand.WriteClosureInput{}
	command := &cobra.Command{
		Use: "report", Short: "Show the final state of the demand; with --summary, write its closing record", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			if input.Summary == "" {
				view, err := current.container.Demand.Inspect.Execute(command.Context(), demand.InspectDemandInput{Demand: *selected, EvaluateGates: true})
				if err != nil {
					return err
				}
				return current.printer.Print(responses.DemandViewMapper{}.ToResponse(view))
			}
			input.Demand = *selected
			closure, err := current.container.Demand.Close.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.ClosureMapper{}.ToResponse(closure))
		},
	}
	command.Flags().StringVar(&input.Summary, "summary", "", "what was delivered, stated as fact")
	command.Flags().StringArrayVar(&input.Gaps, "gap", nil, "something left open, repeatable")
	return command
}

func demandApproveCommand(current *session, selected *string) *cobra.Command {
	input := demand.ApproveSpecificationInput{}
	command := &cobra.Command{
		Use: "approve", Short: "Record the approval of the master specification", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			input.Demand = *selected
			recorded, err := current.container.Demand.Approve.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.EvidenceMapper{}.ToResponse(recorded))
		},
	}
	command.Flags().StringVar(&input.Authority, flagAuthority, services.ActorAgent, "who approves: agent or user")
	command.Flags().StringVar(&input.Note, "note", "approved", "what was approved and by whom")
	return command
}

func demandCriterionCommand(current *session, selected *string) *cobra.Command {
	input := demand.AddCriterionInput{}
	command := &cobra.Command{
		Use: "criterion", Short: "Add an acceptance criterion to the record of the demand", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			input.Demand = *selected
			updated, err := current.container.Demand.Criterion.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.DemandMapper{}.ToResponse(updated))
		},
	}
	command.Flags().StringVar(&input.Text, "text", "", "the observable result")
	command.Flags().StringVar(&input.Capability, "capability", "", "capability whose passing run proves the criterion")
	return command
}

func demandBlockCommand(current *session, selected *string) *cobra.Command {
	input := demand.BlockDemandInput{}
	command := &cobra.Command{
		Use: "block", Short: "Park the demand with the reason it cannot continue", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			input.Demand = *selected
			outcome, err := current.container.Demand.Block.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.TransitionMapper{}.ToResponse(outcome)); err != nil {
				return err
			}
			return refusal(!outcome.Moved, domainerrors.GateFailed, gatesRefused)
		},
	}
	command.Flags().StringVar(&input.Reason, "reason", "", "what is missing and who can provide it")
	return command
}

func demandResumeCommand(current *session, selected *string) *cobra.Command {
	return &cobra.Command{
		Use: "resume", Short: "Return a blocked demand to the state it was blocked in", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			outcome, err := current.container.Demand.Resume.Execute(command.Context(), demand.ResumeDemandInput{Demand: *selected})
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.TransitionMapper{}.ToResponse(outcome)); err != nil {
				return err
			}
			return refusal(!outcome.Moved, domainerrors.GateFailed, gatesRefused)
		},
	}
}

func demandListCommand(current *session) *cobra.Command {
	return &cobra.Command{
		Use: "list", Short: "List the demands of the project", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			summaries, err := current.container.Demand.List.Execute(command.Context())
			if err != nil {
				return err
			}
			return current.printer.Print(responses.DemandListMapper{}.ToResponse(summaries))
		},
	}
}

func demandUseCommand(current *session) *cobra.Command {
	return &cobra.Command{
		Use: "use <demand>", Short: "Make a demand the active one", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			selected, err := current.container.Demand.Select.Execute(command.Context(), arguments[0])
			if err != nil {
				return err
			}
			return current.printer.Print(responses.DemandMapper{}.ToResponse(selected))
		},
	}
}
