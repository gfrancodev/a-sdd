package queryengine

import (
	"bytes"
	"context"
	"encoding/xml"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// RegistryPath is the path of the query registry from the plugin root.
const RegistryPath = "semantic/queries.xml"

var doctypeMarker = []byte("<!DOCTYPE")

type registryModel struct {
	Queries []queryModel `xml:"query"`
}

type queryModel struct {
	ID          string           `xml:"id,attr"`
	Collection  string           `xml:"collection,attr"`
	Scope       string           `xml:"scope,attr"`
	Limit       int              `xml:"limit,attr"`
	Tags        string           `xml:"tags,attr"`
	Description string           `xml:"description"`
	Parameters  []parameterModel `xml:"parameter"`
	Bindings    []bindingModel   `xml:"bind"`
	Expression  string           `xml:"expression"`
}

type parameterModel struct {
	Name        string  `xml:"name,attr"`
	Type        string  `xml:"type,attr"`
	Required    bool    `xml:"required,attr"`
	Default     *string `xml:"default,attr"`
	Pattern     string  `xml:"pattern,attr"`
	Description string  `xml:",chardata"`
}

type bindingModel struct {
	Variable   string `xml:"variable,attr"`
	Collection string `xml:"collection,attr"`
}

// RegistryRepository reads the query registry from the plugin resources.
type RegistryRepository struct {
	resources interfaces.ResourceStore
}

// NewRegistryRepository creates the repository over the plugin resources.
func NewRegistryRepository(resources interfaces.ResourceStore) *RegistryRepository {
	return &RegistryRepository{resources: resources}
}

// Load returns every registered query. Document type declarations are refused.
func (r *RegistryRepository) Load(ctx context.Context) (entities.QueryRegistry, error) {
	content, err := r.resources.Read(ctx, RegistryPath)
	if err != nil {
		return entities.QueryRegistry{}, err
	}
	if bytes.Contains(content, doctypeMarker) {
		return entities.QueryRegistry{}, domainerrors.New(domainerrors.XMLDoctypeForbidden, RegistryPath)
	}
	decoder := xml.NewDecoder(bytes.NewReader(content))
	decoder.Strict = true
	model := registryModel{}
	if err := decoder.Decode(&model); err != nil {
		return entities.QueryRegistry{}, domainerrors.Wrap(domainerrors.XMLMalformed, err, RegistryPath+": "+err.Error())
	}
	registry := entities.QueryRegistry{Queries: make([]entities.QueryDefinition, 0, len(model.Queries))}
	for _, query := range model.Queries {
		registry.Queries = append(registry.Queries, r.definition(query))
	}
	return registry, nil
}

func (r *RegistryRepository) definition(query queryModel) entities.QueryDefinition {
	definition := entities.QueryDefinition{
		ID:          query.ID,
		Collection:  query.Collection,
		Scope:       entities.CollectionScope(query.Scope),
		Description: singleLine(query.Description),
		Tags:        strings.Fields(query.Tags),
		Limit:       query.Limit,
		Parameters:  make([]entities.QueryParameter, 0, len(query.Parameters)),
		Bindings:    make([]entities.QueryBinding, 0, len(query.Bindings)),
		Expression:  strings.TrimSpace(query.Expression),
	}
	for _, parameter := range query.Parameters {
		definition.Parameters = append(definition.Parameters, r.parameter(parameter))
	}
	for _, binding := range query.Bindings {
		definition.Bindings = append(definition.Bindings, entities.QueryBinding{Variable: binding.Variable, Collection: binding.Collection})
	}
	return definition
}

func (*RegistryRepository) parameter(model parameterModel) entities.QueryParameter {
	parameter := entities.QueryParameter{
		Name:        model.Name,
		Type:        entities.QueryParameterType(model.Type),
		Required:    model.Required,
		Pattern:     model.Pattern,
		Description: singleLine(model.Description),
	}
	if parameter.Type == "" {
		parameter.Type = entities.QueryParameterString
	}
	if model.Default != nil {
		parameter.Default = *model.Default
		parameter.HasDefault = true
	}
	return parameter
}

// singleLine collapses every run of white space of a text into one space.
func singleLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}
