package entities

// DocumentSource is the raw content of an XML document before parsing.
// LineOffset is the number of lines that precede the XML inside its file,
// as happens with the frontmatter of skill and agent files.
type DocumentSource struct {
	Label      string
	Content    []byte
	LineOffset int
}

// XMLAttribute is one attribute of an element returned by a query.
type XMLAttribute struct {
	Name  string
	Value string
}

// XMLItem is one item of an XPath result: a node or an atomic value.
type XMLItem struct {
	Kind       string
	Name       string
	Value      string
	Markup     string
	Line       int
	Source     string
	Attributes []XMLAttribute
}

// Attribute returns the value of an attribute of the item.
func (i XMLItem) Attribute(name string) (string, bool) {
	for _, attribute := range i.Attributes {
		if attribute.Name == name {
			return attribute.Value, true
		}
	}
	return "", false
}

// Frontmatter is the native header of a skill or agent file.
type Frontmatter struct {
	Name        string
	Description string
	Keys        []string
}
