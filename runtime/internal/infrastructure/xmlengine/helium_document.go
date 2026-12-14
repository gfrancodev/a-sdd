// Package xmlengine implements the XML engine port on top of the helium toolkit.
package xmlengine

import "github.com/lestrrat-go/helium"

// heliumDocument is the engine handle of a parsed document.
type heliumDocument struct {
	label      string
	lineOffset int
	tree       *helium.Document
}

func (d *heliumDocument) Label() string { return d.label }

func (d *heliumDocument) RootName() string {
	return d.tree.DocumentElement().LocalName()
}

func (d *heliumDocument) RootNamespace() string {
	return d.tree.DocumentElement().URI()
}

func (d *heliumDocument) RootAttribute(name string) (string, bool) {
	return d.tree.DocumentElement().GetAttribute(name)
}
