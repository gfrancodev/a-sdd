package cli

import (
	"os"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/record"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/responses"
	"github.com/spf13/cobra"
)

const (
	recordHarnessEnvironment = "ASDD_HARNESS"
	recordDemandHelp         = "demand to act on, defaults to the active one"
	recordReopenRefused      = "the change is approved, but a gate refused to return the demand to the specification phase"
)

func init() { commandRegistrations = append(commandRegistrations, registerRecordCommands) }

func registerRecordCommands(root *cobra.Command, current *session) {
	checkpoints := current.group(root, "checkpoint", "Save and restore the point a demand can resume from")
	checkpoints.AddCommand(recordCheckpointSaveCommand(current), recordCheckpointRestoreCommand(current))
	changes := current.group(root, "change", "Control changes to an approved specification and to its plan")
	changes.AddCommand(
		recordChangeAddCommand(current),
		recordChangeListCommand(current),
		recordChangeResolveCommand(current, "approve <change>", "Approve a change request with the authority it names", policies.ChangeApproved),
		recordChangeResolveCommand(current, "reject <change>", "Reject a change request with the authority it names", policies.ChangeRejected),
		recordChangeResolveCommand(current, "apply <change>", "Mark an approved change request as applied", policies.ChangeApplied),
	)
	debts := current.group(root, "debt", "Record the technical debt found or accepted")
	debts.AddCommand(recordDebtAddCommand(current), recordDebtListCommand(current))
	knowledge := current.group(root, "knowledge", "Keep durable facts about the project")
	knowledge.AddCommand(recordKnowledgeAddCommand(current), recordKnowledgeListCommand(current))
	projects := current.group(root, "project", "Orient the work across the demands of the project")
	projects.AddCommand(recordProjectNextCommand(current))
}

func recordCheckpointSaveCommand(current *session) *cobra.Command {
	input := record.SaveCheckpointInput{}
	command := &cobra.Command{
		Use: "save", Short: "Record where the demand is, what is open and the exact next command", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			if input.Harness == "" {
				input.Harness = os.Getenv(recordHarnessEnvironment)
			}
			saved, err := current.container.Record().SaveCheckpoint.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.CheckpointMapper{}.ToResponse(saved))
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", recordDemandHelp)
	command.Flags().StringVar(&input.Note, "note", "", "what the next session must know that the runtime cannot observe")
	command.Flags().StringVar(&input.Harness, "harness", "", "harness that saves the checkpoint, defaults to ASDD_HARNESS")
	return command
}

func recordCheckpointRestoreCommand(current *session) *cobra.Command {
	input := record.RestoreCheckpointInput{}
	command := &cobra.Command{
		Use: "restore", Short: "Print the latest checkpoint next to what is true now; run it after a compaction or a restart", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			orientation, err := current.container.Record().RestoreCheckpoint.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.CheckpointOrientationMapper{}.ToResponse(orientation))
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", recordDemandHelp)
	return command
}

func recordChangeAddCommand(current *session) *cobra.Command {
	input := record.AddChangeInput{}
	command := &cobra.Command{
		Use: "add", Short: "Propose a change to the plan or to an approved specification", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			outcome, err := current.container.Record().AddChange.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.ChangeOutcomeMapper{}.ToResponse(outcome))
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", recordDemandHelp)
	command.Flags().StringVar(&input.Type, "type", policies.ChangePlan, "plan-change, specification-correction, scope-change, decision-change or risk-change")
	command.Flags().StringVar(&input.Description, "description", "", "what changes")
	command.Flags().StringVar(&input.Reason, "reason", "", "why the change is needed")
	command.Flags().StringVar(&input.Impact, "impact", "", "what the change does to scope, cost, risk or schedule")
	command.Flags().StringArrayVar(&input.Requirements, "requirement", nil, "requirement the change affects, repeatable")
	command.Flags().StringArrayVar(&input.Tasks, flagTask, nil, "task the change affects, repeatable")
	return command
}

func recordChangeListCommand(current *session) *cobra.Command {
	input := record.ListChangesInput{}
	command := &cobra.Command{
		Use: "list", Short: "List the change requests of a demand", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			register, err := current.container.Record().ListChanges.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.ChangeListMapper{}.ToResponse(register))
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", recordDemandHelp)
	command.Flags().StringVar(&input.Status, "status", "", "only the changes in this status: proposed, approved, rejected or applied")
	return command
}

