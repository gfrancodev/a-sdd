package cli_test

import (
	"strings"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/testsupport"
)

const (
	exitSuccess      = 0
	exitBlocked      = 10
	exitUsage        = 64
	exitNoInput      = 66
	exitNoPermission = 77
	exitConfig       = 78
)

func expectExit(t *testing.T, result testsupport.Result, expected int) {
	t.Helper()
	if result.ExitCode != expected {
		t.Fatalf("exit code %d, expected %d\nstdout:\n%s\nstderr:\n%s", result.ExitCode, expected, result.Stdout, result.Stderr)
	}
}

func expectText(t *testing.T, text string, fragments ...string) {
	t.Helper()
	for _, fragment := range fragments {
		if !strings.Contains(text, fragment) {
			t.Fatalf("expected the output to contain %q, got:\n%s", fragment, text)
		}
	}
}

func rejectText(t *testing.T, text string, fragments ...string) {
	t.Helper()
	for _, fragment := range fragments {
		if strings.Contains(text, fragment) {
			t.Fatalf("expected the output not to contain %q, got:\n%s", fragment, text)
		}
	}
}

// TestFastPathManualRun reproduces the one run that proved the kernel by hand, with the real
// Go toolchain of the fixture behind the capabilities.
func TestFastPathManualRun(t *testing.T) {
	project := testsupport.NewProject(t, testsupport.Options{Capabilities: testsupport.GoCapabilities()})

	created := project.Must("demand", "create", "--title", "T", "--objective", "O", "--criterion", "C1")
	expectText(t, created.Stdout, "DEMAND-001 [created] T")
	project.Must("demand", "criterion", "--text", "tests pass", "--capability", "test.unit")
	classified := project.Must("demand", "classify", "--type", "feature-development", "--complexity", "XS", "--risk", "low")
	expectText(t, classified.Stdout, "created -> classified (moved)", "gate demand.classified: passed")
	next := project.Must("demand", "next")
	expectText(t, next.Stdout, "workflow: fast-path", "next state: execution", "ready to advance: true")
	advanced := project.Must("demand", "advance")
	expectText(t, advanced.Stdout, "classified -> execution (moved)")
	board := project.Must("task", "next")
	expectText(t, board.Stdout, "TASK-001", "ready")
	started := project.Must("task", "start", "TASK-001")
	expectText(t, started.Stdout, "ready -> implementing (moved)")

	project.Write(testsupport.SourceFile, strings.Replace(project.Read(testsupport.SourceFile), "first + second", "second + first", 1))

	refused := project.Run("task", "verify", "TASK-001")
	expectExit(t, refused, exitBlocked)
	expectText(t, refused.Stderr, "GATE_FAILED")
	expectText(t, refused.Stdout, "implementing -> rework-required", "criterion AC-001: not-verified", "criterion AC-002: passed (test.unit)")
	expectText(t, project.Must("task", "list").Stdout, "rework-required")

	project.Must("task", "start", "TASK-001")
	attested := project.Must("evidence", "attest", "AC-001", "--task", "TASK-001", "--observation", "checked by reading the code")
	expectText(t, attested.Stdout, "attestation", "AC-001")
	verified := project.Must("task", "verify", "TASK-001")
	expectText(t, verified.Stdout, "verifying -> verified (moved)", "gate task.verification: passed", "criterion AC-001: passed (attestation)")
	completed := project.Must("task", "complete", "TASK-001")
	expectText(t, completed.Stdout, "verified -> completed (moved)", "gate task.definition-of-done: passed")

	expectText(t, project.Must("demand", "advance").Stdout, "execution -> verification (moved)")
	demandVerified := project.Must("demand", "verify")
	expectText(t, demandVerified.Stdout, "verification: passed=true")
	expectText(t, project.Must("demand", "advance").Stdout, "verification -> delivery (moved)")

	delivery := project.Run("demand", "advance")
	expectExit(t, delivery, exitBlocked)
	expectText(t, delivery.Stderr, "GATE_FAILED")
	expectText(t, delivery.Stdout, "gate demand.delivery-satisfied: failed")
	expectText(t, project.Must("demand", "status").Stdout, "DEMAND-001 [delivery]")
}

// TestGuardsOfTheManualRun covers the guard decisions the manual run showed.
func TestGuardsOfTheManualRun(t *testing.T) {
	project := testsupport.NewProject(t, testsupport.Options{})
	project.FastPathDemand("C1")

	cases := []struct {
		name      string
		arguments []string
		exit      int
		stdout    string
	}{
		{"force push is denied", []string{"guard", "tool-use", "--command", "git push --force origin main"}, exitNoPermission, "deny"},
		{"writing the state store is denied", []string{"guard", "tool-use", "--path", ".sdd/state/asdd.db", "--access", "write"}, exitNoPermission, "deny"},
		{"reading the environment file is denied", []string{"guard", "tool-use", "--path", ".env", "--access", "read"}, exitNoPermission, "deny"},
		{"owner authority asks", []string{"guard", "tool-use", "--command", "asdd demand approve --authority user"}, exitSuccess, "ask"},
		{"a harmless command is allowed", []string{"guard", "tool-use", "--command", "go test ./..."}, exitSuccess, "allow"},
		{"stopping during execution is denied", []string{"guard", "completion"}, exitNoPermission, "deny"},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			result := project.Run(item.arguments...)
			expectExit(t, result, item.exit)
			expectText(t, result.Stdout, item.stdout)
		})
	}
}
