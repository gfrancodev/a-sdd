package cli_test

import (
	"os"
	"strings"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/testsupport"
)

const (
	skippedHooksCommit = `{"tool_name":"Bash","tool_input":{"command":"git commit -n -m change"},"hook_event_name":"PreToolUse"}`
	sessionStart       = `{"hook_event_name":"SessionStart","source":"startup"}`
	deniedAnswer       = `"permissionDecision":"deny"`
	orientationAnswer  = "A-SDD governs the work in this project"
)

// TestAUserInstallationStaysDormantOutsideAdoptedProjects installs the package for the user
// and expects its hooks to judge and orient only a project that took A-SDD: one with A-SDD
// state or with a package installed for the project itself. Every other project gets the
// answer of an allowed call and nothing is written into it.
func TestAUserInstallationStaysDormantOutsideAdoptedProjects(t *testing.T) {
	home := testsupport.Isolate(t)
	expectExit(t, testsupport.RunCommandLine("install", "--target", "claude-code", "--scope", "user", "--dir", home), exitSuccess)

	untouched := t.TempDir()
	denied := dispatchHook(t, untouched, "PreToolUse", skippedHooksCommit)
	expectExit(t, denied, exitSuccess)
	expectSilent(t, denied.Stdout, deniedAnswer)
	started := dispatchHook(t, untouched, "SessionStart", sessionStart)
	expectExit(t, started, exitSuccess)
	expectSilent(t, started.Stdout, orientationAnswer)
	expectEmptyDirectory(t, untouched)

	installed := t.TempDir()
	expectExit(t, testsupport.RunCommandLine("install", "--target", "claude-code", "--scope", "project", "--dir", installed), exitSuccess)
	expectText(t, dispatchHook(t, installed, "PreToolUse", skippedHooksCommit).Stdout, deniedAnswer)
	expectText(t, dispatchHook(t, installed, "SessionStart", sessionStart).Stdout, orientationAnswer)

	initialized := testsupport.NewProject(t, testsupport.Options{})
	expectText(t, dispatchHook(t, initialized.Root, "PreToolUse", skippedHooksCommit).Stdout, deniedAnswer)
}

// dispatchHook runs one hook call of Claude Code pinned to the project, with the payload
// on the standard input as the harness sends it.
func dispatchHook(t *testing.T, project string, event string, payload string) testsupport.Result {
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
	return testsupport.RunCommandLine("--project", project, "hook", "dispatch", "--harness", "claude-code", "--event", event)
}

func expectSilent(t *testing.T, text string, fragment string) {
	t.Helper()
	if strings.Contains(text, fragment) {
		t.Fatalf("a dormant hook answered %q:\n%s", fragment, text)
	}
}

func expectEmptyDirectory(t *testing.T, directory string) {
	t.Helper()
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("a dormant hook wrote into the project: %v", entries)
	}
}
