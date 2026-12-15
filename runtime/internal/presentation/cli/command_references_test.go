package cli

import (
	"context"
	"encoding/xml"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	asdd "github.com/gfrancodev/a-sdd"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/resources"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/xmlstore"
	studioserver "github.com/gfrancodev/a-sdd/runtime/internal/presentation/studio"
)

// mentionPattern finds a command of the runtime written in a skill or an agent: asdd followed by
// words and flags.
var mentionPattern = regexp.MustCompile(`asdd((?: +(?:--?[a-z][a-z-]*|[a-z][a-z-]*))+)`)

// proseWords end a mention: "the asdd binary", "asdd runs", "asdd workspace or a capability".
// They are words of the sentence, not of the command.
var proseWords = map[string]bool{
	"a": true, "an": true, "and": true, "as": true, "at": true, "binary": true, "by": true, "can": true, "commands": true,
	"does": true, "for": true, "in": true, "is": true, "itself": true, "must": true, "on": true, "only": true, "or": true,
	"runs": true, "so": true, "that": true, "the": true, "to": true, "when": true, "which": true, "will": true, "with": true,
}

func commandTree() *cobra.Command {
	return newRootCommand(&session{printer: &Printer{format: formatText}, groups: map[string]*cobra.Command{}})
}

func child(command *cobra.Command, name string) (*cobra.Command, bool) {
	for _, candidate := range command.Commands() {
		if candidate.Name() == name || candidate.HasAlias(name) {
			return candidate, true
		}
	}
	return nil, false
}

// resolveMention walks the words of a mention down the command tree and returns the command it
// reaches, the words left and what is wrong with it, if anything.
func resolveMention(root *cobra.Command, words []string) (string, string) {
	current := root
	for index, word := range words {
		if strings.HasPrefix(word, "-") {
			return checkFlags(current, words[index:])
		}
		next, found := child(current, word)
		if found {
			current = next
			continue
		}
		if proseWords[word] || (current.HasSubCommands() && current.Runnable() && index > 0) || !current.HasSubCommands() {
			return "", ""
		}
		return current.CommandPath() + " " + word, "the command does not exist"
	}
	return "", ""
}

func checkFlags(command *cobra.Command, words []string) (string, string) {
	for _, word := range words {
		name := strings.TrimLeft(strings.SplitN(word, "=", 2)[0], "-")
		if !strings.HasPrefix(word, "--") || name == "" {
			continue
		}
		if command.Flags().Lookup(name) == nil && command.InheritedFlags().Lookup(name) == nil {
			return command.CommandPath() + " " + word, "the flag does not exist"
		}
	}
	return "", ""
}

func TestStudioRoutesRunExistingCommands(t *testing.T) {
	root := commandTree()
	commands := studioserver.Commands()
	if len(commands) < 20 {
		t.Fatalf("expected the routes of the studio, found %d", len(commands))
	}
	for _, words := range commands {
		current := root
		for _, word := range words {
			if strings.HasPrefix(word, "-") {
				break
			}
			next, found := child(current, word)
			if !found {
				t.Fatalf("a studio route runs %q, which is not a command of %s", word, current.CommandPath())
			}
			current = next
		}
		if command, reason := checkFlags(current, words); command != "" {
			t.Fatalf("a studio route runs %s: %s", command, reason)
		}
	}
}

func TestSkillsUseExistingCommands(t *testing.T) {
	root := commandTree()
	documents := []string{}
	for _, pattern := range []string{"skills/*/SKILL.md", "agents/*/AGENT.md"} {
		found, err := fs.Glob(asdd.Assets, pattern)
		if err != nil {
			t.Fatalf("glob %s: %v", pattern, err)
		}
		documents = append(documents, found...)
	}
	if len(documents) < 60 {
		t.Fatalf("expected the skills and agents of the plugin, found %d documents", len(documents))
	}
	problems := map[string][]string{}
	mentions := 0
	for _, document := range documents {
		content, err := fs.ReadFile(asdd.Assets, document)
		if err != nil {
			t.Fatalf("read %s: %v", document, err)
		}
		for _, match := range mentionPattern.FindAllStringSubmatch(string(content), -1) {
			mentions++
			if command, reason := resolveMention(root, strings.Fields(match[1])); command != "" {
				problems[command+": "+reason] = append(problems[command+": "+reason], document)
			}
		}
	}
	if mentions < 100 {
		t.Fatalf("expected the skills to mention the runtime often, found %d mentions", mentions)
	}
	lines := []string{}
	for problem, sources := range problems {
		lines = append(lines, problem+" <- "+strings.Join(sources, ", "))
	}
	sort.Strings(lines)
	if len(lines) > 0 {
		t.Fatalf("%d commands the skills and agents use do not exist:\n%s", len(lines), strings.Join(lines, "\n"))
	}
}

func TestSkillsCheckerFindsAMissingCommand(t *testing.T) {
	root := commandTree()
	cases := map[string]bool{
		"demand create --title":         false,
		"demand frobnicate":             true,
		"task start --no-such":          true,
		"workspace or a":                false,
		"binary does not run":           false,
		"governance answer --rationale": false,
	}
	for mention, missing := range cases {
		if command, _ := resolveMention(root, strings.Fields(mention)); (command != "") != missing {
			t.Fatalf("%q: reported %q, expected missing=%v", mention, command, missing)
		}
	}
}

