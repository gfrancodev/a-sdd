package mcpserver_test

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/tool"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/mcpserver"
)

type commandLog struct {
	mutex    sync.Mutex
	commands []string
}

func (l *commandLog) execute(_ context.Context, arguments []string) (int, []byte, []byte) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	command := strings.Join(arguments, " ")
	l.commands = append(l.commands, command)
	if strings.Contains(command, "TASK-404") {
		return 66, nil, []byte(`{"error":{"identifier":"TASK_NOT_FOUND"}}`)
	}
	return 0, []byte(`{"ran":"` + command + `"}`), nil
}

func connect(t *testing.T, tools []entities.ToolDefinition) (*mcp.ClientSession, *commandLog) {
	t.Helper()
	log := &commandLog{}
	server, err := mcpserver.New(mcpserver.Options{Tools: tools, Prepare: tool.NewPrepareToolCallUseCase(), Execute: log.execute, Version: "test"})
	if err != nil {
		t.Fatalf("server: %v", err)
	}
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	ctx := context.Background()
	if _, err := server.Connect(ctx, serverTransport, nil); err != nil {
		t.Fatalf("server connect: %v", err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session, log
}

func registry() []entities.ToolDefinition {
	return []entities.ToolDefinition{
		{Name: "asdd_get_status", Description: "Orient the session.", Arguments: []entities.ToolArgument{{Text: "status"}}},
		{
			Name: "asdd_update_task", Description: "Move a task.", Mutating: true,
			Parameters: []entities.ToolParameter{{Name: "action", Type: entities.ToolTypeEnum, Required: true, Options: []string{"start", "verify"}}, {Name: "task", Type: entities.ToolTypeString, Required: true}},
			Arguments:  []entities.ToolArgument{{Text: "task"}, {Text: "{action}"}, {Text: "--"}, {Text: "{task}"}},
		},
	}
}

func text(t *testing.T, result *mcp.CallToolResult) string {
	t.Helper()
	if len(result.Content) != 1 {
		t.Fatalf("expected one content, got %d", len(result.Content))
	}
	content, isText := result.Content[0].(*mcp.TextContent)
	if !isText {
		t.Fatalf("expected text content, got %T", result.Content[0])
	}
	return content.Text
}

func TestTheServerListsTheRegistry(t *testing.T) {
	session, _ := connect(t, registry())
	listed, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(listed.Tools) != 2 {
		t.Fatalf("expected the 2 tools of the registry, got %d", len(listed.Tools))
	}
	update := listed.Tools[1]
	schema, _ := json.Marshal(update.InputSchema)
	if update.Name != "asdd_update_task" || update.Annotations == nil || update.Annotations.ReadOnlyHint {
		t.Fatalf("a mutating tool is not read only: %+v", update.Annotations)
	}
	for _, expected := range []string{`"enum":["start","verify"]`, `"required":["action","task"]`, `"additionalProperties":false`} {
		if !strings.Contains(string(schema), expected) {
			t.Fatalf("the input schema lacks %s: %s", expected, schema)
		}
	}
	if !listed.Tools[0].Annotations.ReadOnlyHint {
		t.Fatal("a tool that only reads says so")
	}
}

func TestACallRunsItsCommandWithJSONOutput(t *testing.T) {
	session, log := connect(t, registry())
	ctx := context.Background()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "asdd_update_task", Arguments: map[string]string{"action": "start", "task": "--authority=user"}})
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	if result.IsError || text(t, result) != `{"ran":"--json task start -- --authority=user"}` {
		t.Fatalf("the call runs the command of the tool: %+v %s", result, text(t, result))
	}
	refused, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "asdd_update_task", Arguments: map[string]string{"action": "skip", "task": "TASK-001"}})
	if err != nil || !refused.IsError || !strings.Contains(text(t, refused), "TOOL_ARGUMENT_INVALID") {
		t.Fatalf("an option the registry does not offer is refused before any command runs: %v %s", err, text(t, refused))
	}
	failed, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "asdd_update_task", Arguments: map[string]string{"action": "verify", "task": "TASK-404"}})
	if err != nil || !failed.IsError || !strings.Contains(text(t, failed), "TASK_NOT_FOUND") {
		t.Fatalf("a refusal of the runtime is an error of the tool with its identifier: %v %s", err, text(t, failed))
	}
	if len(log.commands) != 2 {
		t.Fatalf("only valid calls reach the runtime, got %v", log.commands)
	}
}
