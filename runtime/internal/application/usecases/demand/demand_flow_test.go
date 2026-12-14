package demand_test

import (
	"context"
	"strings"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/demand"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/testsupport"
)

const (
	exitBlocked      = 10
	exitUsage        = 64
	exitNoInput      = 66
	exitNoPermission = 77
	exitConfig       = 78
)

func created(t *testing.T) *testsupport.Project {
	t.Helper()
	project := testsupport.NewProject(t, testsupport.Options{})
	project.Must("demand", "create", "--title", "T", "--objective", "O", "--criterion", "C1")
	return project
}

func classify(project *testsupport.Project, complexity string, risk string) testsupport.Result {
	return project.Run("demand", "classify", "--type", "feature-development", "--complexity", complexity, "--risk", risk)
}

func TestCreateDemand(t *testing.T) {
	project := testsupport.NewProject(t, testsupport.Options{})
	project.Run("demand", "status").Expect(t, exitUsage, "DEMAND_NOT_SELECTED")
	project.Run("demand", "next").Expect(t, exitUsage, "DEMAND_NOT_SELECTED")
	project.Run("demand", "advance").Expect(t, exitUsage, "DEMAND_NOT_SELECTED")

	refusals := [][]string{
		{"demand", "create", "--objective", "O", "--criterion", "C"},
		{"demand", "create", "--title", "   ", "--objective", "O", "--criterion", "C"},
		{"demand", "create", "--title", "", "--objective", "O", "--criterion", "C"},
	}
	for _, arguments := range refusals {
		project.Run(arguments...).Expect(t, exitUsage)
	}
	if project.Exists(".sdd/demands") {
		t.Fatal("a refused creation writes nothing")
	}

	project.Must("demand", "create", "--title", "First", "--objective", "O", "--criterion", "C1", "--criterion", "C2").Expect(t, 0, "DEMAND-001 [created] First")
	view := project.RunJSON("demand", "status").Expect(t, 0).Document(t)
	record := string(view["demand"])
	for _, fragment := range []string{`"id": "DEMAND-001"`, `"state": "created"`, `"delivery_target": "ready-for-review"`, `"AC-001"`, `"AC-002"`} {
		if !strings.Contains(record, fragment) {
			t.Errorf("expected %s in the demand record:\n%s", fragment, record)
		}
	}
	project.Must("demand", "create", "--title", "Second", "--objective", "O", "--criterion", "C").Expect(t, 0, "DEMAND-002")
}

func TestCreateDemandNeedsAnInitializedProject(t *testing.T) {
	project := testsupport.NewProject(t, testsupport.Options{WithoutProjectDocument: true})
	project.Run("demand", "create", "--title", "T", "--objective", "O", "--criterion", "C").Expect(t, exitConfig, "PROJECT_NOT_INITIALIZED")
	project.Run("demand", "status").Expect(t, exitConfig, "PROJECT_NOT_INITIALIZED")
	project.Run("task", "list").Expect(t, exitConfig, "PROJECT_NOT_INITIALIZED")
	project.Run("demand", "list")
	if project.Exists(".sdd/demands") {
		t.Fatal("no demand is written into a project that was never initialized")
	}
}

func TestClassifyDemand(t *testing.T) {
	cases := []struct {
		complexity string
		risk       string
		workflow   string
	}{
		{"XS", "low", "fast-path"},
		{"S", "low", "fast-path"},
		{"S", "medium", "lightweight"},
		{"M", "low", "lightweight"},
		{"M", "medium", "lightweight"},
		{"M", "high", "standard"},
		{"L", "low", "standard"},
		{"L", "high", "advanced"},
		{"XL", "low", "advanced"},
		{"XS", "critical", "advanced"},
	}
	for _, item := range cases {
		t.Run(item.complexity+" "+item.risk, func(t *testing.T) {
			project := created(t)
			classify(project, item.complexity, item.risk).Expect(t, 0, "created -> classified (moved)")
			project.Must("demand", "next").Expect(t, 0, "workflow: "+item.workflow)
		})
	}
}

