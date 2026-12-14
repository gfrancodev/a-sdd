// Package index holds the adapters of the knowledge context: the skill registry, the index
// file of the plugin and the writer that stores a generated index in a plugin root.
package index

import (
	"bytes"
	"encoding/xml"
	"strings"

	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

var doctypeMarker = []byte("<!DOCTYPE")

// documentModel lists the models this package decodes.
type documentModel interface {
	skillRegistryModel | indexModel
}

// decode reads a document into a model. Document type declarations are refused, so no entity
// is ever expanded.
func decode[T documentModel](label string, content []byte, model *T) error {
	if bytes.Contains(content, doctypeMarker) {
		return domainerrors.New(domainerrors.XMLDoctypeForbidden, label)
	}
	decoder := xml.NewDecoder(bytes.NewReader(content))
	decoder.Strict = true
	if err := decoder.Decode(model); err != nil {
		return domainerrors.Wrap(domainerrors.XMLMalformed, err, label+": "+err.Error())
	}
	return nil
}

// singleLine collapses every run of white space of a text into one space.
func singleLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}
