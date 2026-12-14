package xmlstore

import (
	"bytes"
	"context"
	"encoding/xml"

	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	xmlHeader   = "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n"
	xmlIndent   = "  "
	lineFeed    = "\n"
	noXMLPrefix = ""
)

func decodeResource(ctx context.Context, resources interfaces.ResourceStore, path string, model xmlModel) error {
	content, err := resources.Read(ctx, path)
	if err != nil {
		return err
	}
	return decodeContent(path, content, model)
}

func decodeContent(label string, content []byte, model xmlModel) error {
	decoder, err := secureDecoder(label, content)
	if err != nil {
		return err
	}
	if err := decoder.Decode(model); err != nil {
		return domainerrors.Wrap(domainerrors.XMLMalformed, err, label+": "+err.Error())
	}
	return nil
}

func encodeDocument(label string, model xmlModel) ([]byte, error) {
	buffer := bytes.NewBufferString(xmlHeader)
	encoder := xml.NewEncoder(buffer)
	encoder.Indent(noXMLPrefix, xmlIndent)
	if err := encoder.Encode(model); err != nil {
		return nil, domainerrors.Wrap(domainerrors.XMLSerializationFailed, err, label)
	}
	buffer.WriteString(lineFeed)
	return buffer.Bytes(), nil
}