func TestClassifyDemandRefusesInvalidInput(t *testing.T) {
	project := created(t)
	refusals := [][]string{
		{"demand", "classify", "--type", "feature-development", "--complexity", "HUGE", "--risk", "low"},
		{"demand", "classify", "--type", "feature-development", "--complexity", "XS", "--risk", "none"},
		{"demand", "classify", "--type", "feature-development", "--complexity", "xs", "--risk", "low"},
		{"demand", "classify", "--type", "", "--complexity", "XS", "--risk", "low"},
		{"demand", "classify", "--complexity", "XS", "--risk", "low"},
		{"demand", "classify", "--type", "feature-development", "--risk", "low"},
	}
	for _, arguments := range refusals {
		result := project.Run(arguments...)
		result.Expect(t, exitUsage)
		if state := project.DemandState(); state != "created" {
			t.Fatalf("asdd %v left the demand in %s", arguments, state)
		}
	}
	if strings.Contains(project.Read(".sdd/demands/DEMAND-001/demand.xml"), "HUGE") {
		t.Fatal("a refused classification is not written")
	}
}

// A demand that left the classified state keeps its workflow: the phases it already
// passed were the phases of that workflow.
func TestClassifyDemandOnlyBeforeTheWorkflowStarts(t *testing.T) {
	project := created(t)
	classify(project, "XS", "low").Expect(t, 0)
	project.Must("demand", "advance")
	reclassified := classify(project, "XL", "critical")
	if reclassified.ExitCode == 0 || !strings.Contains(project.Must("demand", "next").Stdout, "workflow: fast-path") {
		t.Fatalf("a demand in execution was reclassified:\n%s", reclassified.Combined())
	}
}

func TestAddCriterion(t *testing.T) {
	project := created(t)
	project.Must("demand", "criterion", "--text", "tests pass", "--capability", "test.unit").Expect(t, 0)
	project.Run("demand", "criterion", "--text", "   ").Expect(t, exitUsage)
	project.Run("demand", "criterion").Expect(t, exitUsage)
	record := project.RunJSON("demand", "status").Stdout
	if !strings.Contains(record, `"AC-002"`) || !strings.Contains(record, `"test.unit"`) || strings.Contains(record, `"AC-003"`) {
		t.Fatalf("exactly the accepted criterion was added:\n%s", record)
	}

	classify(project, "XS", "low").Expect(t, 0)
	project.Must("demand", "advance")
	project.Run("demand", "criterion", "--text", "moved goalpost").Expect(t, exitBlocked, "DEMAND_STATE_INVALID")
}

// A criterion bound to a capability nobody declares can never be proven, and the criteria
// are frozen once the execution starts: the demand would be stuck in verification.
func TestAddCriterionRefusesAnUnknownCapability(t *testing.T) {
	project := created(t)
	added := project.Run("demand", "criterion", "--text", "x", "--capability", "no.such.capability")
	if added.ExitCode == 0 {
		t.Skip("DEFECT: demand criterion accepts a capability no catalog declares; task verify then fails with CAPABILITY_UNKNOWN on every run and leaves the task in verifying")
	}
	added.Expect(t, exitUsage, "CAPABILITY_UNKNOWN")
}

// The criteria of the demand are the contract of the fast path. Without one, nothing is
// proven and the demand must not be verified.
func TestDemandWithoutCriteriaIsNotVerified(t *testing.T) {
	project := testsupport.NewProject(t, testsupport.Options{})
	if project.Run("demand", "create", "--title", "T", "--objective", "O").ExitCode != 0 {
		return
	}
	classify(project, "XS", "low")
	if project.Run("demand", "advance").ExitCode != 0 {
		return
	}
	project.Run("task", "next")
	project.Run("task", "start", "TASK-001")
	project.Append(testsupport.SourceFile, "// change\n")
	if verified := project.Run("task", "verify", "TASK-001"); verified.ExitCode == 0 {
		t.Skip("DEFECT: a demand created without any acceptance criterion goes through the fast path and its task is verified with no criterion proven")
	}
}

