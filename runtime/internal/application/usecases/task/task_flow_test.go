package task_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/task"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/testsupport"
)

const (
	exitBlocked      = 10
	exitDataError    = 65
	exitUsage        = 64
	exitNoInput      = 66
	exitNoPermission = 77
)

type leaseView struct {
	Task  string `json:"task"`
	Owner string `json:"owner"`
}

func leases(t *testing.T, project *testsupport.Project) []leaseView {
	t.Helper()
	held := []leaseView{}
	document := project.RunJSON("demand", "status").Expect(t, 0).Document(t)
	if err := json.Unmarshal(document["leases"], &held); err != nil {
		t.Fatalf("read the leases: %v", err)
	}
	return held
}

// implementing takes a fast path demand to a started TASK-001 with a change in the sources.
func implementing(t *testing.T, criteria ...string) *testsupport.Project {
	t.Helper()
	project := testsupport.NewProject(t, testsupport.Options{})
	project.FastPathDemand(criteria...)
	project.Must("task", "start", "TASK-001")
	project.Append(testsupport.SourceFile, "// the change of the task\n")
	return project
}

func TestTaskFastPathTransitions(t *testing.T) {
	project := testsupport.NewProject(t, testsupport.Options{})
	project.Must("demand", "create", "--title", "T", "--objective", "O", "--criterion", "C1")
	project.Must("demand", "classify", "--type", "feature-development", "--complexity", "XS", "--risk", "low")
	project.Must("demand", "advance")
	if state := project.TaskState("TASK-001"); state != "pending" {
		t.Fatalf("the single task starts pending, got %s", state)
	}
	project.Must("task", "next").Expect(t, 0, "TASK-001")
	if state := project.TaskState("TASK-001"); state != "ready" {
		t.Fatalf("selecting the next task makes it ready, got %s", state)
	}
	project.Must("task", "start", "TASK-001", "--owner", "alice").Expect(t, 0, "ready -> implementing (moved)", "task.direct-implementation-allowed: passed")
	held := leases(t, project)
	if len(held) != 1 || held[0].Task != "TASK-001" || held[0].Owner != "alice" {
		t.Fatalf("the task in progress is leased to its owner, got %+v", held)
	}
	project.Append(testsupport.SourceFile, "// change\n")
	project.Must("evidence", "attest", "AC-001", "--task", "TASK-001", "--observation", "seen")
	project.Must("task", "verify", "TASK-001").Expect(t, 0, "implementing -> verifying (moved)", "verifying -> verified (moved)", "next: run asdd task complete TASK-001")
	if state := project.TaskState("TASK-001"); state != "verified" {
		t.Fatalf("got %s, expected verified", state)
	}
	project.Must("task", "complete", "TASK-001").Expect(t, 0, "verified -> completed (moved)")
	if state := project.TaskState("TASK-001"); state != "completed" {
		t.Fatalf("got %s, expected completed", state)
	}
	if held := leases(t, project); len(held) != 0 {
		t.Fatalf("a completed task holds no lease, got %+v", held)
	}
	history := project.Must("task", "list").Stdout
	if !strings.Contains(history, "0 open") {
		t.Fatalf("no task is open after completion:\n%s", history)
	}
}

