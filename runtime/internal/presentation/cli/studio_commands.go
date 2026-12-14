package cli

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/studio"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/responses"
	studioserver "github.com/gfrancodev/a-sdd/runtime/internal/presentation/studio"
	"github.com/spf13/cobra"
)

const (
	studioAssetsDirectory  = "studio"
	studioReportPermission = 0o644
)

// studioBrowsers name the command that opens an address on each operating system.
var studioBrowsers = map[string][]string{
	"linux":   {"xdg-open"},
	"darwin":  {"open"},
	"windows": {"rundll32", "url.dll,FileProtocolHandler"},
}

func init() { commandRegistrations = append(commandRegistrations, registerStudioCommands) }

func registerStudioCommands(root *cobra.Command, current *session) {
	commands := current.group(root, "studio", "Open the local view of the project")
	port, silent := 0, false
	commands.Long = "Serves the A-SDD Studio on the loopback address and stays in the foreground. " +
		"The studio shows what the commands of the runtime print and changes only what the owner answers in it."
	commands.Args = cobra.NoArgs
	commands.RunE = func(command *cobra.Command, _ []string) error {
		return studioServe(command, current, port, silent)
	}
	commands.Flags().IntVar(&port, "port", 0, "port of the loopback address, 0 picks a free one")
	commands.Flags().BoolVar(&silent, "no-open", false, "do not open the browser")
	commands.AddCommand(studioDocumentsCommand(current), studioDocumentCommand(current), studioGlossaryCommand(current), studioRenderersCommand(current), studioEventsCommand(current), studioExportCommand(current))
}

func studioAssets(current *session) (fs.FS, error) {
	assets, err := fs.Sub(current.container.Resources.FileSystem(), studioAssetsDirectory)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.StudioUnavailable, err, "the interface is missing")
	}
	if _, err := fs.Stat(assets, "index.html"); err != nil {
		return nil, domainerrors.New(domainerrors.StudioUnavailable, "the interface is missing from the plugin sources")
	}
	return assets, nil
}

func studioServe(command *cobra.Command, current *session, port int, silent bool) error {
	assets, err := studioAssets(current)
	if err != nil {
		return err
	}
	server, err := studioserver.NewServer(studioserver.Options{Port: port, Assets: assets, Execute: studioExecutor(current), Project: current.container.ProjectRoot, Version: version()})
	if err != nil {
		return err
	}
	fmt.Fprintf(command.OutOrStdout(), "A-SDD Studio for %s\n%s\nPress Ctrl+C to stop.\n", current.container.ProjectRoot, server.Address())
	if !silent {
		studioOpen(command.Context(), current.container.Kernel.Runner, server.Address())
	}
	ctx, stop := signal.NotifyContext(command.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return server.Serve(ctx)
}

// studioExportCommand writes the report. The output is a path the person names; nothing is
// written anywhere else.
func studioExportCommand(current *session) *cobra.Command {
	demand, output := "", ""
	command := &cobra.Command{
		Use: "export", Short: "Write one self contained HTML report of the project, readable without the runtime", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			assets, err := studioAssets(current)
			if err != nil {
				return err
			}
			exporter, err := studioserver.NewExporter(studioserver.Options{Assets: assets, Execute: studioExecutor(current), Project: current.container.ProjectRoot, Version: version()})
			if err != nil {
				return err
			}
			defer exporter.Close()
			report, err := exporter.Export(command.Context(), demand)
			if err != nil {
				return err
			}
			if err := os.WriteFile(output, report.Page, studioReportPermission); err != nil {
				return domainerrors.Wrap(domainerrors.StudioExportFailed, err, output)
			}
			fmt.Fprintf(command.OutOrStdout(), "%s: %d KiB, %d endpoints\n", output, len(report.Page)/1024, report.Endpoints)
			return nil
		},
	}
	command.Flags().StringVar(&demand, "demand", "", "keep only this demand in the report")
	command.Flags().StringVar(&output, "output", "", "file to write the report to")
	_ = command.MarkFlagRequired("output")
	return command
}

// studioExecutor runs a command of this same runtime, on the same project and plugin sources.
func studioExecutor(current *session) studioserver.Executor {
	scope := []string{"--project=" + current.container.ProjectRoot}
	if current.options.PluginRoot != "" {
		scope = append(scope, "--plugin-root="+current.container.PluginRoot)
	}
	return func(_ context.Context, arguments []string) (int, []byte, []byte) {
		output, errors := bytes.Buffer{}, bytes.Buffer{}
		exitCode := Run(append(append([]string{}, scope...), arguments...), &output, &errors)
		return exitCode, output.Bytes(), errors.Bytes()
	}
}

func studioOpen(ctx context.Context, runner interfaces.ProcessRunner, address string) {
	browser, known := studioBrowsers[runtime.GOOS]
	if !known || !runner.Available(browser[0]) {
		return
	}
	_, _ = runner.Run(ctx, interfaces.ProcessRequest{Command: append(append([]string{}, browser...), address)})
}

func studioDocumentsCommand(current *session) *cobra.Command {
	scope := ""
	command := &cobra.Command{
		Use: "documents", Short: "List the XML documents the studio can open", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			documents, err := current.container.Studio().Documents.Execute(command.Context(), scope)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.StudioMapper{}.ToDocuments(scope, documents))
		},
	}
	command.Flags().StringVar(&scope, "scope", "project", "project or plugin")
	return command
}

func studioDocumentCommand(current *session) *cobra.Command {
	input := studio.ReadDocumentInput{}
	command := &cobra.Command{
		Use: "document", Short: "Print one listed document with its secrets redacted", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			content, err := current.container.Studio().Document.Execute(command.Context(), input)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.StudioMapper{}.ToContent(content))
		},
	}
	command.Flags().StringVar(&input.Scope, "scope", "project", "project or plugin")
	command.Flags().StringVar(&input.Path, "path", "", "path of the document, as the listing gives it")
	return command
}

func studioGlossaryCommand(current *session) *cobra.Command {
	return &cobra.Command{
		Use: "glossary", Short: "Print the vocabulary: every element and concept with its meaning", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			glossary, err := current.container.Studio().Glossary.Execute(command.Context())
			if err != nil {
				return err
			}
			return current.printer.Print(responses.StudioMapper{}.ToGlossary(glossary))
		},
	}
}

func studioRenderersCommand(current *session) *cobra.Command {
	return &cobra.Command{
		Use: "renderers", Short: "Print which component shows each element", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			renderers, err := current.container.Studio().Renderers.Execute(command.Context())
			if err != nil {
				return err
			}
			return current.printer.Print(responses.StudioMapper{}.ToRenderers(renderers))
		},
	}
}

func studioEventsCommand(current *session) *cobra.Command {
	after := int64(0)
	command := &cobra.Command{
		Use: "events", Short: "List the lifecycle events recorded after a sequence", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			events, err := current.container.Studio().Events.Execute(command.Context(), after)
			if err != nil {
				return err
			}
			return current.printer.Print(responses.StudioMapper{}.ToEvents(events))
		},
	}
	command.Flags().Int64Var(&after, "after", 0, "sequence of the last event already seen; a negative number returns only the newest event")
	return command
}
