package cli

import (
	"io"
	"path/filepath"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/adapter"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/responses"
	"github.com/spf13/cobra"
)

const (
	flagAdapterHarness = "harness"
	flagAdapterEvent   = "event"
	flagAdapterTarget  = "target"
	flagAdapterOutput  = "output"
	flagAdapterScope   = "scope"
	flagAdapterDir     = "dir"
	flagAdapterDryRun  = "dry-run"

	adapterPayloadLimit = 16 << 20
	adapterLineFeed     = "\n"
)

func init() {
	commandRegistrations = append(commandRegistrations, registerAdapterCommands)
}

func registerAdapterCommands(root *cobra.Command, current *session) {
	adapterDispatchCommand(root, current)
	root.AddCommand(adapterPackageCommand(current), adapterInstallCommand(current), adapterUninstallCommand(current), adapterUpdateCommand(current))
}

// adapterDispatchCommand attaches hook dispatch, the entry the hook scripts of every
// harness call. It writes the answer of the harness protocol as is: the standard output
// is what the harness parses, so it never goes through the printer.
func adapterDispatchCommand(root *cobra.Command, current *session) {
	commands := current.group(root, "hook", "List and run the hooks of lifecycle events")
	input := adapter.DispatchHookInput{}
	dispatch := &cobra.Command{
		Use: "dispatch", Short: "Translate one hook call of a harness, payload on the standard input", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			payload, err := io.ReadAll(io.LimitReader(command.InOrStdin(), adapterPayloadLimit))
			if err != nil {
				return domainerrors.Wrap(domainerrors.HookPayloadInvalid, err, "the standard input could not be read")
			}
			input.Payload = payload
			answer, err := current.container.Adapter(current.options).Dispatch.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return adapterWriteAnswer(command, answer)
		},
	}
	dispatch.Flags().StringVar(&input.Harness, flagAdapterHarness, "", "harness that calls the hook, such as claude-code")
	dispatch.Flags().StringVar(&input.Event, flagAdapterEvent, "", "name of the event in the harness, such as PreToolUse")
	_ = dispatch.MarkFlagRequired(flagAdapterHarness)
	_ = dispatch.MarkFlagRequired(flagAdapterEvent)
	commands.AddCommand(dispatch)
}

func adapterWriteAnswer(command *cobra.Command, answer entities.AdapterHookAnswer) error {
	if _, err := command.OutOrStdout().Write(answer.Output); err != nil {
		return domainerrors.Wrap(domainerrors.HookDispatchRefused, err, "the answer could not be written")
	}
	if answer.Message == "" {
		return nil
	}
	_, err := io.WriteString(command.ErrOrStderr(), answer.Message+adapterLineFeed)
	return err
}

func adapterPackageCommand(current *session) *cobra.Command {
	input := adapter.BuildPackageInput{}
	command := &cobra.Command{
		Use: "package", Short: "Build the directory a harness loads, one for each target", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			output, err := adapterAbsolute(input.Output)
			if err != nil {
				return err
			}
			input.Output = output
			deployments, err := current.container.Adapter(current.options).Package.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.AdapterDeploymentMapper{}.ToListResponse(deployments))
		},
	}
	command.Flags().StringVar(&input.Target, flagAdapterTarget, adapter.TargetAll, "harness to package, or all")
	command.Flags().StringVar(&input.Output, flagAdapterOutput, "", "directory that receives one directory for each harness")
	_ = command.MarkFlagRequired(flagAdapterOutput)
	return command
}

func adapterInstallCommand(current *session) *cobra.Command {
	input := adapter.InstallPackageInput{}
	command := &cobra.Command{
		Use: "install", Short: "Write the package of a harness into a directory, with backups and a manifest", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			directory, err := adapterAbsolute(input.Directory)
			if err != nil {
				return err
			}
			input.Directory = directory
			deployment, err := current.container.Adapter(current.options).Install.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.AdapterDeploymentMapper{}.ToResponse(deployment))
		},
	}
	command.Flags().StringVar(&input.Target, flagAdapterTarget, "", "harness to install")
	command.Flags().StringVar(&input.Scope, flagAdapterScope, entities.AdapterScopeProject, "project or user")
	command.Flags().StringVar(&input.Directory, flagAdapterDir, "", "directory to install into: the project root, or the directory that stands for the home of the user. Never guessed")
	command.Flags().BoolVar(&input.DryRun, flagAdapterDryRun, false, "say what would be written and write nothing")
	_ = command.MarkFlagRequired(flagAdapterTarget)
	return command
}

func adapterUpdateCommand(current *session) *cobra.Command {
	input := adapter.UpdatePackagesInput{}
	command := &cobra.Command{
		Use: "update", Short: "Write again, with this binary, every package installed in a directory, with backups", Args: cobra.NoArgs,
		Long: "Update the binary with the installer, which checks the download, then run asdd update for each directory that holds packages.",
		RunE: func(command *cobra.Command, _ []string) error {
			directory, err := adapterAbsolute(input.Directory)
			if err != nil {
				return err
			}
			input.Directory = directory
			deployments, err := current.container.Adapter(current.options).Update.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.AdapterDeploymentMapper{}.ToListResponse(deployments))
		},
	}
	command.Flags().StringVar(&input.Directory, flagAdapterDir, "", "directory the packages were installed into")
	command.Flags().BoolVar(&input.DryRun, flagAdapterDryRun, false, "say what would be written and write nothing")
	return command
}

func adapterUninstallCommand(current *session) *cobra.Command {
	input := adapter.UninstallPackageInput{}
	command := &cobra.Command{
		Use: "uninstall", Short: "Remove what an installation wrote and restore what it replaced", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			directory, err := adapterAbsolute(input.Directory)
			if err != nil {
				return err
			}
			input.Directory = directory
			deployment, err := current.container.Adapter(current.options).Uninstall.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.AdapterDeploymentMapper{}.ToResponse(deployment))
		},
	}
	command.Flags().StringVar(&input.Target, flagAdapterTarget, "", "harness to remove")
	command.Flags().StringVar(&input.Directory, flagAdapterDir, "", "directory the package was installed into")
	_ = command.MarkFlagRequired(flagAdapterTarget)
	return command
}

// adapterAbsolute makes a directory given on the command line absolute. An empty value
// stays empty, so that the use case can refuse it.
func adapterAbsolute(directory string) (string, error) {
	if directory == "" {
		return "", nil
	}
	absolute, err := filepath.Abs(directory)
	if err != nil {
		return "", domainerrors.Wrap(domainerrors.ArgumentInvalid, err, directory)
	}
	return absolute, nil
}
