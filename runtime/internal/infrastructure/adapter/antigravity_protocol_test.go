package adapter

import (
	"slices"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	antigravityTestProject = "/work/project"
	antigravityTestReason  = "guard: the reason"
)

func antigravityProtocol(t *testing.T) interfaces.AdapterProtocol {
	t.Helper()
	protocol, found := NewProtocolRegistry().Protocol(ProtocolAntigravity)
	if !found {
		t.Fatalf("the registry has no %s protocol", ProtocolAntigravity)
	}
	return protocol
}

// TestAntigravityPayloadNamesWhatTheGuardsJudge reads the payloads of the hooks reference of
// Antigravity: the tool call is nested in toolCall, its arguments are in Pascal case, and the
// project comes from cwd or, without one, from the first workspace.
func TestAntigravityPayloadNamesWhatTheGuardsJudge(t *testing.T) {
	cases := []struct {
		name     string
		payload  string
		expected entities.AdapterHookInput
	}{
		{
			name:     "run_command is a command",
			payload:  `{"toolCall":{"id":"toolu_01","name":"run_command","args":{"CommandLine":"git commit -n -m x","WaitMsBeforeAsync":5000}},"stepIdx":19,"hookEventName":"PreToolUse","cwd":"/work/project","workspacePaths":["/work/other"]}`,
			expected: entities.AdapterHookInput{Tool: "run_command", Command: "git commit -n -m x", Paths: []string{}, Access: policies.AccessWrite, ProjectDirectory: antigravityTestProject},
		},
		{
			name:     "write_file writes its Path",
			payload:  `{"toolCall":{"id":"toolu_02","name":"write_file","args":{"Path":"/work/project/main.go","Content":"package main","Overwrite":true}},"cwd":"/work/project"}`,
			expected: entities.AdapterHookInput{Tool: "write_file", Paths: []string{"/work/project/main.go"}, Access: policies.AccessWrite, ProjectDirectory: antigravityTestProject},
		},
		{
			name:     "edit_file writes its Path",
			payload:  `{"toolCall":{"id":"toolu_03","name":"edit_file","args":{"Path":"/work/project/main.go","Target":"a","Replacement":"b"}},"cwd":"/work/project"}`,
			expected: entities.AdapterHookInput{Tool: "edit_file", Paths: []string{"/work/project/main.go"}, Access: policies.AccessWrite, ProjectDirectory: antigravityTestProject},
		},
		{
			name:     "read_file reads its Path",
			payload:  `{"toolCall":{"id":"toolu_04","name":"read_file","args":{"Path":"/work/project/.env","StartLine":1}},"cwd":"/work/project"}`,
			expected: entities.AdapterHookInput{Tool: "read_file", Paths: []string{"/work/project/.env"}, Access: policies.AccessRead, ProjectDirectory: antigravityTestProject},
		},
		{
			name:     "an empty cwd falls back to the first workspace",
			payload:  `{"hookEventName":"SessionStart","cwd":"","workspacePaths":["/work/project","/work/other"]}`,
			expected: entities.AdapterHookInput{Paths: []string{}, Access: policies.AccessWrite, ProjectDirectory: antigravityTestProject},
		},
		{
			name:     "a stop the hook already continued",
			payload:  `{"hookEventName":"Stop","executionNum":1,"terminationReason":"NO_TOOL_CALL","fullyIdle":true,"continuationActive":true,"cwd":"/work/project"}`,
			expected: entities.AdapterHookInput{Paths: []string{}, Access: policies.AccessWrite, ProjectDirectory: antigravityTestProject, Continuing: true},
		},
		{
			name:     "the snake case flag of the changelog",
			payload:  `{"hookEventName":"Stop","continuation_active":true,"cwd":"/work/project"}`,
			expected: entities.AdapterHookInput{Paths: []string{}, Access: policies.AccessWrite, ProjectDirectory: antigravityTestProject, Continuing: true},
		},
	}
	for _, current := range cases {
		t.Run(current.name, func(t *testing.T) {
			input, err := antigravityProtocol(t).Read(entities.AdapterEvent{}, []byte(current.payload))
			if err != nil {
				t.Fatalf("read: %v", err)
			}
			if input.Tool != current.expected.Tool || input.Command != current.expected.Command || input.Access != current.expected.Access ||
				input.ProjectDirectory != current.expected.ProjectDirectory || input.Continuing != current.expected.Continuing ||
				!slices.Equal(input.Paths, current.expected.Paths) {
				t.Fatalf("read %+v, expected %+v", input, current.expected)
			}
		})
	}
}

