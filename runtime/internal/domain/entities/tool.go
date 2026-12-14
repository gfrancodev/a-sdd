package entities

// Types a parameter of a tool can have.
const (
	ToolTypeString  = "string"
	ToolTypeInteger = "integer"
	ToolTypeBoolean = "boolean"
	ToolTypeList    = "list"
	ToolTypeEnum    = "enum"
)

// ToolParameter is one parameter a tool accepts.
type ToolParameter struct {
	Name        string
	Type        string
	Required    bool
	Options     []string
	Description string
}

// ToolArgument is one argument of the command of a tool, as a template.
type ToolArgument struct {
	Text string
	When string
}

// ToolDefinition is one tool of the registry: what it is, what it accepts and the command that
// answers it.
type ToolDefinition struct {
	Name        string
	Description string
	Mutating    bool
	Parameters  []ToolParameter
	Arguments   []ToolArgument
}

// Parameter returns the parameter of the given name.
func (d ToolDefinition) Parameter(name string) (ToolParameter, bool) {
	for _, parameter := range d.Parameters {
		if parameter.Name == name {
			return parameter, true
		}
	}
	return ToolParameter{}, false
}

// ToolValues are the values of a call, already checked against their types: every value is a
// list of texts, a boolean that is false and an absent parameter have no entry.
type ToolValues map[string][]string
