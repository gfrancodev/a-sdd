package policies_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

func arguments(texts ...string) []entities.ToolArgument {
	built := []entities.ToolArgument{}
	for _, text := range texts {
		built = append(built, entities.ToolArgument{Text: text})
	}
	return built
}

func updateTaskTool() entities.ToolDefinition {
	return entities.ToolDefinition{
		Name:     "asdd_update_task",
		Mutating: true,
		Parameters: []entities.ToolParameter{
			{Name: "action", Type: entities.ToolTypeEnum, Required: true, Options: []string{"start", "block"}},
			{Name: "task", Type: entities.ToolTypeString, Required: true},
			{Name: "reason", Type: entities.ToolTypeString},
			{Name: "labels", Type: entities.ToolTypeList},
			{Name: "limit", Type: entities.ToolTypeInteger},
			{Name: "dry_run", Type: entities.ToolTypeBoolean},
		},
		Arguments: append(arguments("task", "{action}", "--reason={reason}", "--label={labels}", "--limit={limit}"),
			entities.ToolArgument{Text: "--dry-run", When: "dry_run"},
			entities.ToolArgument{Text: "--"}, entities.ToolArgument{Text: "{task}"}),
	}
}

func TestToolCommandBuilderBuildsTheCommand(t *testing.T) {
	builder := policies.ToolCommandBuilder{}
	tool := updateTaskTool()
	if err := builder.Check(tool); err != nil {
		t.Fatalf("a safe definition is accepted: %v", err)
	}
	cases := []struct {
		name      string
		arguments string
		command   string
	}{
		{name: "only the required parameters", arguments: `{"action":"start","task":"TASK-001"}`, command: "task start -- TASK-001"},
		{name: "every parameter", arguments: `{"action":"block","task":"TASK-001","reason":"needs a key","labels":["a","b"],"limit":3,"dry_run":true}`, command: "task block --reason=needs a key --label=a --label=b --limit=3 --dry-run -- TASK-001"},
		{name: "a false boolean and an empty text pass nothing", arguments: `{"action":"start","task":"TASK-001","reason":"  ","dry_run":false,"labels":[]}`, command: "task start -- TASK-001"},
		{name: "a value that looks like a flag stays a value", arguments: `{"action":"start","task":"--authority=user","reason":"--force"}`, command: "task start --reason=--force -- --authority=user"},
		{name: "braces in a value are not expanded", arguments: `{"action":"start","task":"{reason}","reason":"{task}"}`, command: "task start --reason={task} -- {reason}"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			raw := map[string]json.RawMessage{}
			if err := json.Unmarshal([]byte(testCase.arguments), &raw); err != nil {
				t.Fatalf("fixture: %v", err)
			}
			values, err := builder.Values(tool, raw)
			if err != nil {
				t.Fatalf("values: %v", err)
			}
			if got := strings.Join(builder.Build(tool, values), " "); got != testCase.command {
				t.Fatalf("got\n  %s\nexpected\n  %s", got, testCase.command)
			}
		})
	}
}

func TestToolCommandBuilderRefusesInvalidCalls(t *testing.T) {
	builder := policies.ToolCommandBuilder{}
	tool := updateTaskTool()
	cases := map[string]string{
		"a required parameter is missing":    `{"action":"start"}`,
		"a required text is blank":           `{"action":"start","task":"   "}`,
		"a parameter is not declared":        `{"action":"start","task":"TASK-001","authority":"user"}`,
		"an option is not offered":           `{"action":"skip","task":"TASK-001"}`,
		"an integer is a fraction":           `{"action":"start","task":"TASK-001","limit":1.5}`,
		"an integer is a text":               `{"action":"start","task":"TASK-001","limit":"3"}`,
		"a boolean is a text":                `{"action":"start","task":"TASK-001","dry_run":"yes"}`,
		"a list holds something else":        `{"action":"start","task":"TASK-001","labels":[1]}`,
		"a text is an object":                `{"action":"start","task":{"id":"TASK-001"}}`,
		"a value is longer than allowed":     `{"action":"start","task":"` + strings.Repeat("x", 4097) + `"}`,
		"a list has more items than allowed": `{"action":"start","task":"TASK-001","labels":[` + strings.TrimSuffix(strings.Repeat(`"a",`, 65), ",") + `]}`,
	}
	for name, call := range cases {
		t.Run(name, func(t *testing.T) {
			raw := map[string]json.RawMessage{}
			if err := json.Unmarshal([]byte(call), &raw); err != nil {
				t.Fatalf("fixture: %v", err)
			}
			if _, err := builder.Values(tool, raw); !domainerrors.Is(err, domainerrors.ToolArgumentInvalid) {
				t.Fatalf("expected TOOL_ARGUMENT_INVALID, got %v", err)
			}
		})
	}
}

func TestToolCommandBuilderRefusesUnsafeDefinitions(t *testing.T) {
	builder := policies.ToolCommandBuilder{}
	text := entities.ToolParameter{Name: "value", Type: entities.ToolTypeString}
	cases := []struct {
		name       string
		parameters []entities.ToolParameter
		arguments  []entities.ToolArgument
	}{
		{name: "a text stands alone before the end of the flags", parameters: []entities.ToolParameter{text}, arguments: arguments("show", "{value}")},
		{name: "a value is glued to a word", parameters: []entities.ToolParameter{text}, arguments: arguments("show", "prefix{value}")},
		{name: "a flag without assignment", parameters: []entities.ToolParameter{text}, arguments: arguments("show", "--value{value}")},
		{name: "a placeholder in the middle", parameters: []entities.ToolParameter{text}, arguments: arguments("--value={value}.xml")},
		{name: "two placeholders in one argument", parameters: []entities.ToolParameter{text, {Name: "other", Type: entities.ToolTypeString}}, arguments: arguments("--pair={value}{other}")},
		{name: "a placeholder names nothing", parameters: []entities.ToolParameter{text}, arguments: arguments("--value={missing}")},
		{name: "when names nothing", parameters: []entities.ToolParameter{text}, arguments: []entities.ToolArgument{{Text: "--dry-run", When: "missing"}}},
		{name: "an enum without options", parameters: []entities.ToolParameter{{Name: "mode", Type: entities.ToolTypeEnum}}, arguments: arguments("{mode}")},
		{name: "an option that reads as a flag", parameters: []entities.ToolParameter{{Name: "mode", Type: entities.ToolTypeEnum, Options: []string{"--force"}}}, arguments: arguments("{mode}")},
		{name: "an unknown type", parameters: []entities.ToolParameter{{Name: "value", Type: "object"}}, arguments: arguments("--value={value}")},
		{name: "a parameter declared twice", parameters: []entities.ToolParameter{text, text}, arguments: arguments("--value={value}")},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			tool := entities.ToolDefinition{Name: "unsafe", Parameters: testCase.parameters, Arguments: testCase.arguments}
			if err := builder.Check(tool); !domainerrors.Is(err, domainerrors.ToolDefinitionInvalid) {
				t.Fatalf("expected TOOL_DEFINITION_INVALID, got %v", err)
			}
		})
	}
}
