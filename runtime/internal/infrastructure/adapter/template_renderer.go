package adapter

import (
	"bytes"
	"context"
	"encoding/json"
	"sync"

	"github.com/flosch/pongo2/v6"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	templateSetName   = "a-sdd-adapters"
	templateOpening   = "{% autoescape off %}"
	templateClosing   = "{% endautoescape %}"
	quotedFilter      = "quoted"
	fileReadingTag    = "ssi"
	templateNoContent = ""
)

var registerFilters sync.Once

// PongoTemplateRenderer renders the templates of the adapters with pongo2. Templates write
// JSON, TOML, YAML and Markdown, so the HTML escaping of pongo2 is off inside them and
// the quoted filter writes a text as one escaped string literal.
type PongoTemplateRenderer struct {
	resources interfaces.ResourceStore
	templates *pongo2.TemplateSet
}

// NewPongoTemplateRenderer creates the renderer over the plugin resources.
func NewPongoTemplateRenderer(resources interfaces.ResourceStore) *PongoTemplateRenderer {
	registerFilters.Do(registerQuotedFilter)
	templates := pongo2.NewSet(templateSetName, pongo2.NewFSLoader(resources.FileSystem()))
	_ = templates.BanTag(fileReadingTag)
	return &PongoTemplateRenderer{resources: resources, templates: templates}
}

// Render returns the rendered content of one template of the plugin.
func (r *PongoTemplateRenderer) Render(ctx context.Context, templatePath string, values entities.AdapterTemplateContext) ([]byte, error) {
	source, err := r.resources.Read(ctx, templatePath)
	if err != nil {
		return nil, err
	}
	template, err := r.templates.FromBytes(bytes.Join([][]byte{[]byte(templateOpening), source, []byte(templateClosing)}, nil))
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.PackageFailed, err, templatePath+": "+err.Error())
	}
	rendered, err := template.ExecuteBytes(pongo2.Context{
		"plugin": values.Plugin, "runtime": values.Runtime, "skill": values.Skill,
		"agent": values.Agent, "harness": values.Harness, "events": values.Events,
	})
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.PackageFailed, err, templatePath+": "+err.Error())
	}
	return rendered, nil
}

func registerQuotedFilter() {
	if pongo2.FilterExists(quotedFilter) {
		return
	}
	_ = pongo2.RegisterFilter(quotedFilter, quoted)
}

// quoted writes a text as a double quoted string literal with JSON escapes. The same
// literal is a valid TOML basic string and a valid YAML double quoted scalar.
func quoted(input *pongo2.Value, _ *pongo2.Value) (*pongo2.Value, *pongo2.Error) {
	buffer := &bytes.Buffer{}
	encoder := json.NewEncoder(buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(input.String()); err != nil {
		return pongo2.AsSafeValue(templateNoContent), &pongo2.Error{Sender: "filter:" + quotedFilter, OrigError: err}
	}
	return pongo2.AsSafeValue(string(bytes.TrimSpace(buffer.Bytes()))), nil
}