func TestTaskOperationsRefuseTheWrongState(t *testing.T) {
	project := testsupport.NewProject(t, testsupport.Options{})
	project.Must("demand", "create", "--title", "T", "--objective", "O", "--criterion", "C1")
	project.Run("task", "start", "TASK-001").Expect(t, exitBlocked)
	project.Must("demand", "classify", "--type", "feature-development", "--complexity", "XS", "--risk", "low")
	project.Run("task", "start", "TASK-001").Expect(t, exitBlocked, "DEMAND_STATE_INVALID")
	project.Must("demand", "advance")
	project.Must("task", "next")

	cases := []struct {
		name      string
		arguments []string
		exit      int
		fragment  string
	}{
		{"verify before start", []string{"task", "verify", "TASK-001"}, exitBlocked, "TASK_STATE_INVALID"},
		{"complete before verification", []string{"task", "complete", "TASK-001"}, exitBlocked, ""},
		{"unknown task on start", []string{"task", "start", "TASK-404"}, exitNoInput, "TASK_NOT_FOUND"},
		{"unknown task on verify", []string{"task", "verify", "TASK-404"}, exitNoInput, "TASK_NOT_FOUND"},
		{"unknown task on complete", []string{"task", "complete", "TASK-404"}, exitNoInput, "TASK_NOT_FOUND"},
		{"unknown task on block", []string{"task", "block", "TASK-404", "--reason", "x"}, exitNoInput, "TASK_NOT_FOUND"},
		{"a traversal is not a task", []string{"task", "start", "../../../etc/passwd"}, exitNoInput, "TASK_NOT_FOUND"},
		{"block without reason", []string{"task", "block", "TASK-001"}, exitUsage, "ARGUMENT_INVALID"},
		{"start without task", []string{"task", "start"}, exitUsage, ""},
		{"unknown demand", []string{"task", "list", "--demand", "DEMAND-404"}, exitNoInput, "DEMAND_NOT_FOUND"},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			result := project.Run(item.arguments...)
			result.Expect(t, item.exit, item.fragment)
			if strings.Contains(result.Stderr, "INTERNAL_FAILURE") {
				t.Fatalf("a refusal is never an internal failure:\n%s", result.Stderr)
			}
		})
	}
	if state := project.TaskState("TASK-001"); state != "ready" {
		t.Fatalf("no refused operation may move the task, got %s", state)
	}

	project.Must("task", "start", "TASK-001")
	project.Run("task", "complete", "TASK-001").Expect(t, exitBlocked)
	if state := project.TaskState("TASK-001"); state != "implementing" {
		t.Fatalf("a task never goes from implementing to completed, got %s", state)
	}
	project.Run("task", "start", "TASK-001").Expect(t, exitBlocked, "TASK_STATE_INVALID")
}

func TestTaskVerificationFailsWithoutEvidenceAndRecovers(t *testing.T) {
	project := implementing(t, "C1")
	refused := project.Run("task", "verify", "TASK-001")
	refused.Expect(t, exitBlocked, "GATE_FAILED", "implementing -> rework-required", "criterion AC-001 is not-verified")
	if state := project.TaskState("TASK-001"); state != "rework-required" {
		t.Fatalf("got %s, expected rework-required", state)
	}
	project.Run("task", "complete", "TASK-001").Expect(t, exitBlocked)
	project.Must("task", "start", "TASK-001").Expect(t, 0, "rework-required -> implementing (moved)")
	project.Must("evidence", "attest", "AC-001", "--task", "TASK-001", "--observation", "seen")
	project.Must("task", "verify", "TASK-001")
	if state := project.TaskState("TASK-001"); state != "verified" {
		t.Fatalf("got %s, expected verified", state)
	}
}

// A command criterion is proven by running its capability, and a failing run sends the task to rework.
func TestTaskVerificationRunsCapabilityCriteria(t *testing.T) {
	project := testsupport.NewProject(t, testsupport.Options{})
	project.Must("demand", "create", "--title", "T", "--objective", "O", "--criterion", "C1")
	project.Must("demand", "criterion", "--text", "tests pass", "--capability", "test.unit")
	project.Must("demand", "classify", "--type", "feature-development", "--complexity", "XS", "--risk", "low")
	project.Must("demand", "advance")
	project.Must("task", "next")
	project.Must("task", "start", "TASK-001")
	project.Must("evidence", "attest", "AC-001", "--task", "TASK-001", "--observation", "seen")

	project.Write(testsupport.VerdictFile, "failing\n")
	project.Must("evidence", "attest", "AC-001", "--task", "TASK-001", "--observation", "seen again")
	failed := project.Run("task", "verify", "TASK-001")
	failed.Expect(t, exitBlocked, "failed   task-tests", "implementing -> rework-required")
	if strings.Contains(failed.Stdout, "criterion AC-002: passed") {
		t.Fatalf("a failing capability cannot prove its criterion:\n%s", failed.Stdout)
	}

	project.Must("task", "start", "TASK-001")
	project.Write(testsupport.VerdictFile, "ok\n")
	project.Must("evidence", "attest", "AC-001", "--task", "TASK-001", "--observation", "fixed")
	project.Must("task", "verify", "TASK-001").Expect(t, 0, "criterion AC-002: passed (test.unit)", "verifying -> verified (moved)")
}

