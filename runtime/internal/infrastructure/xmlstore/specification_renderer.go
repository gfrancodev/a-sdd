package xmlstore

import (
	"context"

	"github.com/flosch/pongo2/v6"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	specificationTemplateSet    = "specifications"
	specificationMasterTemplate = "templates/specifications/master.xml.jinja"
	specificationTaskTemplate   = "templates/specifications/task.xml.jinja"
	specificationTemplateValue  = "specification"
)

// SpecificationRenderer renders specification skeletons from the templates of the plugin.
// Values are escaped by the template engine, so text of a demand cannot break the document.
type SpecificationRenderer struct {
	resources interfaces.ResourceStore
}

// NewSpecificationRenderer creates the renderer over the plugin resources.
func NewSpecificationRenderer(resources interfaces.ResourceStore) *SpecificationRenderer {
	return &SpecificationRenderer{resources: resources}
}

// Master renders the skeleton of a master specification.
func (r *SpecificationRenderer) Master(_ context.Context, draft entities.MasterSpecificationDraft) ([]byte, error) {
	return r.render(specificationMasterTemplate, pongo2.Context{specificationTemplateValue: draft})
}

// Task renders the skeleton of a task specification.
func (r *SpecificationRenderer) Task(_ context.Context, draft entities.TaskSpecificationDraft) ([]byte, error) {
	return r.render(specificationTaskTemplate, pongo2.Context{specificationTemplateValue: draft})
}

func (r *SpecificationRenderer) render(name string, values pongo2.Context) ([]byte, error) {
	set := pongo2.NewSet(specificationTemplateSet, pongo2.NewFSLoader(r.resources.FileSystem()))
	set.Options.TrimBlocks, set.Options.LStripBlocks = true, true
	template, err := set.FromFile(name)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.TemplateInvalid, err, name+": "+err.Error())
	}
	content, err := template.ExecuteBytes(values)
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.TemplateInvalid, err, name+": "+err.Error())
	}
	return content, nil
}
