package cli

import (
	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/workspace"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/responses"
	"github.com/spf13/cobra"
)

const (
	workspaceFlagDryRun    = "dry-run"
	workspaceFlagBranch    = "branch"
	workspaceFlagBase      = "base"
	workspaceAuthorityHelp = "who asks: agent or user; the owner may order a removal governance does not perform on its own"
	workspaceDemandHelp    = "demand of the workspace, defaults to the active one"
)

func init() { commandRegistrations = append(commandRegistrations, registerWorkspaceCommands) }

func registerWorkspaceCommands(root *cobra.Command, current *session) {
	commands := current.group(root, "workspace", "Branches, worktrees, synchronization, resources, safe cleanup and delivery state")
	worktree := &cobra.Command{Use: "worktree", Short: "Create, list, remove and adopt the worktrees of demands"}
	worktree.AddCommand(workspaceWorktreeCreateCommand(current), workspaceWorktreeListCommand(current), workspaceWorktreeRemoveCommand(current), workspaceWorktreeAdoptCommand(current))
	branch := &cobra.Command{Use: "branch", Short: "Create the branch of a demand"}
	branch.AddCommand(workspaceBranchCreateCommand(current))
	commands.AddCommand(
		workspaceStatusCommand(current), workspaceSyncCommand(current), workspaceCleanupCommand(current), workspaceResourcesCommand(current),
		workspaceDeliveryCommand(current), worktree, branch,
	)
	resource := current.group(root, "resource", "Read a document or a record of the semantic base by reference")
	resource.AddCommand(workspaceResourceRegisterCommand(current), workspaceResourceReleaseCommand(current))
	hook := current.group(root, "hook", "List and run the hooks of lifecycle events")
	hook.AddCommand(workspaceHookSyncCommand(current))
}

func workspaceStatusCommand(current *session) *cobra.Command {
	input := workspace.InspectWorkspaceInput{}
	command := &cobra.Command{
		Use: "status", Short: "Branch, upstream distance, uncommitted work, worktrees with owner and staleness, open resources", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			status, err := current.container.Workspace().Status.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.WorkspaceMapper{}.ToStatus(status))
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", workspaceDemandHelp)
	return command
}

func workspaceSyncCommand(current *session) *cobra.Command {
	input := workspace.SynchronizeWorkspaceInput{}
	command := &cobra.Command{
		Use: "sync", Short: "Fetch, prune and fast forward the followed branches; a conflict stops and is reported, never forced", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			report, err := current.container.Workspace().Synchronize.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.WorkspaceMapper{}.ToSynchronization(report)); err != nil {
				return err
			}
			return refusal(report.Conflicted(), domainerrors.SynchronizationConflict, "nothing was changed; the conflict is resolved by its authority")
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", workspaceDemandHelp)
	command.Flags().BoolVar(&input.Update, "update", false, "also bring the base into the branch of the demand with the strategy of governance")
	return command
}

func workspaceCleanupCommand(current *session) *cobra.Command {
	input := workspace.CleanupWorkspaceInput{}
	command := &cobra.Command{
		Use: "cleanup", Short: "Remove the resources of a demand through the safe cleanup gate: clean, integrated, unlocked and owned", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			report, err := current.container.Workspace().Cleanup.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.WorkspaceMapper{}.ToCleanup(report)); err != nil {
				return err
			}
			return refusal(report.Refusal != "", domainerrors.WorkspaceUnsafe, report.Refusal)
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", workspaceDemandHelp)
	command.Flags().BoolVar(&input.DryRun, workspaceFlagDryRun, false, "decide and report without changing anything")
	command.Flags().StringVar(&input.Authority, flagAuthority, services.ActorAgent, workspaceAuthorityHelp)
	return command
}

func workspaceResourcesCommand(current *session) *cobra.Command {
	input := workspace.ListResourcesInput{}
	command := &cobra.Command{
		Use: "resources", Short: "List the temporary resources of the register with owner, origin and state", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			resources, err := current.container.Workspace().Resources.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.WorkspaceMapper{}.ToResources(resources))
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", "only the resources of this demand")
	command.Flags().BoolVar(&input.IncludeRemoved, "include-removed", false, "also list resources already removed")
	return command
}

func workspaceDeliveryCommand(current *session) *cobra.Command {
	input := workspace.AdvanceDeliveryInput{}
	command := &cobra.Command{
		Use: "delivery", Short: "Observe commit, push, pull request, checks, review and merge, and advance the delivery state", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			progress, err := current.container.Workspace().Delivery.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.WorkspaceMapper{}.ToDelivery(progress)); err != nil {
				return err
			}
			return refusal(!progress.Reached, domainerrors.DeliveryWaiting, progress.Reason)
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", "demand whose delivery is observed, defaults to the active one")
	return command
}

func workspaceWorktreeCreateCommand(current *session) *cobra.Command {
	input := workspace.CreateWorktreeInput{}
	command := &cobra.Command{
		Use: "create", Short: "Create the worktree of a demand or task under the strategy, root and limit of governance, and register it", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			provision, err := current.container.Workspace().CreateWorktree.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.WorkspaceMapper{}.ToProvision(provision))
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", workspaceDemandHelp)
	command.Flags().StringVar(&input.Task, flagTask, "", "task that gets its own worktree")
	command.Flags().StringVar(&input.Branch, workspaceFlagBranch, "", "branch of the worktree, defaults to the pattern of governance")
	command.Flags().StringVar(&input.Base, workspaceFlagBase, "", "base branch, defaults to git.branch.base")
	return command
}