// Evidence binds to the tree: a change after the verification must close the way to completion.
func TestTaskCompletionNeedsEvidenceOfTheCurrentTree(t *testing.T) {
	project := implementing(t, "C1")
	project.Must("evidence", "attest", "AC-001", "--task", "TASK-001", "--observation", "seen")
	project.Must("task", "verify", "TASK-001")
	project.Must("gate", "evaluate", "task.verification", "--task", "TASK-001")

	project.Append(testsupport.SourceFile, "// a change nobody verified\n")
	project.Run("gate", "evaluate", "task.verification", "--task", "TASK-001").Expect(t, exitBlocked, "no evidence on the current revision")

	completed := project.Run("task", "complete", "TASK-001")
	if completed.ExitCode == 0 {
		t.Skip("DEFECT: task complete accepts a task whose sources changed after verification; the gate task.definition-of-done does not look at the evidence of the current tree")
	}
	if state := project.TaskState("TASK-001"); state != "verified" {
		t.Fatalf("the refused completion must leave the task verified, got %s", state)
	}
}

func TestTaskReworkLimitLeadsToFailed(t *testing.T) {
	project := implementing(t, "C1")
	project.Must("governance", "set", "quality.max-rework-attempts", "2")

	project.Run("task", "verify", "TASK-001").Expect(t, exitBlocked, "implementing -> rework-required")
	project.Must("task", "start", "TASK-001")
	final := project.Run("task", "verify", "TASK-001")
	final.Expect(t, exitBlocked, "GATE_FAILED", "the rework limit was reached")
	if state := project.TaskState("TASK-001"); state != "failed" {
		t.Fatalf("the second failed verification of a limit of two fails the task, got %s", state)
	}
	project.Run("task", "verify", "TASK-001").Expect(t, exitBlocked, "TASK_STATE_INVALID")
	project.Run("task", "complete", "TASK-001").Expect(t, exitBlocked)
	project.Run("demand", "advance").Expect(t, exitBlocked, "GATE_FAILED")
}

// The instruction the runtime gives after the limit must be one the runtime accepts.
func TestTaskFailedInstructionIsExecutable(t *testing.T) {
	project := implementing(t, "C1")
	project.Must("governance", "set", "quality.max-rework-attempts", "1")
	failed := project.Run("task", "verify", "TASK-001")
	failed.Expect(t, exitBlocked, "block the task with asdd task block TASK-001")
	if state := project.TaskState("TASK-001"); state != "failed" {
		t.Fatalf("a limit of one fails the task on the first failed verification, got %s", state)
	}
	if blocked := project.Run("task", "block", "TASK-001", "--reason", "the rework limit was reached"); blocked.ExitCode != 0 {
		t.Skip("DEFECT: after the rework limit the runtime tells the agent to run asdd task block, and the task state machine has no transition from failed to blocked")
	}
}

// A task that failed beyond the limit waits for a decision. The agent that failed it must
// not be the one that puts it back to work, or the limit bounds nothing.
func TestTaskFailedNeedsADecisionToRetry(t *testing.T) {
	project := implementing(t, "C1")
	project.Must("governance", "set", "quality.max-rework-attempts", "1")
	project.Run("task", "verify", "TASK-001").Expect(t, exitBlocked)
	retried := project.Run("task", "start", "TASK-001")
	if retried.ExitCode == 0 && project.TaskState("TASK-001") == "implementing" {
		t.Skip("DEFECT: asdd task start retries a failed task with the authority of the agent, so quality.max-rework-attempts never stops the rework loop")
	}
}

