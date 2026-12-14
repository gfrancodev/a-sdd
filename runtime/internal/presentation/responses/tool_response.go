package responses

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// ToolSchemaItems describes the items of a list parameter.
type ToolSchemaItems struct {
	Type string `json:"type"`
}

// ToolSchemaProperty describes one parameter in JSON Schema.
type ToolSchemaProperty struct {
	Type        string           `json:"type"`
	Description string           `json:"description,omitempty"`
	Enum        []string         `json:"enum,omitempty"`
	Items       *ToolSchemaItems `json:"items,omitempty"`
}

// ToolInputSchema is the JSON Schema of the arguments of a tool.
type ToolInputSchema struct {
	Type                 string                        `json:"type"`
	Properties           map[string]ToolSchemaProperty `json:"properties"`
	Required             []string                      `json:"required,omitempty"`
	AdditionalProperties bool                          `json:"additionalProperties"`
}

// ToolResponse is one tool as asdd mcp tools lists it.
type ToolResponse struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Mutating    bool            `json:"mutating"`
	InputSchema ToolInputSchema `json:"input_schema"`
	Command     []string        `json:"command"`
}

// ToolListResponse is the whole registry.
type ToolListResponse struct {
	Tools []ToolResponse `json:"tools"`
}

// ToolMapper writes tools for the harness and for the command line.
type ToolMapper struct{}

var toolSchemaProperties = map[string]func(entities.ToolParameter) ToolSchemaProperty{
	entities.ToolTypeString: func(parameter entities.ToolParameter) ToolSchemaProperty {
		return ToolSchemaProperty{Type: "string", Description: parameter.Description}
	},
	entities.ToolTypeInteger: func(parameter entities.ToolParameter) ToolSchemaProperty {
		return ToolSchemaProperty{Type: "integer", Description: parameter.Description}
	},
	entities.ToolTypeBoolean: func(parameter entities.ToolParameter) ToolSchemaProperty {
		return ToolSchemaProperty{Type: "boolean", Description: parameter.Description}
	},
	entities.ToolTypeList: func(parameter entities.ToolParameter) ToolSchemaProperty {
		return ToolSchemaProperty{Type: "array", Description: parameter.Description, Items: &ToolSchemaItems{Type: "string"}}
	},
	entities.ToolTypeEnum: func(parameter entities.ToolParameter) ToolSchemaProperty {
		return ToolSchemaProperty{Type: "string", Description: parameter.Description, Enum: parameter.Options}
	},
}

// ToInputSchema writes the JSON Schema of the arguments of a tool.
func (ToolMapper) ToInputSchema(tool entities.ToolDefinition) ToolInputSchema {
	schema := ToolInputSchema{Type: "object", Properties: map[string]ToolSchemaProperty{}}
	for _, parameter := range tool.Parameters {
		schema.Properties[parameter.Name] = toolSchemaProperties[parameter.Type](parameter)
		if parameter.Required {
			schema.Required = append(schema.Required, parameter.Name)
		}
	}
	return schema
}

// ToRawSchema writes the input schema as the JSON the protocol carries.
func (m ToolMapper) ToRawSchema(tool entities.ToolDefinition) (json.RawMessage, error) {
	return json.Marshal(m.ToInputSchema(tool))
}

// ToList writes the registry with the command each tool runs.
func (m ToolMapper) ToList(tools []entities.ToolDefinition) ToolListResponse {
	response := ToolListResponse{Tools: []ToolResponse{}}
	for _, tool := range tools {
		command := []string{}
		for _, argument := range tool.Arguments {
			command = append(command, argument.Text)
		}
		response.Tools = append(response.Tools, ToolResponse{Name: tool.Name, Description: tool.Description, Mutating: tool.Mutating, InputSchema: m.ToInputSchema(tool), Command: command})
	}
	return response
}

// Lines writes one line for each tool: its name, whether it changes state and its command.
func (r ToolListResponse) Lines() []string {
	lines := []string{fmt.Sprintf("%d tools", len(r.Tools))}
	effects := map[bool]string{true: "changes", false: "reads"}
	for _, tool := range r.Tools {
		lines = append(lines, fmt.Sprintf("  %-26s %-8s asdd %s", tool.Name, effects[tool.Mutating], strings.Join(tool.Command, " ")))
	}
	return lines
}