// Every tool the MCP server offers runs a command that exists, with flags that exist.
func TestToolsRunExistingCommands(t *testing.T) {
	root := commandTree()
	repository := xmlstore.NewToolRepository(resources.NewEmbeddedStore())
	tools, err := repository.Tools(context.Background())
	if err != nil || len(tools) < 20 {
		t.Fatalf("read the tool registry: %d tools (%v)", len(tools), err)
	}
	for _, tool := range tools {
		for _, words := range toolCommands(tool) {
			current := root
			for _, word := range words {
				if strings.HasPrefix(word, "-") {
					break
				}
				next, found := child(current, word)
				if !found {
					t.Fatalf("%s runs %q, which is not a command of %s", tool.Name, word, current.CommandPath())
				}
				current = next
			}
			if command, reason := checkFlags(current, words); command != "" {
				t.Fatalf("%s: %s %s", tool.Name, command, reason)
			}
		}
	}
}

// toolCommands writes the commands a tool can run up to the end of the flags: one for each option
// of an enum that stands alone, with every optional flag present.
func toolCommands(tool entities.ToolDefinition) [][]string {
	placeholder := regexp.MustCompile(`\{([a-z_]+)\}`)
	choices := []string{""}
	for _, argument := range tool.Arguments {
		found := placeholder.FindStringSubmatch(argument.Text)
		parameter, declared := entities.ToolParameter{}, false
		if found != nil {
			parameter, declared = tool.Parameter(found[1])
		}
		if declared && found[0] == argument.Text && parameter.Type == entities.ToolTypeEnum {
			choices = parameter.Options
		}
	}
	commands := [][]string{}
	for _, choice := range choices {
		words := []string{}
		for _, argument := range tool.Arguments {
			if argument.Text == "--" {
				break
			}
			words = append(words, placeholder.ReplaceAllString(argument.Text, choice))
		}
		commands = append(commands, words)
	}
	return commands
}

const commandRegistryPath = "registries/commands.xml"

// readingCommands are the last words of the commands that only read. Any other command is
// recorded as one that changes state, which is the safe side for an agent that reads the registry.
var readingCommands = map[string]bool{
	"list": true, "show": true, "status": true, "search": true, "resolve": true, "route": true, "evaluate": true,
	"validate": true, "questions": true, "tools": true, "restore": true, "doctor": true, "documents": true,
	"document": true, "glossary": true, "renderers": true, "events": true, "next-step": true, "audit": true,
	"servers": true,
}

// TestCommandRegistryIsCurrent keeps registries/commands.xml equal to the command tree. Run it with
// ASDD_UPDATE_REGISTRY=1 to write the registry again after a command changes.
func TestCommandRegistryIsCurrent(t *testing.T) {
	root := commandTree()
	tools := map[string]string{}
	registry, err := xmlstore.NewToolRepository(resources.NewEmbeddedStore()).Tools(context.Background())
	if err != nil {
		t.Fatalf("read the tool registry: %v", err)
	}
	for _, tool := range registry {
		for _, words := range toolCommands(tool) {
			path := []string{}
			for _, word := range words {
				if strings.HasPrefix(word, "-") {
					break
				}
				path = append(path, word)
			}
			tools[strings.Join(path, " ")] = tool.Name
		}
	}
	generated := commandRegistry(root, tools)
	location := filepath.Join(repositoryRoot(t), commandRegistryPath)
	if os.Getenv("ASDD_UPDATE_REGISTRY") == "1" {
		if err := os.WriteFile(location, []byte(generated), 0o644); err != nil {
			t.Fatalf("write %s: %v", location, err)
		}
	}
	current, err := os.ReadFile(location)
	if err != nil || string(current) != generated {
		t.Fatalf("%s differs from the command tree; run ASDD_UPDATE_REGISTRY=1 go test ./runtime/internal/presentation/cli -run TestCommandRegistryIsCurrent (%v)", commandRegistryPath, err)
	}
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	directory, err := os.Getwd()
	if err != nil {
		t.Fatalf("working directory: %v", err)
	}
	for !fileExists(filepath.Join(directory, "go.mod")) {
		parent := filepath.Dir(directory)
		if parent == directory {
			t.Fatal("go.mod not found above the test")
		}
		directory = parent
	}
	return directory
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func commandRegistry(root *cobra.Command, tools map[string]string) string {
	builder := strings.Builder{}
	builder.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	builder.WriteString("<!-- Generated from the command tree of the runtime by TestCommandRegistryIsCurrent. Do not edit by hand. -->\n")
	builder.WriteString("<command-registry id=\"commands\" version=\"1.0\">\n")
	for _, command := range runnableCommands(root) {
		path := strings.TrimPrefix(command.CommandPath(), root.Name()+" ")
		mutating := !readingCommands[command.Name()]
		tool := ""
		if name, found := tools[path]; found {
			tool = " tool=\"" + name + "\""
		}
		builder.WriteString(fmt.Sprintf("  <command id=\"%s\" usage=\"%s\" mutating=\"%t\"%s>%s</command>\n", strings.ReplaceAll(path, " ", "."), escape(command.UseLine()), mutating, tool, escape(command.Short)))
	}
	builder.WriteString("</command-registry>\n")
	return builder.String()
}

func runnableCommands(command *cobra.Command) []*cobra.Command {
	found := []*cobra.Command{}
	if command.Runnable() && command.HasParent() && command.Name() != "help" && !command.Hidden {
		found = append(found, command)
	}
	for _, child := range command.Commands() {
		if child.Name() == "completion" || child.Name() == "help" {
			continue
		}
		found = append(found, runnableCommands(child)...)
	}
	sort.SliceStable(found, func(left, right int) bool { return found[left].CommandPath() < found[right].CommandPath() })
	return found
}

func escape(text string) string {
	buffer := strings.Builder{}
	_ = xml.EscapeText(&buffer, []byte(text))
	return buffer.String()
}