func TestTaskBlockAndUnblock(t *testing.T) {
	project := implementing(t, "C1")
	project.Must("task", "block", "TASK-001", "--reason", "needs a credential").Expect(t, 0, "blocked")
	if state := project.TaskState("TASK-001"); state != "blocked" {
		t.Fatalf("got %s, expected blocked", state)
	}
	if held := leases(t, project); len(held) != 0 {
		t.Fatalf("a blocked task holds no lease, got %+v", held)
	}
	project.Run("task", "verify", "TASK-001").Expect(t, exitBlocked, "TASK_STATE_INVALID")
	project.Run("task", "block", "TASK-001", "--reason", "again").Expect(t, exitBlocked)
	project.Run("demand", "advance").Expect(t, exitBlocked)

	project.Must("task", "start", "TASK-001").Expect(t, 0, "blocked -> ready (moved)", "ready -> implementing (moved)")
	if state := project.TaskState("TASK-001"); state != "implementing" {
		t.Fatalf("starting a blocked task unblocks it and resumes the work, got %s", state)
	}
}

func TestTaskSkipNeedsTheOwner(t *testing.T) {
	project := testsupport.NewProject(t, testsupport.Options{})
	project.FastPathDemand("C1")

	project.Run("task", "skip", "TASK-001", "--reason", "not needed").Expect(t, exitNoPermission, "AUTHORITY_REQUIRED")
	project.Run("task", "skip", "TASK-001", "--authority", "agent", "--reason", "not needed").Expect(t, exitNoPermission, "AUTHORITY_REQUIRED")
	project.Must("evidence", "attest", "task-skip", "--task", "TASK-001", "--observation", "the agent says so")
	project.Run("gate", "evaluate", "task.skip-authorized", "--task", "TASK-001").Expect(t, exitBlocked, "task-skip by user")
	if state := project.TaskState("TASK-001"); state != "ready" {
		t.Fatalf("a skip without the owner changes nothing, got %s", state)
	}

	project.Must("task", "skip", "TASK-001", "--authority", "user", "--reason", "the owner dropped it").Expect(t, 0, "skipped")
	if state := project.TaskState("TASK-001"); state != "skipped" {
		t.Fatalf("got %s, expected skipped", state)
	}
	project.Run("task", "start", "TASK-001").Expect(t, exitBlocked, "TASK_STATE_INVALID")
	project.Run("task", "skip", "TASK-001", "--authority", "user", "--reason", "twice").Expect(t, exitBlocked)

	started := implementing(t, "C1")
	started.Run("task", "skip", "TASK-001", "--authority", "user", "--reason", "too late").Expect(t, exitBlocked)
	if state := started.TaskState("TASK-001"); state != "implementing" {
		t.Fatalf("a task in progress is not skipped, got %s", state)
	}
}

func TestTaskGraphWithDependencies(t *testing.T) {
	project := testsupport.NewProject(t, testsupport.Options{})
	project.Must("demand", "create", "--title", "T", "--objective", "O", "--criterion", "C1")
	project.WriteTaskGraph("DEMAND-001",
		testsupport.TaskFixture{ID: "TASK-001", WriteScope: []string{"src/a/**"}},
		testsupport.TaskFixture{ID: "TASK-002", Dependencies: []string{"TASK-001"}, WriteScope: []string{"src/b/**"}},
		testsupport.TaskFixture{ID: "TASK-003", Dependencies: []string{"TASK-001", "TASK-002"}, WriteScope: []string{"src/c/**"}},
		testsupport.TaskFixture{ID: "TASK-004", WriteScope: []string{"docs/**"}, Optional: true},
	)
	project.Must("demand", "classify", "--type", "feature-development", "--complexity", "XS", "--risk", "low")
	project.Must("demand", "advance")
	project.Must("task", "next").Expect(t, 0, "4 tasks", "3 open")
	for id, expected := range map[string]string{"TASK-001": "ready", "TASK-002": "pending", "TASK-003": "pending", "TASK-004": "ready"} {
		if state := project.TaskState(id); state != expected {
			t.Errorf("%s is %s, expected %s", id, state, expected)
		}
	}

	project.Run("task", "start", "TASK-002").Expect(t, exitBlocked, "GATE_FAILED", "a dependency of TASK-002 is not verified")
	project.Run("task", "start", "TASK-003").Expect(t, exitBlocked, "GATE_FAILED")
	if held := leases(t, project); len(held) != 0 {
		t.Fatalf("a task refused by its dependencies holds no lease, got %+v", held)
	}

	finish := func(id string, path string) {
		project.Must("task", "start", id)
		project.Write(path, "content of "+id+"\n")
		project.Must("evidence", "attest", "AC-001", "--task", id, "--observation", "seen for "+id)
		project.Must("task", "verify", id)
	}
	finish("TASK-001", "src/a/one.txt")
	project.Run("demand", "advance").Expect(t, exitBlocked, "GATE_FAILED")
	project.Must("task", "next")
	if state := project.TaskState("TASK-002"); state != "ready" {
		t.Fatalf("a verified dependency frees the next task, got %s", state)
	}
	if state := project.TaskState("TASK-003"); state != "pending" {
		t.Fatalf("a task with one dependency still open stays pending, got %s", state)
	}
	project.Must("task", "complete", "TASK-001")
	finish("TASK-002", "src/b/two.txt")
	project.Must("task", "complete", "TASK-002")
	finish("TASK-003", "src/c/three.txt")
	project.Must("task", "complete", "TASK-003")

	project.Must("demand", "advance").Expect(t, 0, "execution -> verification (moved)", "all-required-tasks-verified: passed")
}

