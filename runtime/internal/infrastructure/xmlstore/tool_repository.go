package xmlstore

import (
	"context"
	"encoding/xml"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const toolRegistryPath = "registries/tools.xml"

type toolRegistryModel struct {
	modelMarker
	XMLName xml.Name `xml:"tool-registry"`
	Tools   []struct {
		Name        string `xml:"name,attr"`
		Mutating    bool   `xml:"mutating,attr"`
		Description string `xml:"description"`
		Parameters  []struct {
			Name        string `xml:"name,attr"`
			Type        string `xml:"type,attr"`
			Required    bool   `xml:"required,attr"`
			Options     string `xml:"options,attr"`
			Description string `xml:",chardata"`
		} `xml:"parameter"`
		Arguments []struct {
			When string `xml:"when,attr"`
			Text string `xml:",chardata"`
		} `xml:"run>arg"`
	} `xml:"tool"`
}

// ToolRepository reads registries/tools.xml from the plugin sources.
type ToolRepository struct {
	resources interfaces.ResourceStore
}

// NewToolRepository creates the repository.
func NewToolRepository(resources interfaces.ResourceStore) *ToolRepository {
	return &ToolRepository{resources: resources}
}

// Tools returns the tools of the registry in the order they are declared.
func (r *ToolRepository) Tools(ctx context.Context) ([]entities.ToolDefinition, error) {
	model := &toolRegistryModel{}
	if err := decodeResource(ctx, r.resources, toolRegistryPath, model); err != nil {
		return nil, err
	}
	tools := []entities.ToolDefinition{}
	for _, tool := range model.Tools {
		definition := entities.ToolDefinition{Name: tool.Name, Description: clean(tool.Description), Mutating: tool.Mutating}
		for _, parameter := range tool.Parameters {
			definition.Parameters = append(definition.Parameters, entities.ToolParameter{Name: parameter.Name, Type: parameter.Type, Required: parameter.Required, Options: strings.Fields(parameter.Options), Description: clean(parameter.Description)})
		}
		for _, argument := range tool.Arguments {
			definition.Arguments = append(definition.Arguments, entities.ToolArgument{Text: strings.TrimSpace(argument.Text), When: argument.When})
		}
		tools = append(tools, definition)
	}
	return tools, nil
}