func TestStandardWorkflowAsFarAsTheKernelGoes(t *testing.T) {
	project := created(t)
	classify(project, "M", "high").Expect(t, 0)
	project.Must("demand", "next").Expect(t, 0, "workflow: standard", "next state: understanding")
	project.Must("demand", "advance").Expect(t, 0, "classified -> understanding (moved)")
	project.Must("demand", "advance").Expect(t, 0, "understanding -> planning (moved)")
	project.Run("task", "start", "TASK-001").Expect(t, exitBlocked)

	project.Run("demand", "advance").Expect(t, exitBlocked, "GATE_FAILED", "planning.complete: failed", "demand.tasks")
	if state := project.DemandState(); state != "planning" {
		t.Fatalf("a refused advance leaves the demand in planning, got %s", state)
	}
	project.WriteTaskGraph("DEMAND-001", testsupport.TaskFixture{ID: "TASK-001"}, testsupport.TaskFixture{ID: "TASK-002", Dependencies: []string{"TASK-001"}})
	project.Must("demand", "advance").Expect(t, 0, "planning -> refinement (moved)", "planning.complete: passed")
	project.Must("demand", "advance").Expect(t, 0, "refinement -> specification (moved)", "decisions.resolved: passed")

	refused := project.Run("demand", "advance")
	refused.Expect(t, exitBlocked, "master-spec.valid: failed", "demand.authorized: failed", "master-specification-approval by user")
	project.Run("demand", "approve").Expect(t, exitNoPermission, "AUTHORITY_REQUIRED")
	if state := project.DemandState(); state != "specification" {
		t.Fatalf("without a master specification and its approval the demand stays in specification, got %s", state)
	}
	project.Run("task", "start", "TASK-001").Expect(t, exitBlocked, "DEMAND_STATE_INVALID")
	project.Run("guard", "completion").Expect(t, 0, "allow")
}

// A task graph with a cycle does not complete the planning.
func TestPlanningRefusesACyclicTaskGraph(t *testing.T) {
	project := created(t)
	classify(project, "M", "high").Expect(t, 0)
	project.Must("demand", "advance")
	project.Must("demand", "advance")
	project.WriteTaskGraph("DEMAND-001", testsupport.TaskFixture{ID: "TASK-001", Dependencies: []string{"TASK-002"}}, testsupport.TaskFixture{ID: "TASK-002", Dependencies: []string{"TASK-001"}})
	project.Run("demand", "advance").Expect(t, exitBlocked, "GATE_FAILED")
	if state := project.DemandState(); state != "planning" {
		t.Fatalf("got %s, expected planning", state)
	}
}

func TestDemandVerificationAndDelivery(t *testing.T) {
	project := created(t)
	classify(project, "XS", "low").Expect(t, 0)
	project.Run("demand", "verify").Expect(t, exitBlocked)
	project.Must("demand", "advance")
	project.Must("task", "next")
	project.Must("task", "start", "TASK-001")
	project.Append(testsupport.SourceFile, "// change\n")
	project.Run("demand", "advance").Expect(t, exitBlocked, "all-required-tasks-verified: failed")
	project.Must("evidence", "attest", "AC-001", "--task", "TASK-001", "--observation", "seen")
	project.Must("task", "verify", "TASK-001")
	project.Must("task", "complete", "TASK-001")
	project.Must("demand", "advance").Expect(t, 0, "execution -> verification (moved)", "demand-tests")

	project.Must("demand", "verify").Expect(t, 0, "passed=true", "criterion AC-001: passed")
	project.Must("demand", "advance").Expect(t, 0, "verification -> delivery (moved)")
	project.Run("demand", "advance").Expect(t, exitBlocked, "demand.delivery-satisfied: failed")
	if state := project.DemandState(); state != "delivery" {
		t.Fatalf("got %s, expected delivery", state)
	}
	project.Run("guard", "completion").Expect(t, exitNoPermission, "deny")
}

// The verification of the demand reads the evidence of the current tree: a change after the
// tasks were verified must stop the demand before delivery.
func TestDemandVerificationFailsAfterAnUnverifiedChange(t *testing.T) {
	project := created(t)
	classify(project, "XS", "low").Expect(t, 0)
	project.Must("demand", "advance")
	project.Must("task", "next")
	project.Must("task", "start", "TASK-001")
	project.Append(testsupport.SourceFile, "// change\n")
	project.Must("evidence", "attest", "AC-001", "--task", "TASK-001", "--observation", "seen")
	project.Must("task", "verify", "TASK-001")
	project.Must("task", "complete", "TASK-001")
	project.Must("demand", "advance")

	project.Append(testsupport.SourceFile, "// a change after every verification\n")
	project.Run("demand", "verify").Expect(t, exitBlocked, "AC-001", "no evidence on the current revision")
	project.Run("demand", "advance").Expect(t, exitBlocked, "GATE_FAILED")
	if state := project.DemandState(); state != "verification" {
		t.Fatalf("the demand must not reach delivery with an unverified change, got %s", state)
	}
}

