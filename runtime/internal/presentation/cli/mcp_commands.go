package cli

import (
	"bytes"
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"

	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/mcpserver"
	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/responses"
)

func init() { commandRegistrations = append(commandRegistrations, registerMcpCommands) }

func registerMcpCommands(root *cobra.Command, current *session) {
	commands := current.group(root, "mcp", "Serve the tools of the runtime to a harness over the Model Context Protocol")
	commands.AddCommand(mcpServeCommand(current), mcpToolsCommand(current), mcpServersCommand(current))
}

func mcpServeCommand(current *session) *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Serve the tools of registries/tools.xml over standard input and output",
		Long: "Each tool runs one command of this runtime with JSON output, on the project of the working directory. " +
			"A tool can do only what its command does, under the same gates, guards and authority, and no tool records the authority of the user.",
		Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			tools, err := current.container.Tool().List.Execute(command.Context())
			if err != nil {
				return err
			}
			options := mcpserver.Options{Tools: tools, Prepare: current.container.Tool().Prepare, Execute: mcpExecutor(current), Version: version()}
			ctx, stop := signal.NotifyContext(command.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			return mcpserver.Serve(ctx, options, &mcp.StdioTransport{})
		},
	}
}

func mcpToolsCommand(current *session) *cobra.Command {
	return &cobra.Command{
		Use:   "tools",
		Short: "List the tools the server offers, with their input schema and the command each one runs",
		Args:  cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			tools, err := current.container.Tool().List.Execute(command.Context())
			if err != nil {
				return err
			}
			return current.printer.Print(responses.ToolMapper{}.ToList(tools))
		},
	}
}

func mcpServersCommand(current *session) *cobra.Command {
	return &cobra.Command{
		Use:   "servers",
		Short: "List the MCP servers the harnesses and the project configure, without their credentials",
		Long: "Reads the MCP configuration of each harness in the home of the user and in the project, at the locations of the detectors, and changes nothing. " +
			"Each server shows only its name, harness, scope, source, transport, the base name of its executable or the host of its address, and whether it is enabled; " +
			"environment, headers, arguments and every other key never leave the reader. A missing file is skipped and a malformed one is listed as not readable.",
		Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			inventory, err := current.container.Mcp().Servers.Execute(command.Context())
			if err != nil {
				return err
			}
			return current.printer.Print(responses.McpServerMapper{}.ToList(inventory))
		},
	}
}

// mcpExecutor runs one command of this runtime at a time. Calls are serialized so that two tools
// never move the same state concurrently; the project is resolved again on every call.
func mcpExecutor(current *session) mcpserver.Executor {
	scope := []string{"--project=" + current.container.ProjectRoot}
	if current.options.PluginRoot != "" {
		scope = append(scope, "--plugin-root="+current.container.PluginRoot)
	}
	mutex := sync.Mutex{}
	return func(_ context.Context, arguments []string) (int, []byte, []byte) {
		mutex.Lock()
		defer mutex.Unlock()
		output, errors := bytes.Buffer{}, bytes.Buffer{}
		exitCode := Run(append(append([]string{}, scope...), arguments...), &output, &errors)
		return exitCode, output.Bytes(), errors.Bytes()
	}
}