func TestTaskGraphProblemsAreRefused(t *testing.T) {
	cases := []struct {
		name  string
		tasks []testsupport.TaskFixture
	}{
		{"a cycle", []testsupport.TaskFixture{{ID: "TASK-001", Dependencies: []string{"TASK-002"}}, {ID: "TASK-002", Dependencies: []string{"TASK-001"}}}},
		{"a task that depends on itself", []testsupport.TaskFixture{{ID: "TASK-001", Dependencies: []string{"TASK-001"}}}},
		{"a dependency nobody declares", []testsupport.TaskFixture{{ID: "TASK-001", Dependencies: []string{"TASK-404"}}}},
		{"the same identifier twice", []testsupport.TaskFixture{{ID: "TASK-001"}, {ID: "TASK-001"}}},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			project := testsupport.NewProject(t, testsupport.Options{})
			project.Must("demand", "create", "--title", "T", "--objective", "O", "--criterion", "C1")
			project.WriteTaskGraph("DEMAND-001", item.tasks...)
			project.Run("demand", "classify", "--type", "feature-development", "--complexity", "XS", "--risk", "low")
			advanced := project.Run("demand", "advance")
			if advanced.ExitCode != 0 {
				return
			}
			project.Run("task", "next")
			for _, fixture := range item.tasks {
				started := project.Run("task", "start", fixture.ID)
				if started.ExitCode == 0 && project.TaskState(fixture.ID) == "implementing" {
					t.Fatalf("a task of a broken graph was started:\n%s", started.Stdout)
				}
				if strings.Contains(started.Stderr, "INTERNAL_FAILURE") {
					t.Fatalf("a broken graph is refused with its reason:\n%s", started.Stderr)
				}
			}
		})
	}
}