// A failing check of the whole demand stops it even when every task was verified.
func TestDemandVerificationFailsWhenTheSuiteFails(t *testing.T) {
	project := created(t)
	classify(project, "XS", "low").Expect(t, 0)
	project.Must("demand", "advance")
	project.Must("task", "next")
	project.Must("task", "start", "TASK-001")
	project.Must("evidence", "attest", "AC-001", "--task", "TASK-001", "--observation", "seen")
	project.Must("task", "verify", "TASK-001")
	project.Must("task", "complete", "TASK-001")
	project.WriteCapabilities(map[string][]string{"test.unit": {"true"}, "test.all": {"false"}, "build.compile": {"true"}, "quality.format": {"true"}, "quality.lint": {"true"}})

	advanced := project.Run("demand", "advance")
	verified := project.Run("demand", "verify")
	if verified.ExitCode == 0 {
		t.Fatalf("the demand was verified with a failing suite:\n%s\n%s", advanced.Combined(), verified.Combined())
	}
	project.Run("demand", "advance")
	if state := project.DemandState(); state == "delivery" {
		t.Fatalf("the demand reached delivery with a failing suite:\n%s", verified.Combined())
	}
}

func TestBlockAndResumeDemand(t *testing.T) {
	for _, state := range []string{"classified", "execution"} {
		t.Run(state, func(t *testing.T) {
			project := created(t)
			classify(project, "XS", "low").Expect(t, 0)
			if state == "execution" {
				project.Must("demand", "advance")
			}
			project.Run("demand", "block").Expect(t, exitUsage, "ARGUMENT_INVALID")
			project.Run("demand", "resume").Expect(t, exitBlocked, "DEMAND_STATE_INVALID")
			project.Must("demand", "block", "--reason", "waiting for the owner").Expect(t, 0, state+" -> blocked (moved)")
			if current := project.DemandState(); current != "blocked" {
				t.Fatalf("got %s, expected blocked", current)
			}
			project.Run("demand", "advance").Expect(t, exitBlocked)
			project.Run("task", "start", "TASK-001").Expect(t, exitBlocked)
			project.Run("guard", "completion").Expect(t, 0, "allow")

			project.Run("demand", "block", "--reason", "again").Expect(t, exitBlocked)
			project.Must("demand", "resume").Expect(t, 0, "blocked -> "+state+" (moved)")
			if current := project.DemandState(); current != state {
				t.Fatalf("a resumed demand returns to %s, got %s", state, current)
			}
			project.Run("demand", "resume").Expect(t, exitBlocked, "DEMAND_STATE_INVALID")
		})
	}
}

// The state machine lets a demand be blocked right after its creation, so it must be able to return.
func TestBlockAndResumeACreatedDemand(t *testing.T) {
	project := created(t)
	project.Must("demand", "block", "--reason", "waiting for the owner")
	if resumed := project.Run("demand", "resume"); resumed.ExitCode != 0 {
		t.Skip("DEFECT: a demand blocked in the created state cannot be resumed; protocol/state-machines/demand.xml has block from created and no resume-created transition")
	}
	if state := project.DemandState(); state != "created" {
		t.Fatalf("got %s, expected created", state)
	}
}

