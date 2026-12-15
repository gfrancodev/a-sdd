package adapter

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	emptyPayload   = "{}"
	wordSeparator  = " "
	payloadInvalid = "the payload is not a JSON object"
)

// lenientText reads a JSON string, or a list of strings joined by spaces. Any other
// value reads as empty, so a field of an unexpected type never fails the whole payload.
type lenientText string

// UnmarshalJSON reads the value without failing on an unexpected type.
func (t *lenientText) UnmarshalJSON(data []byte) error {
	text := ""
	if json.Unmarshal(data, &text) == nil {
		*t = lenientText(text)
		return nil
	}
	parts := []string{}
	if json.Unmarshal(data, &parts) == nil {
		*t = lenientText(strings.Join(parts, wordSeparator))
	}
	return nil
}

// lenientList reads a JSON list of strings, or one string as a list of one.
type lenientList []string

// UnmarshalJSON reads the value without failing on an unexpected type.
func (l *lenientList) UnmarshalJSON(data []byte) error {
	parts := []string{}
	if json.Unmarshal(data, &parts) == nil {
		*l = parts
		return nil
	}
	text := ""
	if json.Unmarshal(data, &text) == nil {
		*l = []string{text}
	}
	return nil
}

// lenientFlag reads a JSON boolean. Any other value reads as false.
type lenientFlag bool

// UnmarshalJSON reads the value without failing on an unexpected type.
func (f *lenientFlag) UnmarshalJSON(data []byte) error {
	flag := false
	if json.Unmarshal(data, &flag) == nil {
		*f = lenientFlag(flag)
	}
	return nil
}

// toolFieldsModel names the fields of a tool call that a guard judges, across harnesses.
// Keys match without regard to case, so the Path argument of Antigravity reads as path.
type toolFieldsModel struct {
	Command       lenientText `json:"command"`
	CommandLine   lenientText `json:"CommandLine"`
	FilePath      lenientText `json:"file_path"`
	FilePathCamel lenientText `json:"filePath"`
	Path          lenientText `json:"path"`
	NotebookPath  lenientText `json:"notebook_path"`
	TargetFile    lenientText `json:"target_file"`
	Paths         lenientList `json:"paths"`
}

// toolArguments reads the arguments of a tool call, given as an object or as a string
// that holds the object.
type toolArguments struct {
	fields toolFieldsModel
}

// UnmarshalJSON reads the arguments without failing on an unexpected type.
func (a *toolArguments) UnmarshalJSON(data []byte) error {
	if json.Unmarshal(data, &a.fields) == nil {
		return nil
	}
	encoded := ""
	if json.Unmarshal(data, &encoded) == nil {
		_ = json.Unmarshal([]byte(encoded), &a.fields)
	}
	return nil
}

func (a toolArguments) commands() []string {
	return []string{string(a.fields.Command), string(a.fields.CommandLine)}
}

func (a toolArguments) paths() []string {
	fields := a.fields
	return append([]string{string(fields.FilePath), string(fields.FilePathCamel), string(fields.Path), string(fields.NotebookPath), string(fields.TargetFile)}, fields.Paths...)
}

// toolCallModel is the tool call Antigravity nests in its payload: the name of the tool and
// its arguments.
type toolCallModel struct {
	Name      lenientText   `json:"name"`
	Arguments toolArguments `json:"args"`
}

