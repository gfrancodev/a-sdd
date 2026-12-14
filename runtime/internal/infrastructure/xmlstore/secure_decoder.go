// Package xmlstore maps XML documents of the plugin and of the project to domain entities.
package xmlstore

import (
	"bytes"
	"encoding/xml"

	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

var doctypeMarker = []byte("<!DOCTYPE")

// secureDecoder returns a strict decoder and refuses document type declarations.
func secureDecoder(label string, content []byte) (*xml.Decoder, error) {
	if bytes.Contains(content, doctypeMarker) {
		return nil, domainerrors.New(domainerrors.XMLDoctypeForbidden, label)
	}
	decoder := xml.NewDecoder(bytes.NewReader(content))
	decoder.Strict = true
	return decoder, nil
}