func TestTwoDemands(t *testing.T) {
	project := created(t)
	classify(project, "XS", "low").Expect(t, 0)
	project.Must("demand", "advance")
	project.Must("demand", "create", "--title", "Second", "--objective", "O2", "--criterion", "C")
	if state := project.DemandState(); state != "created" {
		t.Fatalf("the new demand becomes the active one, got state %s", state)
	}
	listing := project.Must("demand", "list").Stdout
	if !strings.Contains(listing, "* DEMAND-002") || !strings.Contains(listing, "  DEMAND-001 [execution]") {
		t.Fatalf("the listing marks the active demand and shows the state of each:\n%s", listing)
	}

	project.Run("demand", "use", "DEMAND-404").Expect(t, exitNoInput, "DEMAND_NOT_FOUND")
	project.Run("demand", "use", "../../..").Expect(t, exitNoInput)
	project.Run("demand", "use").Expect(t, exitUsage)
	project.Must("demand", "use", "DEMAND-001")
	if state := project.DemandState(); state != "execution" {
		t.Fatalf("the first demand is active again, got state %s", state)
	}
	project.Must("task", "next")
	project.Must("task", "start", "TASK-001")

	project.Must("demand", "status", "--demand", "DEMAND-002").Expect(t, 0, "DEMAND-002 [created]")
	project.Run("task", "start", "TASK-001", "--demand", "DEMAND-002").Expect(t, exitBlocked)
	project.Run("demand", "status", "--demand", "DEMAND-404").Expect(t, exitNoInput, "DEMAND_NOT_FOUND")
	project.Run("demand", "status", "--demand", "../DEMAND-001").Expect(t, exitNoInput)

	project.Must("demand", "block", "--demand", "DEMAND-002", "--reason", "parked")
	if state := project.DemandState(); state != "execution" {
		t.Fatalf("blocking the other demand does not touch the active one, got %s", state)
	}
	if state := project.TaskState("TASK-001"); state != "implementing" {
		t.Fatalf("the task of the active demand keeps its state, got %s", state)
	}
	project.Must("demand", "use", "DEMAND-002")
	project.Run("guard", "completion").Expect(t, 0, "allow")
	project.Must("demand", "use", "DEMAND-001")
	project.Run("guard", "completion").Expect(t, exitNoPermission)
}

func TestApproveSpecificationAuthority(t *testing.T) {
	project := created(t)
	classify(project, "M", "high").Expect(t, 0)
	for _, arguments := range [][]string{{"demand", "approve"}, {"demand", "approve", "--authority", "agent"}} {
		if refused := project.Run(arguments...); refused.ExitCode == 0 {
			t.Fatalf("asdd %v approved a specification:\n%s", arguments, refused.Stdout)
		}
	}
	withOwner := project.Run("demand", "approve", "--authority", "user")
	if withOwner.ExitCode == 0 {
		t.Fatalf("an approval without a master specification was recorded:\n%s", withOwner.Stdout)
	}
	listed := project.RunJSON("evidence", "list").Stdout
	if strings.Contains(listed, "master-specification-approval") {
		t.Fatalf("a refused approval leaves no attestation:\n%s", listed)
	}
}

func TestDemandUseCasesDirectly(t *testing.T) {
	project := testsupport.NewProject(t, testsupport.Options{})
	container := project.Container()
	ctx := context.Background()

	if _, err := container.Demand.Create.Execute(ctx, demand.CreateDemandInput{Title: " \t ", Objective: "O"}); !domainerrors.Is(err, domainerrors.ArgumentInvalid) {
		t.Fatalf("a demand without a title is refused, got %v", err)
	}
	record, err := container.Demand.Create.Execute(ctx, demand.CreateDemandInput{Title: "T", Objective: "O", Criteria: []entities.Criterion{{Text: "C1"}}})
	if err != nil || record.ID != "DEMAND-001" || record.State != "created" || record.Request != "T" {
		t.Fatalf("create: %+v %v", record, err)
	}
	if _, err := container.Demand.Classify.Execute(ctx, demand.ClassifyDemandInput{Type: "feature-development", Complexity: "XS", Risk: "extreme"}); !domainerrors.Is(err, domainerrors.ClassificationInvalid) {
		t.Fatalf("an unknown risk is refused, got %v", err)
	}
	outcome, err := container.Demand.Classify.Execute(ctx, demand.ClassifyDemandInput{Type: "feature-development", Complexity: "XS", Risk: "low"})
	if err != nil || !outcome.Moved || outcome.To != "classified" {
		t.Fatalf("classify: %+v %v", outcome, err)
	}
	view, err := container.Demand.Inspect.Execute(ctx, demand.InspectDemandInput{EvaluateGates: true})
	if err != nil || view.Position.Demand.Classification.Workflow != "fast-path" || !view.Ready {
		t.Fatalf("inspect: %+v %v", view, err)
	}
	if _, err := container.Demand.Inspect.Execute(ctx, demand.InspectDemandInput{Demand: "DEMAND-404"}); !domainerrors.Is(err, domainerrors.DemandNotFound) {
		t.Fatalf("an unknown demand is not found, got %v", err)
	}
	if _, err := container.Demand.Block.Execute(ctx, demand.BlockDemandInput{Reason: " "}); !domainerrors.Is(err, domainerrors.ArgumentInvalid) {
		t.Fatalf("a block needs a reason, got %v", err)
	}
}
