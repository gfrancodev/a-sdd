package index

import (
	"bytes"
	"context"
	"encoding/xml"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	indexHeader  = "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<index id=\"index\" version=\"1.0\">\n"
	indexFooter  = "\n</index>\n"
	indexVersion = "1.0"
)

type indexModel struct {
	Resources []indexResourceModel `xml:"resource"`
}

type indexResourceModel struct {
	ID           string   `xml:"id,attr"`
	Path         string   `xml:"path,attr"`
	Kind         string   `xml:"kind,attr"`
	Loading      string   `xml:"loading,attr"`
	Description  string   `xml:"description"`
	Keywords     []string `xml:"keywords>keyword"`
	Capabilities []string `xml:"capabilities>capability"`
}

// DocumentRepository reads the index file of the plugin and renders a generated one.
type DocumentRepository struct {
	resources interfaces.ResourceStore
}

// NewDocumentRepository creates the repository over the plugin resources.
func NewDocumentRepository(resources interfaces.ResourceStore) *DocumentRepository {
	return &DocumentRepository{resources: resources}
}

// Path returns the path of the index file from the plugin root.
func (*DocumentRepository) Path() string { return policies.IndexPath }

// Read returns the content and the resources of the index file. The flag is false when the
// plugin has no index file.
func (r *DocumentRepository) Read(ctx context.Context) ([]byte, []entities.IndexResource, bool, error) {
	if !r.resources.Exists(ctx, policies.IndexPath) {
		return nil, nil, false, nil
	}
	content, err := r.resources.Read(ctx, policies.IndexPath)
	if err != nil {
		return nil, nil, false, err
	}
	model := indexModel{}
	if err := decode(policies.IndexPath, content, &model); err != nil {
		return content, nil, true, err
	}
	resources := make([]entities.IndexResource, 0, len(model.Resources))
	for _, resource := range model.Resources {
		resources = append(resources, entities.IndexResource{
			ID:           resource.ID,
			Path:         resource.Path,
			Kind:         resource.Kind,
			Loading:      resource.Loading,
			Description:  singleLine(resource.Description),
			Keywords:     trimmed(resource.Keywords),
			Capabilities: trimmed(resource.Capabilities),
		})
	}
	return content, resources, true, nil
}

// Render writes the resources as the index file. The same resources always give the same bytes.
func (*DocumentRepository) Render(_ context.Context, resources []entities.IndexResource) ([]byte, error) {
	buffer := &bytes.Buffer{}
	buffer.WriteString(indexHeader)
	for _, resource := range resources {
		buffer.WriteString("\n  <resource")
		for _, attribute := range [][2]string{{"id", resource.ID}, {"path", resource.Path}, {"kind", resource.Kind}, {"loading", resource.Loading}} {
			buffer.WriteString(" " + attribute[0] + "=\"")
			if err := xml.EscapeText(buffer, []byte(attribute[1])); err != nil {
				return nil, domainerrors.Wrap(domainerrors.XMLSerializationFailed, err, policies.IndexPath)
			}
			buffer.WriteString("\"")
		}
		if resource.Description == "" && len(resource.Keywords) == 0 && len(resource.Capabilities) == 0 {
			buffer.WriteString("/>\n")
			continue
		}
		buffer.WriteString(">\n")
		if err := element(buffer, "description", resource.Description); err != nil {
			return nil, err
		}
		if err := list(buffer, "keywords", "keyword", resource.Keywords); err != nil {
			return nil, err
		}
		if err := list(buffer, "capabilities", "capability", resource.Capabilities); err != nil {
			return nil, err
		}
		buffer.WriteString("  </resource>\n")
	}
	buffer.WriteString(indexFooter)
	return buffer.Bytes(), nil
}

func element(buffer *bytes.Buffer, name string, text string) error {
	if text == "" {
		return nil
	}
	buffer.WriteString("    <" + name + ">")
	if err := xml.EscapeText(buffer, []byte(text)); err != nil {
		return domainerrors.Wrap(domainerrors.XMLSerializationFailed, err, policies.IndexPath)
	}
	buffer.WriteString("</" + name + ">\n")
	return nil
}

func list(buffer *bytes.Buffer, name string, item string, values []string) error {
	if len(values) == 0 {
		return nil
	}
	buffer.WriteString("    <" + name + ">")
	for _, value := range values {
		buffer.WriteString("<" + item + ">")
		if err := xml.EscapeText(buffer, []byte(value)); err != nil {
			return domainerrors.Wrap(domainerrors.XMLSerializationFailed, err, policies.IndexPath)
		}
		buffer.WriteString("</" + item + ">")
	}
	buffer.WriteString("</" + name + ">\n")
	return nil
}
