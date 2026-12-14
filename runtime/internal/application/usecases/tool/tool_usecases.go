// Package tool holds the use cases of the tools the runtime serves over MCP. A tool never runs
// anything of its own: it becomes one command of the runtime, built by the rules of the registry.
package tool

import (
	"context"
	"encoding/json"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// ListToolsUseCase returns the tools of the registry after checking that every one is safe to serve.
type ListToolsUseCase struct {
	repository interfaces.ToolRepository
	builder    policies.ToolCommandBuilder
}

// NewListToolsUseCase creates the use case.
func NewListToolsUseCase(repository interfaces.ToolRepository) *ListToolsUseCase {
	return &ListToolsUseCase{repository: repository}
}

// Execute reads and checks the registry. One unsafe tool refuses the whole registry.
func (u *ListToolsUseCase) Execute(ctx context.Context) ([]entities.ToolDefinition, error) {
	tools, err := u.repository.Tools(ctx)
	if err != nil {
		return nil, err
	}
	return tools, u.check(tools)
}

func (u *ListToolsUseCase) check(tools []entities.ToolDefinition) error {
	seen := map[string]bool{}
	for _, tool := range tools {
		if seen[tool.Name] {
			return domainerrors.New(domainerrors.ToolDefinitionInvalid, tool.Name+" is declared twice")
		}
		seen[tool.Name] = true
		if err := u.builder.Check(tool); err != nil {
			return err
		}
	}
	return nil
}

// PrepareToolCallInput is a call as the harness sent it.
type PrepareToolCallInput struct {
	Tool      entities.ToolDefinition
	Arguments json.RawMessage
}

// PrepareToolCallUseCase turns a call into the argument vector of its command.
type PrepareToolCallUseCase struct {
	builder policies.ToolCommandBuilder
}

// NewPrepareToolCallUseCase creates the use case.
func NewPrepareToolCallUseCase() *PrepareToolCallUseCase {
	return &PrepareToolCallUseCase{}
}

// Execute checks the arguments against the parameters and builds the command.
func (u *PrepareToolCallUseCase) Execute(input PrepareToolCallInput) ([]string, error) {
	arguments, err := u.decode(input)
	if err != nil {
		return nil, err
	}
	values, err := u.builder.Values(input.Tool, arguments)
	if err != nil {
		return nil, err
	}
	return u.builder.Build(input.Tool, values), nil
}

func (u *PrepareToolCallUseCase) decode(input PrepareToolCallInput) (map[string]json.RawMessage, error) {
	arguments := map[string]json.RawMessage{}
	if len(input.Arguments) == 0 || string(input.Arguments) == "null" {
		return arguments, nil
	}
	if err := json.Unmarshal(input.Arguments, &arguments); err != nil {
		return nil, domainerrors.New(domainerrors.ToolArgumentInvalid, input.Tool.Name+": the arguments are not a JSON object")
	}
	return arguments, nil
}
