package policies

import (
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

const (
	toolEndOfFlags       = "--"
	toolFlagPrefix       = "-"
	toolFlagAssignment   = "="
	toolMaximumValue     = 4 << 10
	toolMaximumListItems = 64
)

var toolPlaceholder = regexp.MustCompile(`\{([a-z_]+)\}`)

// ToolCommandBuilder turns a call of a tool into the argument vector of its command. The rules
// that keep a value from ever becoming a flag are checked on the definition, before any call.
type ToolCommandBuilder struct{}

// Check refuses a definition whose templates could let a value change the command: a placeholder
// stands alone only after the end of the flags or for an enum, and anywhere else it ends a flag
// of the form --name=.
func (b ToolCommandBuilder) Check(tool entities.ToolDefinition) error {
	if err := b.checkParameters(tool); err != nil {
		return err
	}
	afterFlags := false
	for _, argument := range tool.Arguments {
		if err := b.checkArgument(tool, argument, afterFlags); err != nil {
			return err
		}
		afterFlags = afterFlags || argument.Text == toolEndOfFlags
	}
	return nil
}

// Values checks the arguments of a call against the parameters and returns them as texts.
func (b ToolCommandBuilder) Values(tool entities.ToolDefinition, arguments map[string]json.RawMessage) (entities.ToolValues, error) {
	values := entities.ToolValues{}
	for name := range arguments {
		if _, declared := tool.Parameter(name); !declared {
			return nil, domainerrors.New(domainerrors.ToolArgumentInvalid, tool.Name+": "+name+" is not a parameter of the tool")
		}
	}
	for _, parameter := range tool.Parameters {
		texts, err := b.value(tool, parameter, arguments[parameter.Name])
		if err != nil {
			return nil, err
		}
		if len(texts) > 0 {
			values[parameter.Name] = texts
		}
	}
	return values, nil
}

// Build writes the argument vector of the command, without the program name.
func (b ToolCommandBuilder) Build(tool entities.ToolDefinition, values entities.ToolValues) []string {
	command := []string{}
	for _, argument := range tool.Arguments {
		if argument.When != "" && len(values[argument.When]) == 0 {
			continue
		}
		command = append(command, b.expand(argument.Text, values)...)
	}
	return command
}

func (ToolCommandBuilder) checkParameters(tool entities.ToolDefinition) error {
	seen := map[string]bool{}
	for _, parameter := range tool.Parameters {
		if seen[parameter.Name] {
			return domainerrors.New(domainerrors.ToolDefinitionInvalid, tool.Name+": "+parameter.Name+" is declared twice")
		}
		seen[parameter.Name] = true
		if _, known := toolParsers[parameter.Type]; !known {
			return domainerrors.New(domainerrors.ToolDefinitionInvalid, tool.Name+": "+parameter.Name+" has the unknown type "+parameter.Type)
		}
		if parameter.Type == entities.ToolTypeEnum && len(parameter.Options) == 0 {
			return domainerrors.New(domainerrors.ToolDefinitionInvalid, tool.Name+": the enum "+parameter.Name+" has no options")
		}
		for _, option := range parameter.Options {
			if option == "" || strings.HasPrefix(option, toolFlagPrefix) {
				return domainerrors.New(domainerrors.ToolDefinitionInvalid, tool.Name+": the option "+option+" of "+parameter.Name+" could be read as a flag")
			}
		}
	}
	return nil
}

func (b ToolCommandBuilder) checkArgument(tool entities.ToolDefinition, argument entities.ToolArgument, afterFlags bool) error {
	if argument.When != "" {
		if _, declared := tool.Parameter(argument.When); !declared {
			return domainerrors.New(domainerrors.ToolDefinitionInvalid, tool.Name+": when names "+argument.When+", which is not a parameter")
		}
	}
	found := toolPlaceholder.FindAllStringSubmatchIndex(argument.Text, -1)
	if len(found) == 0 {
		return nil
	}
	if len(found) > 1 || found[0][1] != len(argument.Text) {
		return domainerrors.New(domainerrors.ToolDefinitionInvalid, tool.Name+": "+argument.Text+" must hold one placeholder, at its end")
	}
	name := argument.Text[found[0][2]:found[0][3]]
	parameter, declared := tool.Parameter(name)
	if !declared {
		return domainerrors.New(domainerrors.ToolDefinitionInvalid, tool.Name+": "+argument.Text+" names "+name+", which is not a parameter")
	}
	prefix := argument.Text[:found[0][0]]
	if prefix == "" {
		return b.checkStandalone(tool, parameter, afterFlags)
	}
	if !strings.HasPrefix(prefix, toolFlagPrefix) || !strings.HasSuffix(prefix, toolFlagAssignment) {
		return domainerrors.New(domainerrors.ToolDefinitionInvalid, tool.Name+": "+argument.Text+" must be a flag of the form --name={value}")
	}
	return nil
}

func (ToolCommandBuilder) checkStandalone(tool entities.ToolDefinition, parameter entities.ToolParameter, afterFlags bool) error {
	if afterFlags || parameter.Type == entities.ToolTypeEnum {
		return nil
	}
	return domainerrors.New(domainerrors.ToolDefinitionInvalid, tool.Name+": {"+parameter.Name+"} stands alone before the end of the flags, so a value could become a flag")
}

func (ToolCommandBuilder) value(tool entities.ToolDefinition, parameter entities.ToolParameter, raw json.RawMessage) ([]string, error) {
	if len(raw) == 0 || string(raw) == "null" {
		if parameter.Required {
			return nil, domainerrors.New(domainerrors.ToolArgumentInvalid, tool.Name+": "+parameter.Name+" is required")
		}
		return nil, nil
	}
	texts, err := toolParsers[parameter.Type](parameter, raw)
	if err != nil {
		return nil, domainerrors.New(domainerrors.ToolArgumentInvalid, tool.Name+": "+parameter.Name+" "+err.Error())
	}
	if parameter.Required && len(texts) == 0 {
		return nil, domainerrors.New(domainerrors.ToolArgumentInvalid, tool.Name+": "+parameter.Name+" is required")
	}
	return texts, nil
}

func (ToolCommandBuilder) expand(text string, values entities.ToolValues) []string {
	found := toolPlaceholder.FindStringSubmatchIndex(text)
	if found == nil {
		return []string{text}
	}
	prefix := text[:found[0]]
	expanded := []string{}
	for _, value := range values[text[found[2]:found[3]]] {
		expanded = append(expanded, prefix+value)
	}
	return expanded
}

// toolParsers read one value of each type. A boolean that is false yields nothing, so an argument
// it guards is not passed.
var toolParsers = map[string]func(entities.ToolParameter, json.RawMessage) ([]string, error){
	entities.ToolTypeString:  parseToolString,
	entities.ToolTypeInteger: parseToolInteger,
	entities.ToolTypeBoolean: parseToolBoolean,
	entities.ToolTypeList:    parseToolList,
	entities.ToolTypeEnum:    parseToolEnum,
}

type toolValueError string

func (e toolValueError) Error() string { return string(e) }

func parseToolString(_ entities.ToolParameter, raw json.RawMessage) ([]string, error) {
	text := ""
	if err := json.Unmarshal(raw, &text); err != nil {
		return nil, toolValueError("must be a text")
	}
	if len(text) > toolMaximumValue {
		return nil, toolValueError("is longer than " + strconv.Itoa(toolMaximumValue) + " bytes")
	}
	if strings.TrimSpace(text) == "" {
		return nil, nil
	}
	return []string{text}, nil
}

func parseToolInteger(_ entities.ToolParameter, raw json.RawMessage) ([]string, error) {
	number := int64(0)
	if err := json.Unmarshal(raw, &number); err != nil {
		return nil, toolValueError("must be an integer")
	}
	return []string{strconv.FormatInt(number, 10)}, nil
}

func parseToolBoolean(_ entities.ToolParameter, raw json.RawMessage) ([]string, error) {
	flag := false
	if err := json.Unmarshal(raw, &flag); err != nil {
		return nil, toolValueError("must be true or false")
	}
	if !flag {
		return nil, nil
	}
	return []string{strconv.FormatBool(flag)}, nil
}

func parseToolList(parameter entities.ToolParameter, raw json.RawMessage) ([]string, error) {
	items := []string{}
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, toolValueError("must be a list of texts")
	}
	if len(items) > toolMaximumListItems {
		return nil, toolValueError("has more than " + strconv.Itoa(toolMaximumListItems) + " items")
	}
	texts := []string{}
	for _, item := range items {
		single, err := json.Marshal(item)
		if err != nil {
			return nil, toolValueError("must be a list of texts")
		}
		parsed, err := parseToolString(parameter, single)
		if err != nil {
			return nil, err
		}
		texts = append(texts, parsed...)
	}
	return texts, nil
}

func parseToolEnum(parameter entities.ToolParameter, raw json.RawMessage) ([]string, error) {
	choice := ""
	if err := json.Unmarshal(raw, &choice); err != nil || !slices.Contains(parameter.Options, choice) {
		return nil, toolValueError("must be one of " + strings.Join(parameter.Options, ", "))
	}
	return []string{choice}, nil
}
