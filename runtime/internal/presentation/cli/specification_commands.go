package cli

import (
	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/specification"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/responses"
	"github.com/spf13/cobra"
)

const (
	specificationGroupName  = "spec"
	specificationGroupShort = "Work with specification documents"
	specificationDemandHelp = "demand to act on, defaults to the active one"
	flagSpecificationChange = "change"
)

func init() {
	commandRegistrations = append(commandRegistrations, registerSpecificationCommands)
}

func registerSpecificationCommands(root *cobra.Command, current *session) {
	skeleton := &cobra.Command{Use: "new", Short: "Write a schema valid skeleton of a specification, prefilled with what the runtime knows"}
	skeleton.AddCommand(specificationNewMasterCommand(current), specificationNewTaskCommand(current))
	specificationGroup(root, current).AddCommand(skeleton)
	trace := current.group(root, "trace", "Follow every requirement from its objective to its evidence")
	trace.AddCommand(specificationTraceBuildCommand(current), specificationTraceShowCommand(current))
	tasks := current.group(root, "task", "Drive the tasks of a demand")
	tasks.AddCommand(specificationTaskAddCommand(current), specificationTaskReleaseCommand(current))
}

// specificationGroup returns the spec group. The validation context adds it straight to the
// root, so it is looked up there before one is created.
func specificationGroup(root *cobra.Command, current *session) *cobra.Command {
	for _, existing := range root.Commands() {
		if existing.Name() == specificationGroupName {
			return existing
		}
	}
	return current.group(root, specificationGroupName, specificationGroupShort)
}

func specificationNewMasterCommand(current *session) *cobra.Command {
	input := specification.CreateMasterSpecificationInput{}
	command := &cobra.Command{
		Use: "master", Short: "Write the skeleton of the master specification of a demand", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			skeleton, err := current.container.Specification().NewMaster.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.SpecificationSkeletonMapper{}.ToResponse(skeleton))
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", specificationDemandHelp)
	return command
}

func specificationNewTaskCommand(current *session) *cobra.Command {
	input := specification.CreateTaskSpecificationInput{}
	command := &cobra.Command{
		Use: "task <task>", Short: "Write the skeleton of the specification of one task", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			input.Task = arguments[0]
			skeleton, err := current.container.Specification().NewTask.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.SpecificationSkeletonMapper{}.ToResponse(skeleton))
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", specificationDemandHelp)
	return command
}

func specificationTraceBuildCommand(current *session) *cobra.Command {
	input := specification.BuildTraceabilityInput{}
	command := &cobra.Command{
		Use: "build", Short: "Refresh the verification record and write the traceability matrix of a demand", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			report, err := current.container.Specification().BuildTrace.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.TraceMapper{}.ToResponse(report))
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", specificationDemandHelp)
	return command
}

func specificationTraceShowCommand(current *session) *cobra.Command {
	input := specification.ShowTraceabilityInput{}
	command := &cobra.Command{
		Use: "show", Short: "Show objective, requirement, task, criterion and evidence of every requirement, with what has no proof", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			report, err := current.container.Specification().ShowTrace.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.TraceMapper{}.ToResponse(report))
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", specificationDemandHelp)
	command.Flags().BoolVar(&input.OnlyUnproven, "uncovered", false, "show only the requirements that lack a link or a proof")
	return command
}

func specificationTaskAddCommand(current *session) *cobra.Command {
	input := specification.AddTaskInput{}
	command := &cobra.Command{
		Use: "add", Short: "Add a task to the task graph; an approved master specification needs an approved change", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			selected, err := command.Flags().GetString(flagDemand)
			if err != nil {
				return domainerrors.Wrap(domainerrors.ArgumentInvalid, err, flagDemand)
			}
			input.Demand = selected
			addition, err := current.container.Specification().AddTask.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.TaskAdditionMapper{}.ToResponse(addition))
		},
	}
	command.Flags().StringVar(&input.Title, "title", "", "what the task is, in one line")
	command.Flags().StringVar(&input.Objective, "objective", "", "what is true when the task is done")
	command.Flags().StringVar(&input.Priority, "priority", "", "critical, high, medium or low; defaults to medium")
	command.Flags().StringVar(&input.Milestone, "milestone", "", "milestone that receives the task, defaults to the last one")
	command.Flags().StringArrayVar(&input.Dependencies, "depends-on", nil, "task that must be completed first, repeatable")
	command.Flags().StringArrayVar(&input.RequiredBy, "required-by", nil, "pending task that must wait for the new one, repeatable")
	command.Flags().StringArrayVar(&input.Requirements, "requirement", nil, "requirement of the master specification the task implements, repeatable")
	command.Flags().StringArrayVar(&input.WriteScope, "write-scope", nil, "path the task may change, repeatable")
	command.Flags().StringArrayVar(&input.Deliverables, "deliverable", nil, "what the task hands over, repeatable")
	command.Flags().StringVar(&input.Change, flagSpecificationChange, "", "approved change request that authorizes the new task")
	return command
}

func specificationTaskReleaseCommand(current *session) *cobra.Command {
	input := specification.ReleaseTaskInput{}
	command := &cobra.Command{
		Use: "release <task>", Short: "Give up the lease of a task so that another executor can take it", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			selected, err := command.Flags().GetString(flagDemand)
			if err != nil {
				return domainerrors.Wrap(domainerrors.ArgumentInvalid, err, flagDemand)
			}
			input.Demand, input.Task, input.Owner = selected, arguments[0], taskOwner(input.Owner)
			release, err := current.container.Specification().ReleaseTask.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.TaskReleaseMapper{}.ToResponse(release)); err != nil {
				return err
			}
			return refusal(release.Refused(), domainerrors.GateFailed, gatesRefused)
		},
	}
	command.Flags().StringVar(&input.Owner, "owner", "", "executor that gives the task up, defaults to ASDD_AGENT")
	command.Flags().BoolVar(&input.Force, "force", false, "release a lease another executor still holds; needs --authority user")
	command.Flags().StringVar(&input.Authority, flagAuthority, services.ActorAgent, "who authorizes a forced release: agent or user")
	return command
}