// TestAntigravityPayloadRefusesAToolCallThatIsNotAnObject keeps a malformed tool call from
// reading as a call with nothing to judge.
func TestAntigravityPayloadRefusesAToolCallThatIsNotAnObject(t *testing.T) {
	if _, err := antigravityProtocol(t).Read(entities.AdapterEvent{}, []byte(`{"toolCall":"run_command","cwd":"/work/project"}`)); err == nil {
		t.Fatal("a tool call given as text was read without an error")
	}
}

// TestAntigravityAnswersInItsOwnProtocol writes every verdict as the hooks reference of
// Antigravity describes it. Every registered event gets a JSON object.
func TestAntigravityAnswersInItsOwnProtocol(t *testing.T) {
	cases := []struct {
		name      string
		canonical string
		verdict   entities.AdapterHookVerdict
		expected  string
	}{
		{name: "an allowed tool call names its decision", canonical: policies.AdapterEventToolBefore, verdict: entities.AdapterHookVerdict{Decision: policies.GuardAllow}, expected: `{"decision":"allow"}`},
		{name: "a tool call nothing judged is allowed", canonical: policies.AdapterEventToolBefore, verdict: entities.AdapterHookVerdict{}, expected: `{"decision":"allow"}`},
		{name: "a denied tool call", canonical: policies.AdapterEventToolBefore, verdict: entities.AdapterHookVerdict{Decision: policies.GuardDeny, Reason: antigravityTestReason}, expected: `{"decision":"deny","reason":"guard: the reason"}`},
		{name: "a tool call the owner must approve", canonical: policies.AdapterEventToolBefore, verdict: entities.AdapterHookVerdict{Decision: policies.GuardAsk, Reason: antigravityTestReason}, expected: `{"decision":"force_ask","reason":"guard: the reason"}`},
		{name: "an unknown decision is a deny", canonical: policies.AdapterEventToolBefore, verdict: entities.AdapterHookVerdict{Decision: "maybe", Reason: antigravityTestReason}, expected: `{"decision":"deny","reason":"guard: the reason"}`},
		{name: "after a tool nothing changes", canonical: policies.AdapterEventToolAfter, verdict: entities.AdapterHookVerdict{Decision: policies.GuardAllow}, expected: `{}`},
		{name: "the orientation is a system message", canonical: policies.AdapterEventSessionStarted, verdict: entities.AdapterHookVerdict{Decision: policies.GuardAllow, Context: "A-SDD governs the work"}, expected: `{"injectSteps":[{"systemMessage":{"systemMessage":"A-SDD governs the work"}}]}`},
		{name: "a session start without orientation", canonical: policies.AdapterEventSessionStarted, verdict: entities.AdapterHookVerdict{Decision: policies.GuardAllow}, expected: `{}`},
		{name: "a denied stop continues the agent", canonical: policies.AdapterEventSessionStopping, verdict: entities.AdapterHookVerdict{Decision: policies.GuardDeny, Reason: antigravityTestReason}, expected: `{"decision":"continue","reason":"guard: the reason"}`},
		{name: "an allowed stop", canonical: policies.AdapterEventSessionStopping, verdict: entities.AdapterHookVerdict{Decision: policies.GuardAllow}, expected: `{}`},
	}
	for _, current := range cases {
		t.Run(current.name, func(t *testing.T) {
			answer := antigravityProtocol(t).Answer(entities.AdapterEvent{Canonical: current.canonical}, current.verdict)
			if string(answer.Output) != current.expected+"\n" || answer.ExitCode != 0 || answer.Message != "" {
				t.Fatalf("answered %q (exit %d, message %q), expected %q", answer.Output, answer.ExitCode, answer.Message, current.expected)
			}
		})
	}
}

// TestAntigravityWritesNothingForAnEventItDoesNotRegister leaves a canonical event the adapter
// does not map without output.
func TestAntigravityWritesNothingForAnEventItDoesNotRegister(t *testing.T) {
	answer := antigravityProtocol(t).Answer(entities.AdapterEvent{Canonical: policies.AdapterEventPromptSubmitted}, entities.AdapterHookVerdict{Decision: policies.GuardDeny})
	if len(answer.Output) != 0 {
		t.Fatalf("answered %q for an event the adapter does not register", answer.Output)
	}
}
