package entities

// Scopes of the documents the studio can open.
const (
	StudioScopeProject = "project"
	StudioScopePlugin  = "plugin"
)

// StudioDocument is one document the studio can open.
type StudioDocument struct {
	Scope  string
	Path   string
	Root   string
	ID     string
	Title  string
	Demand string
	// Artifact is the kind of record of the artifact registry the document is, for the project scope.
	Artifact string
}

// GlossaryAttribute is one attribute of an element of the vocabulary.
type GlossaryAttribute struct {
	Name        string
	Type        string
	Required    bool
	Description string
}

// GlossaryEntry is the definition of one element or one concept of the vocabulary.
type GlossaryEntry struct {
	Name       string
	Category   string
	Context    []string
	Definition string
	Semantics  string
	Evaluation string
	Attributes []GlossaryAttribute
}

// Glossary is the vocabulary of the plugin.
type Glossary struct {
	Elements []GlossaryEntry
	Concepts []GlossaryEntry
}

// StudioRenderer maps an element to the component that shows it.
type StudioRenderer struct {
	Element   string
	Component string
	View      string
}

// StudioRenderers is the renderer registry with its fallback.
type StudioRenderers struct {
	Renderers []StudioRenderer
	Fallback  string
}