// payloadModel is the union of the fields the harnesses send. Each harness fills its own
// names: snake case for Claude Code, Codex and Cursor, camel case for Antigravity, Copilot
// and Grok Build, and the neutral names of the bridge for OpenCode and OpenClaw.
type payloadModel struct {
	Cwd                     lenientText   `json:"cwd"`
	WorkspaceRoot           lenientText   `json:"workspaceRoot"`
	WorkspaceRoots          lenientList   `json:"workspace_roots"`
	WorkspacePaths          lenientList   `json:"workspacePaths"`
	ToolName                lenientText   `json:"tool_name"`
	ToolNameCamel           lenientText   `json:"toolName"`
	Tool                    lenientText   `json:"tool"`
	ToolCall                toolCallModel `json:"toolCall"`
	ToolInput               toolArguments `json:"tool_input"`
	ToolInputCamel          toolArguments `json:"toolInput"`
	ToolArgs                toolArguments `json:"toolArgs"`
	Input                   toolArguments `json:"input"`
	Command                 lenientText   `json:"command"`
	FilePath                lenientText   `json:"file_path"`
	StopHookActive          lenientFlag   `json:"stop_hook_active"`
	StopHookActiveCamel     lenientFlag   `json:"stopHookActive"`
	ContinuationActive      lenientFlag   `json:"continuationActive"`
	ContinuationActiveSnake lenientFlag   `json:"continuation_active"`
}

// payloadReader extracts what the guards need from the payload of any harness.
type payloadReader struct {
	policy policies.AdapterHookPolicy
}

// Read returns the tool, the command, the paths and the project directory of the payload.
// An empty payload is an event without data.
func (r payloadReader) Read(_ entities.AdapterEvent, payload []byte) (entities.AdapterHookInput, error) {
	content := bytes.TrimSpace(payload)
	if len(content) == 0 {
		content = []byte(emptyPayload)
	}
	model := payloadModel{}
	if err := json.Unmarshal(content, &model); err != nil {
		return entities.AdapterHookInput{}, domainerrors.New(domainerrors.HookPayloadInvalid, payloadInvalid)
	}
	return r.input(model), nil
}

func (r payloadReader) input(model payloadModel) entities.AdapterHookInput {
	arguments := []toolArguments{model.ToolInput, model.ToolInputCamel, model.ToolArgs, model.Input, model.ToolCall.Arguments}
	input := entities.AdapterHookInput{
		Tool:             firstText(string(model.ToolName), string(model.ToolNameCamel), string(model.Tool), string(model.ToolCall.Name)),
		Command:          firstText(append([]string{string(model.Command)}, commands(arguments)...)...),
		Paths:            distinctTexts(append([]string{string(model.FilePath)}, paths(arguments)...)),
		ProjectDirectory: firstText(projectDirectories(model)...),
		Continuing:       continuing(model),
	}
	if r.policy.CarriesPatch(input.Tool) {
		input.Paths = distinctTexts(append(input.Paths, r.policy.PatchPaths(input.Command)...))
		input.Command = ""
	}
	input.Access = r.policy.Access(input.Tool)
	return input
}

// projectDirectories are the directories a payload names, in the order they are trusted: the
// workspace roots a harness sends, the working directory, then the workspaces of Antigravity,
// whose working directory is empty in a conversation without a workspace.
func projectDirectories(model payloadModel) []string {
	directories := append([]string{}, model.WorkspaceRoots...)
	directories = append(directories, string(model.WorkspaceRoot), string(model.Cwd))
	return append(directories, model.WorkspacePaths...)
}

// continuing reports whether the harness is already continuing the agent after a refused stop.
func continuing(model payloadModel) bool {
	flags := []lenientFlag{model.StopHookActive, model.StopHookActiveCamel, model.ContinuationActive, model.ContinuationActiveSnake}
	for _, flag := range flags {
		if flag {
			return true
		}
	}
	return false
}

func commands(arguments []toolArguments) []string {
	found := []string{}
	for _, argument := range arguments {
		found = append(found, argument.commands()...)
	}
	return found
}

func paths(arguments []toolArguments) []string {
	found := []string{}
	for _, argument := range arguments {
		found = append(found, argument.paths()...)
	}
	return found
}

func firstText(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func distinctTexts(values []string) []string {
	seen := map[string]bool{}
	distinct := []string{}
	for _, value := range values {
		if strings.TrimSpace(value) == "" || seen[value] {
			continue
		}
		seen[value] = true
		distinct = append(distinct, value)
	}
	return distinct
}