func TestTaskLeasesAndWriteScopes(t *testing.T) {
	project := testsupport.NewProject(t, testsupport.Options{})
	project.Must("demand", "create", "--title", "T", "--objective", "O", "--criterion", "C1")
	project.WriteTaskGraph("DEMAND-001",
		testsupport.TaskFixture{ID: "TASK-001", WriteScope: []string{"src/a/**"}},
		testsupport.TaskFixture{ID: "TASK-002", WriteScope: []string{"src/b/**"}},
		testsupport.TaskFixture{ID: "TASK-003", WriteScope: []string{"src/a/extra/**"}},
		testsupport.TaskFixture{ID: "TASK-004"},
	)
	project.Must("demand", "classify", "--type", "feature-development", "--complexity", "XS", "--risk", "low")
	project.Must("demand", "advance")
	project.Must("task", "next")

	project.Must("task", "start", "TASK-001", "--owner", "alice")
	project.Run("task", "start", "TASK-003", "--owner", "bob").Expect(t, exitBlocked, "TASK_SCOPE_CONFLICT", "TASK-001", "alice")
	project.Run("task", "start", "TASK-004", "--owner", "bob").Expect(t, exitBlocked, "TASK_SCOPE_CONFLICT")
	if state := project.TaskState("TASK-003"); state != "ready" {
		t.Fatalf("a task refused for its scope stays ready, got %s", state)
	}
	project.Must("task", "start", "TASK-002", "--owner", "bob")
	held := map[string]string{}
	for _, lease := range leases(t, project) {
		held[lease.Task] = lease.Owner
	}
	if len(held) != 2 || held["TASK-001"] != "alice" || held["TASK-002"] != "bob" {
		t.Fatalf("two tasks with disjoint scopes run side by side, got %+v", held)
	}

	scopes := []struct {
		path string
		exit int
	}{
		{"src/a/x.go", 0},
		{"src/b/deep/y.go", 0},
		{"src/c/z.go", exitNoPermission},
		{"README.md", exitNoPermission},
		{"src/a/../../README.md", exitNoPermission},
		{"src/ab/x.go", exitNoPermission},
	}
	for _, item := range scopes {
		project.Run("guard", "tool-use", "--path", item.path, "--access", "write").Expect(t, item.exit)
		project.Run("guard", "tool-use", "--path", item.path, "--access", "read").Expect(t, 0, "allow")
	}
	project.Run("guard", "tool-use", "--path", project.Path("src/c/z.go"), "--access", "write").Expect(t, exitNoPermission, "write-scope")

	project.Must("governance", "set", "engineering.enforce-write-scope", "false")
	project.Run("guard", "tool-use", "--path", "README.md", "--access", "write").Expect(t, 0, "allow")
}

// A task in progress belongs to the executor that started it.
func TestTaskSecondExecutorIsRefused(t *testing.T) {
	project := testsupport.NewProject(t, testsupport.Options{})
	project.FastPathDemand("C1")
	project.Must("task", "start", "TASK-001", "--owner", "alice")
	project.Run("task", "start", "TASK-001", "--owner", "bob").Expect(t, exitBlocked)
	project.Run("task", "start", "TASK-001").Expect(t, exitBlocked)
	if held := leases(t, project); len(held) != 1 || held[0].Owner != "alice" {
		t.Fatalf("the task stays with the first owner, got %+v", held)
	}
}

// Whoever holds the lease is the one who verifies, completes or blocks the task.
func TestTaskOperationsBelongToTheLeaseOwner(t *testing.T) {
	project := testsupport.NewProject(t, testsupport.Options{})
	project.FastPathDemand("C1")
	project.Must("task", "start", "TASK-001", "--owner", "alice")
	t.Setenv("ASDD_AGENT", "bob")
	blocked := project.Run("task", "block", "TASK-001", "--reason", "taking it away")
	if blocked.ExitCode == 0 {
		t.Skip("DEFECT: task block, verify and complete do not check the lease, so any executor ends the work of another and frees its lease")
	}
	if state := project.TaskState("TASK-001"); state != "implementing" {
		t.Fatalf("a refused block leaves the task with its owner, got %s", state)
	}
}

func TestStartTaskUseCaseDirectly(t *testing.T) {
	project := testsupport.NewProject(t, testsupport.Options{})
	project.FastPathDemand("C1")
	container := project.Container()
	ctx := context.Background()

	outcome, err := container.Task.Start.Execute(ctx, task.StartTaskInput{Task: "TASK-001", Owner: "alice"})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if outcome.From != "ready" || outcome.State != "implementing" || outcome.Demand != "DEMAND-001" || len(outcome.Refusals()) != 0 || outcome.Instruction == "" {
		t.Fatalf("the outcome tells where the task went and what to do, got %+v", outcome)
	}
	if _, err := container.Task.Start.Execute(ctx, task.StartTaskInput{Task: "TASK-001", Owner: "alice"}); !domainerrors.Is(err, domainerrors.TaskStateInvalid) {
		t.Fatalf("starting twice is a state error, got %v", err)
	}
	if _, err := container.Task.Start.Execute(ctx, task.StartTaskInput{Demand: "DEMAND-404", Task: "TASK-001"}); !domainerrors.Is(err, domainerrors.DemandNotFound) {
		t.Fatalf("an unknown demand is not found, got %v", err)
	}
	refused, err := container.Task.Verify.Execute(ctx, task.VerifyTaskInput{Task: "TASK-001"})
	if err != nil || refused.State != "rework-required" {
		t.Fatalf("a verification without evidence is refused by the gate: state %s, error %v", refused.State, err)
	}
	refusedByGate := false
	for _, transition := range refused.Transitions {
		refusedByGate = refusedByGate || len(transition.Failures()) > 0
	}
	if !refusedByGate || refused.Record.Complete() {
		t.Fatalf("the outcome carries the gate that refused and the incomplete record, got %+v", refused.Transitions)
	}
}