func recordChangeResolveCommand(current *session, use string, short string, status string) *cobra.Command {
	input := record.ResolveChangeInput{Status: status}
	command := &cobra.Command{
		Use: use, Short: short, Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			input.Change = arguments[0]
			outcome, err := current.container.Record().ResolveChange.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.ChangeOutcomeMapper{}.ToResponse(outcome)); err != nil {
				return err
			}
			return refusal(outcome.Refused(), domainerrors.GateFailed, recordReopenRefused)
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", recordDemandHelp)
	command.Flags().StringVar(&input.Authority, flagAuthority, services.ActorAgent, "who decides: agent or user")
	command.Flags().StringVar(&input.Resolution, "resolution", "", "what was decided and why")
	return command
}

func recordDebtAddCommand(current *session) *cobra.Command {
	input := record.AddDebtInput{}
	command := &cobra.Command{
		Use: "add", Short: "Record a debt: where it is, why it stays, how risky it is and what was decided", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			recorded, err := current.container.Record().AddDebt.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.DebtMapper{}.ToResponse(recorded))
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", recordDemandHelp)
	command.Flags().StringVar(&input.Description, "description", "", "the shortcoming and why it stays")
	command.Flags().StringArrayVar(&input.Locations, "location", nil, "file or path where the debt lives, repeatable")
	command.Flags().StringVar(&input.Severity, "risk", "medium", "critical, high, medium, low or informational")
	command.Flags().StringVar(&input.Origin, "origin", policies.DebtIntroduced, "introduced by this demand or preexisting")
	command.Flags().StringVar(&input.Decision, "decision", policies.DebtOpen, "open, accepted (needs --authority user) or resolved")
	command.Flags().StringVar(&input.Remediation, "remediation", "", "how the debt can be paid")
	command.Flags().StringVar(&input.Authority, flagAuthority, services.ActorAgent, "who decides: agent or user")
	return command
}

func recordDebtListCommand(current *session) *cobra.Command {
	input := record.ListDebtInput{}
	command := &cobra.Command{
		Use: "list", Short: "List the technical debt of a demand or of the whole project", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			items, err := current.container.Record().ListDebt.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.DebtMapper{}.ToList(items))
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", recordDemandHelp)
	command.Flags().BoolVar(&input.Project, "all", false, "list the debt of every demand of the project")
	return command
}

func recordKnowledgeAddCommand(current *session) *cobra.Command {
	input := record.AddKnowledgeInput{}
	command := &cobra.Command{
		Use: "add", Short: "Record a durable fact about the project learned during work", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			recorded, err := current.container.Record().AddKnowledge.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.KnowledgeMapper{}.ToResponse(recorded))
		},
	}
	command.Flags().StringVar(&input.Domain, "domain", "", "subject the fact belongs to, defaults to general")
	command.Flags().StringVar(&input.ID, "id", "", "identifier of the entry, derived from the title when omitted")
	command.Flags().StringVar(&input.Title, "title", "", "the fact in one line")
	command.Flags().StringVar(&input.Text, "text", "", "the fact with the detail a later demand needs")
	command.Flags().StringVar(&input.Source, "source", "", "where the fact was learned: a file, a command, a demand")
	command.Flags().StringVar(&input.Confidence, "confidence", "", "high, medium or low")
	return command
}

func recordKnowledgeListCommand(current *session) *cobra.Command {
	input := record.ListKnowledgeInput{}
	command := &cobra.Command{
		Use: "list", Short: "List what is known about the project", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			bases, err := current.container.Record().ListKnowledge.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.KnowledgeMapper{}.ToList(bases))
		},
	}
	command.Flags().StringVar(&input.Domain, "domain", "", "only the facts of this subject")
	return command
}

func recordProjectNextCommand(current *session) *cobra.Command {
	return &cobra.Command{
		Use: "next", Short: "What to work on now across every demand, with the exact command", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			agenda, err := current.container.Record().NextWork.Execute(command.Context())
			if err != nil {
				return err
			}
			return current.printer.Print(responses.ProjectAgendaMapper{}.ToResponse(agenda))
		},
	}
}
