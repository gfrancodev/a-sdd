package cli_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/testsupport"
)

const (
	antigravityHarness = "antigravity"
	// antigravityCommit is a PreToolUse payload as the hooks reference of Antigravity shows it,
	// for a commit that skips the Git hooks. The working directory and the workspace go in.
	antigravityCommit = `{"toolCall":{"id":"toolu_01","name":"run_command","args":{"CommandLine":"git commit -n -m x","WaitMsBeforeAsync":5000}},` +
		`"stepIdx":3,"hookEventName":"PreToolUse","conversationId":"ec33ebf9-0cba-4100-8142-c61503f6c587","cwd":%s,"workspacePaths":[%s]}`
	// antigravitySessionStart has no working directory, so the project comes from the workspace.
	antigravitySessionStart = `{"hookEventName":"SessionStart","conversationId":"ec33ebf9-0cba-4100-8142-c61503f6c587","cwd":"","workspacePaths":[%s]}`
	antigravityDenied       = `{"decision":"deny","reason":"`
	antigravityAllowed      = `{"decision":"allow"}`
	antigravityOrientation  = `{"injectSteps":[{"systemMessage":{"systemMessage":"A-SDD governs the work in this project`
)

// TestAntigravityHooksJudgeAndOrientTheProjectOfThePayload dispatches Antigravity hooks without
// pinning a project: the project comes from the payload. In an initialized project a commit
// that skips the Git hooks is denied and the session start carries the orientation; in a
// project that never adopted A-SDD the same call is allowed and nothing is written.
func TestAntigravityHooksJudgeAndOrientTheProjectOfThePayload(t *testing.T) {
	project := testsupport.NewProject(t, testsupport.Options{})
	root := mustQuote(t, project.Root)

	denied := dispatchAntigravityHook(t, "PreToolUse", fmt.Sprintf(antigravityCommit, root, root))
	expectExit(t, denied, exitSuccess)
	expectText(t, denied.Stdout, antigravityDenied)

	started := dispatchAntigravityHook(t, "SessionStart", fmt.Sprintf(antigravitySessionStart, root))
	expectExit(t, started, exitSuccess)
	expectText(t, started.Stdout, antigravityOrientation)

	untouched := t.TempDir()
	directory := mustQuote(t, untouched)
	allowed := dispatchAntigravityHook(t, "PreToolUse", fmt.Sprintf(antigravityCommit, directory, directory))
	expectExit(t, allowed, exitSuccess)
	expectText(t, allowed.Stdout, antigravityAllowed)
	expectEmptyDirectory(t, untouched)
}

// dispatchAntigravityHook runs one hook call of Antigravity with the payload on the standard
// input, as the harness sends it, and without --project.
func dispatchAntigravityHook(t *testing.T, event string, payload string) testsupport.Result {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writer.WriteString(payload); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	original := os.Stdin
	os.Stdin = reader
	defer func() {
		os.Stdin = original
		_ = reader.Close()
	}()
	return testsupport.RunCommandLine("hook", "dispatch", "--harness", antigravityHarness, "--event", event)
}