func workspaceWorktreeListCommand(current *session) *cobra.Command {
	return &cobra.Command{
		Use: "list", Short: "List every working tree with its owner, uncommitted work and staleness", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			worktrees, err := current.container.Workspace().ListWorktrees.Execute(command.Context())
			if err != nil {
				return err
			}
			return current.printer.Print(responses.WorkspaceMapper{}.ToWorktrees(worktrees))
		},
	}
}

func workspaceWorktreeRemoveCommand(current *session) *cobra.Command {
	input := workspace.RemoveWorktreeInput{}
	command := &cobra.Command{
		Use: "remove RESOURCE_OR_PATH", Short: "Remove a worktree the runtime owns, only when the safe cleanup gate passes", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			input.Target = arguments[0]
			report, err := current.container.Workspace().RemoveWorktree.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			if err := current.printer.Print(responses.WorkspaceMapper{}.ToCleanup(report)); err != nil {
				return err
			}
			if report.Refusal != "" {
				return domainerrors.New(domainerrors.WorkspaceUnsafe, report.Refusal)
			}
			return refusal(!report.DryRun && report.Removed() == 0, domainerrors.WorkspaceUnsafe, input.Target+" was kept")
		},
	}
	command.Flags().BoolVar(&input.DryRun, workspaceFlagDryRun, false, "decide and report without changing anything")
	command.Flags().StringVar(&input.Authority, flagAuthority, services.ActorAgent, workspaceAuthorityHelp)
	return command
}

func workspaceWorktreeAdoptCommand(current *session) *cobra.Command {
	input := workspace.AdoptWorktreeInput{}
	command := &cobra.Command{
		Use: "adopt PATH", Short: "Register an existing worktree as a resource of a demand, so that the runtime may manage it", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			input.Path = arguments[0]
			resource, err := current.container.Workspace().AdoptWorktree.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.WorkspaceMapper{}.ToResource(resource))
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", workspaceDemandHelp)
	command.Flags().StringVar(&input.Task, flagTask, "", "task the worktree belongs to")
	return command
}

func workspaceBranchCreateCommand(current *session) *cobra.Command {
	input := workspace.CreateBranchInput{}
	command := &cobra.Command{
		Use: "create [NAME]", Short: "Create the branch of a demand from its base with the pattern of governance, and register it", Args: cobra.MaximumNArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			if len(arguments) == 1 {
				input.Name = arguments[0]
			}
			creation, err := current.container.Workspace().CreateBranch.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.WorkspaceMapper{}.ToBranch(creation))
		},
	}
	command.Flags().StringVar(&input.Demand, flagDemand, "", workspaceDemandHelp)
	command.Flags().StringVar(&input.Base, workspaceFlagBase, "", "base branch, defaults to git.branch.base")
	command.Flags().BoolVar(&input.Stay, "stay", false, "create the branch without switching the working tree to it")
	return command
}

func workspaceResourceRegisterCommand(current *session) *cobra.Command {
	input := workspace.RegisterResourceInput{}
	command := &cobra.Command{
		Use: "register", Short: "Register a temporary resource created outside the runtime, with owner and origin", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			resource, err := current.container.Workspace().RegisterResource.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.WorkspaceMapper{}.ToResource(resource))
		},
	}
	command.Flags().StringVar(&input.Kind, "kind", "", "branch, worktree, temporary-directory, temporary-file, process, container, port, database or credential")
	command.Flags().StringVar(&input.Location, "location", "", "path, name or address of the resource")
	command.Flags().StringVar(&input.Demand, flagDemand, "", workspaceDemandHelp)
	command.Flags().StringVar(&input.Task, flagTask, "", "task that uses the resource")
	command.Flags().StringVar(&input.Branch, workspaceFlagBranch, "", "branch the resource holds")
	command.Flags().IntVar(&input.ProcessID, "process-id", 0, "identifier of the process")
	command.Flags().StringVar(&input.Reason, "reason", "", "why the resource exists")
	return command
}

func workspaceResourceReleaseCommand(current *session) *cobra.Command {
	input := workspace.ReleaseResourceInput{}
	command := &cobra.Command{
		Use: "release RESOURCE", Short: "Record that the use of a resource ended, and its removal when it is gone", Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, arguments []string) error {
			input.Resource = arguments[0]
			resource, err := current.container.Workspace().ReleaseResource.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.WorkspaceMapper{}.ToResource(resource))
		},
	}
	command.Flags().BoolVar(&input.Removed, "removed", false, "the resource was removed outside the runtime")
	return command
}

func workspaceHookSyncCommand(current *session) *cobra.Command {
	input := workspace.SynchronizeHooksInput{}
	command := &cobra.Command{
		Use: "sync", Short: "Install or reconcile the Git hooks pre-commit, commit-msg and pre-push so that they call asdd hook run", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			synchronization, err := current.container.Workspace().SynchronizeHooks.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.WorkspaceMapper{}.ToHooks(synchronization))
		},
	}
	command.Flags().BoolVar(&input.DryRun, workspaceFlagDryRun, false, "plan and report without writing any hook")
	command.Flags().BoolVar(&input.Chain, "chain", false, "consent to chain the runtime into hooks that are files of the project")
	return command
}