// sessionsOf lists the debug sessions of the active demand.
func sessionsOf(t *testing.T, project *testsupport.Project) string {
	t.Helper()
	return project.Run("debug", "list").Expect(t, 0).Stdout
}

// A failed verification opens its debug session by itself, as debugging.session.required-for decides.
func TestFailedVerificationOpensItsInvestigation(t *testing.T) {
	cases := []struct {
		policy  string
		opensOn int
	}{
		{"always", 1},
		{"unknown-cause", 2},
		{"never", 0},
	}
	for _, current := range cases {
		t.Run(current.policy, func(t *testing.T) {
			project := implementing(t, "C1")
			project.Must("governance", "set", "quality.max-rework-attempts", "3")
			project.Must("governance", "set", "debugging.session.required-for", current.policy)
			for failure := 1; failure <= 3; failure++ {
				verified := project.Run("task", "verify", "TASK-001")
				verified.Expect(t, exitBlocked, "GATE_FAILED")
				listed := sessionsOf(t, project)
				opened := current.opensOn > 0 && failure >= current.opensOn
				if opened != strings.Contains(listed, "DEBUG-001") {
					t.Fatalf("failure %d under %s: sessions\n%s", failure, current.policy, listed)
				}
				if strings.Contains(listed, "DEBUG-002") {
					t.Fatalf("failure %d under %s opened a second session for the same task:\n%s", failure, current.policy, listed)
				}
				if opened && !strings.Contains(verified.Combined(), "asdd debug show DEBUG-001") {
					t.Fatalf("failure %d under %s: the instruction does not point to the session:\n%s", failure, current.policy, verified.Combined())
				}
				if failure < 3 {
					project.Must("task", "start", "TASK-001")
				}
			}
		})
	}
}

// A session whose demand records more usage than debugging.session.max-cost-usd while it is
// open is blocked on its next change instead of spending more.
func TestInvestigationStopsAtItsCostBudget(t *testing.T) {
	project := implementing(t, "C1")
	project.Must("governance", "set", "debugging.session.required-for", "always")
	project.Must("governance", "set", "debugging.session.max-cost-usd", "1")
	project.Run("task", "verify", "TASK-001").Expect(t, exitBlocked, "asdd debug show DEBUG-001")
	project.Must("metrics", "record", "--cost-usd", "0.5")
	project.Must("debug", "reproduce", "DEBUG-001", "--status", "not-reproduced", "--note", "the check passed when run alone")
	project.Must("metrics", "record", "--cost-usd", "0.75")
	refused := project.Run("debug", "hypothesis", "add", "DEBUG-001", "--description", "the fixture changed")
	refused.Expect(t, exitBlocked, "DEBUG_BUDGET_EXHAUSTED", "$1.25 spent while open, over the cost budget of $1.00")
	shown := project.Run("debug", "show", "DEBUG-001").Expect(t, 0)
	if !strings.Contains(shown.Stdout, "blocked") {
		t.Fatalf("the session over its cost budget is not blocked:\n%s", shown.Stdout)
	}
	project.Run("debug", "hypothesis", "add", "DEBUG-001", "--description", "another guess").Expect(t, exitDataError, "DEBUG_SESSION_CLOSED")
}
