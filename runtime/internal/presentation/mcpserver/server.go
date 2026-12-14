// Package mcpserver serves the tools of the registry over the Model Context Protocol. Each call
// becomes one command of the runtime, run in process with JSON output: the same use cases, gates,
// guards and authority as the command line, and nothing the registry does not declare.
package mcpserver

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/tool"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/responses"
)

const (
	serverName  = "asdd"
	serverTitle = "A-SDD runtime"
	jsonFlag    = "--json"
)

// Executor runs one command of the runtime and returns its exit code and what it printed.
type Executor func(ctx context.Context, arguments []string) (exitCode int, output []byte, errors []byte)

// Options is what the server needs.
type Options struct {
	Tools   []entities.ToolDefinition
	Prepare *tool.PrepareToolCallUseCase
	Execute Executor
	Version string
}

// New builds the protocol server with one tool for each definition.
func New(options Options) (*mcp.Server, error) {
	server := mcp.NewServer(&mcp.Implementation{Name: serverName, Title: serverTitle, Version: options.Version}, nil)
	mapper := responses.ToolMapper{}
	for _, definition := range options.Tools {
		schema, err := mapper.ToRawSchema(definition)
		if err != nil {
			return nil, domainerrors.Wrap(domainerrors.McpFailed, err, definition.Name)
		}
		annotations := &mcp.ToolAnnotations{ReadOnlyHint: !definition.Mutating, OpenWorldHint: new(bool)}
		server.AddTool(&mcp.Tool{Name: definition.Name, Description: definition.Description, InputSchema: schema, Annotations: annotations}, handler(definition, options))
	}
	return server, nil
}

// Serve answers over the given transport until the client leaves or the context ends.
func Serve(ctx context.Context, options Options, transport mcp.Transport) error {
	server, err := New(options)
	if err != nil {
		return err
	}
	if err := server.Run(ctx, transport); err != nil && ctx.Err() == nil {
		return domainerrors.Wrap(domainerrors.McpFailed, err, "the transport closed")
	}
	return nil
}

func handler(definition entities.ToolDefinition, options Options) mcp.ToolHandler {
	return func(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		command, err := options.Prepare.Execute(tool.PrepareToolCallInput{Tool: definition, Arguments: request.Params.Arguments})
		if err != nil {
			return refusal(err), nil
		}
		exitCode, output, errors := options.Execute(ctx, append([]string{jsonFlag}, command...))
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: printed(output, errors)}}, IsError: exitCode != 0}, nil
	}
}

// printed returns what the command printed: its answer, then its error when it refused.
func printed(output []byte, errors []byte) string {
	parts := []string{}
	for _, part := range []string{strings.TrimSpace(string(output)), strings.TrimSpace(string(errors))} {
		if part != "" {
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, "\n")
}

type refusalBody struct {
	Error refusalDetail `json:"error"`
}

type refusalDetail struct {
	Identifier string `json:"identifier"`
	Code       int    `json:"code"`
	Message    string `json:"message"`
	Detail     string `json:"detail,omitempty"`
}

// refusal answers a call the registry does not allow, with the identifier of the catalog.
func refusal(err error) *mcp.CallToolResult {
	failure := domainerrors.From(err)
	definition := failure.Definition()
	body, _ := json.Marshal(refusalBody{Error: refusalDetail{Identifier: string(definition.Identifier), Code: definition.Code, Message: definition.Message, Detail: failure.Detail()}})
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(body)}}, IsError: true}
}
