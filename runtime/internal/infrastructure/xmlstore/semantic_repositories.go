package xmlstore

import (
	"context"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	schemaCatalogPath  = "schemas/catalog.xml"
	collectionsPath    = "semantic/collections.xml"
	referenceRulesPath = "semantic/references.xml"
)

type schemaCatalogModel struct {
	Schemas []struct {
		Root      string `xml:"root,attr"`
		Path      string `xml:"path,attr"`
		Attribute string `xml:"attribute,attr"`
		Value     string `xml:"value,attr"`
	} `xml:"schema"`
}

type collectionsModel struct {
	Collections []struct {
		ID          string `xml:"id,attr"`
		Scope       string `xml:"scope,attr"`
		Pattern     string `xml:"pattern,attr"`
		Format      string `xml:"format,attr"`
		Description string `xml:",chardata"`
	} `xml:"collection"`
}

type referenceRulesModel struct {
	Targets []struct {
		ID         string `xml:"id,attr"`
		Collection string `xml:"collection,attr"`
		Select     string `xml:"select,attr"`
	} `xml:"target"`
	Rules []struct {
		ID         string `xml:"id,attr"`
		Collection string `xml:"collection,attr"`
		Select     string `xml:"select,attr"`
		Target     string `xml:"target,attr"`
		Message    string `xml:",chardata"`
	} `xml:"rule"`
}

// SemanticRepository loads the schema catalog, the collections and the reference rules.
type SemanticRepository struct {
	resources interfaces.ResourceStore
}

// NewSemanticRepository creates the repository over the plugin resources.
func NewSemanticRepository(resources interfaces.ResourceStore) *SemanticRepository {
	return &SemanticRepository{resources: resources}
}

// SchemaCatalogRepository adapts the semantic repository to the schema catalog port.
type SchemaCatalogRepository struct{ *SemanticRepository }

// CollectionRepository adapts the semantic repository to the collection port.
type CollectionRepository struct{ *SemanticRepository }

// ReferenceRuleRepository adapts the semantic repository to the reference rule port.
type ReferenceRuleRepository struct{ *SemanticRepository }

// Load returns the schema catalog.
func (r SchemaCatalogRepository) Load(ctx context.Context) (entities.SchemaCatalog, error) {
	model := schemaCatalogModel{}
	if err := r.decode(ctx, schemaCatalogPath, &model); err != nil {
		return entities.SchemaCatalog{}, err
	}
	catalog := entities.SchemaCatalog{}
	for _, schema := range model.Schemas {
		catalog.Bindings = append(catalog.Bindings, entities.SchemaBinding{Root: schema.Root, Attribute: schema.Attribute, Value: schema.Value, Path: schema.Path})
	}
	return catalog, nil
}

// Load returns the collection registry.
func (r CollectionRepository) Load(ctx context.Context) (entities.CollectionSet, error) {
	model := collectionsModel{}
	if err := r.decode(ctx, collectionsPath, &model); err != nil {
		return entities.CollectionSet{}, err
	}
	set := entities.CollectionSet{}
	for _, collection := range model.Collections {
		set.Collections = append(set.Collections, entities.Collection{
			ID:          collection.ID,
			Scope:       entities.CollectionScope(collection.Scope),
			Pattern:     collection.Pattern,
			Format:      formatOrDefault(collection.Format),
			Description: strings.TrimSpace(collection.Description),
		})
	}
	return set, nil
}

// Load returns the reference rules.
func (r ReferenceRuleRepository) Load(ctx context.Context) (entities.ReferenceRuleSet, error) {
	model := referenceRulesModel{}
	if err := r.decode(ctx, referenceRulesPath, &model); err != nil {
		return entities.ReferenceRuleSet{}, err
	}
	set := entities.ReferenceRuleSet{}
	for _, target := range model.Targets {
		set.Targets = append(set.Targets, entities.ReferenceTarget{ID: target.ID, Collection: target.Collection, Select: target.Select})
	}
	for _, rule := range model.Rules {
		set.Rules = append(set.Rules, entities.ReferenceRule{ID: rule.ID, Collection: rule.Collection, Select: rule.Select, Target: rule.Target, Message: strings.TrimSpace(rule.Message)})
	}
	return set, nil
}

func (r *SemanticRepository) decode(ctx context.Context, path string, model interface{ isModel() }) error {
	content, err := r.resources.Read(ctx, path)
	if err != nil {
		return err
	}
	decoder, err := secureDecoder(path, content)
	if err != nil {
		return err
	}
	if err := decoder.Decode(model); err != nil {
		return domainerrors.Wrap(domainerrors.XMLMalformed, err, path+": "+err.Error())
	}
	return nil
}

func (*schemaCatalogModel) isModel()  {}
func (*collectionsModel) isModel()    {}
func (*referenceRulesModel) isModel() {}

func formatOrDefault(format string) string {
	if format == "" {
		return entities.FormatXML
	}
	return format
}
