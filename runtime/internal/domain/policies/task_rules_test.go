package policies_test

import (
	"strconv"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

func taskIdentifiers(tasks []entities.Task) []string {
	identifiers := []string{}
	for _, task := range tasks {
		identifiers = append(identifiers, task.ID)
	}
	return identifiers
}

func sameTexts(left []string, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func TestTaskRulesDependenciesSatisfied(t *testing.T) {
	rules := policies.TaskRules{}
	cases := []struct {
		name         string
		dependencies []string
		states       map[string]string
		satisfied    bool
	}{
		{"no dependency", nil, map[string]string{}, true},
		{"verified dependency", []string{"TASK-001"}, map[string]string{"TASK-001": policies.TaskVerified}, true},
		{"completed dependency", []string{"TASK-001"}, map[string]string{"TASK-001": policies.TaskCompleted}, true},
		{"skipped dependency", []string{"TASK-001"}, map[string]string{"TASK-001": policies.TaskSkipped}, true},
		{"implementing dependency", []string{"TASK-001"}, map[string]string{"TASK-001": policies.TaskImplementing}, false},
		{"failed dependency", []string{"TASK-001"}, map[string]string{"TASK-001": policies.TaskFailed}, false},
		{"blocked dependency", []string{"TASK-001"}, map[string]string{"TASK-001": policies.TaskBlocked}, false},
		{"one of two is not done", []string{"TASK-001", "TASK-002"}, map[string]string{"TASK-001": policies.TaskCompleted, "TASK-002": policies.TaskVerifying}, false},
		{"a dependency nobody knows", []string{"TASK-404"}, map[string]string{}, false},
		{"a dependency in a state nobody knows", []string{"TASK-001"}, map[string]string{"TASK-001": "done"}, false},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			if rules.DependenciesSatisfied(entities.Task{ID: "TASK-009", Dependencies: item.dependencies}, item.states) != item.satisfied {
				t.Fatalf("expected satisfied=%v", item.satisfied)
			}
		})
	}
}

func TestTaskRulesOpenAndWorkable(t *testing.T) {
	rules := policies.TaskRules{}
	states := []string{policies.TaskPending, policies.TaskReady, policies.TaskSpecifying, policies.TaskSpecified, policies.TaskImplementing, policies.TaskVerifying, policies.TaskVerified, policies.TaskCompleted, policies.TaskBlocked, policies.TaskFailed, policies.TaskReworkRequired, policies.TaskSkipped}
	graph := entities.TaskGraph{}
	current := map[string]string{}
	for index, state := range states {
		id := "TASK-" + strconv.Itoa(index)
		graph.Tasks = append(graph.Tasks, entities.Task{ID: id, Title: state, Required: true})
		current[id] = state
	}
	graph.Tasks = append(graph.Tasks, entities.Task{ID: "OPTIONAL", Required: false}, entities.Task{ID: "UNTRACKED", Required: true})
	current["OPTIONAL"] = policies.TaskImplementing

	open := map[string]bool{}
	for _, task := range rules.Open(graph, current) {
		open[task.Title] = true
	}
	// A required task is open until it is verified, completed or skipped: a failed or blocked
	// task still stands between the demand and its verification.
	for _, state := range states {
		closed := state == policies.TaskVerified || state == policies.TaskCompleted || state == policies.TaskSkipped
		if open[state] == closed {
			t.Errorf("a required task in %s: open=%v", state, open[state])
		}
	}
	for _, task := range rules.Open(graph, current) {
		if task.ID == "OPTIONAL" {
			t.Error("an optional task never keeps the demand open")
		}
	}

	workable := map[string]bool{}
	for _, task := range rules.Workable(graph, current) {
		workable[task.Title+task.ID] = true
	}
	notWorkable := map[string]bool{policies.TaskPending: true, policies.TaskCompleted: true, policies.TaskBlocked: true, policies.TaskFailed: true, policies.TaskSkipped: true}
	for index, state := range states {
		if workable[state+"TASK-"+strconv.Itoa(index)] == notWorkable[state] {
			t.Errorf("a task in %s: workable=%v", state, !notWorkable[state])
		}
	}
	if !workable["OPTIONAL"] {
		t.Error("an optional task in progress is workable")
	}
	if len(rules.Open(entities.TaskGraph{}, nil)) != 0 || len(rules.Workable(entities.TaskGraph{}, nil)) != 0 {
		t.Error("an empty graph has nothing open and nothing workable")
	}
}

// A required task the state store never heard of is not done, so it must keep the demand open.
func TestTaskRulesOpenCountsATaskWithoutState(t *testing.T) {
	graph := entities.TaskGraph{Tasks: []entities.Task{{ID: "TASK-001", Required: true}}}
	if open := (policies.TaskRules{}).Open(graph, map[string]string{}); len(open) != 1 {
		t.Fatalf("a required task without a recorded state must be open, got %v", taskIdentifiers(open))
	}
}

func TestTaskRulesCycle(t *testing.T) {
	rules := policies.TaskRules{}
	cases := []struct {
		name   string
		tasks  []entities.Task
		cyclic bool
	}{
		{"empty graph", nil, false},
		{"a chain", []entities.Task{{ID: "A"}, {ID: "B", Dependencies: []string{"A"}}, {ID: "C", Dependencies: []string{"B"}}}, false},
		{"a diamond", []entities.Task{{ID: "A"}, {ID: "B", Dependencies: []string{"A"}}, {ID: "C", Dependencies: []string{"A"}}, {ID: "D", Dependencies: []string{"B", "C"}}}, false},
		{"a task that depends on itself", []entities.Task{{ID: "A", Dependencies: []string{"A"}}}, true},
		{"two tasks that depend on each other", []entities.Task{{ID: "A", Dependencies: []string{"B"}}, {ID: "B", Dependencies: []string{"A"}}}, true},
		{"a cycle behind an entry", []entities.Task{{ID: "A", Dependencies: []string{"B"}}, {ID: "B", Dependencies: []string{"C"}}, {ID: "C", Dependencies: []string{"B"}}}, true},
		{"a dependency nobody declares", []entities.Task{{ID: "A", Dependencies: []string{"GHOST"}}}, false},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			cycle := rules.Cycle(entities.TaskGraph{Tasks: item.tasks})
			if (len(cycle) > 0) != item.cyclic {
				t.Fatalf("cycle %v, expected cyclic=%v", cycle, item.cyclic)
			}
		})
	}
}

func TestTaskRulesInScope(t *testing.T) {
	rules := policies.TaskRules{}
	cases := []struct {
		name  string
		path  string
		scope []string
		in    bool
	}{
		{"an empty scope accepts everything", "anything/at/all.go", nil, true},
		{"a file under an any depth pattern", "src/a/deep/x.go", []string{"src/a/**"}, true},
		{"a sibling directory with the same prefix", "src/ab/x.go", []string{"src/a/**"}, false},
		{"a directory named without wildcard covers its files", "src/a/x.go", []string{"src/a"}, true},
		{"a directory named with a trailing slash covers its files", "src/a/x.go", []string{"src/a/"}, true},
		{"a directory name does not cover a longer sibling", "src/abc.go", []string{"src/a"}, false},
		{"an exact file", "README.md", []string{"README.md"}, true},
		{"another file", "README.txt", []string{"README.md"}, false},
		{"one star stays in its directory", "src/a/b/x.go", []string{"src/*/x.go"}, false},
		{"one star matches one segment", "src/a/x.go", []string{"src/*/x.go"}, true},
		{"the second pattern matches", "docs/guide.md", []string{"src/**", "docs/*.md"}, true},
		{"no pattern matches", "internal/x.go", []string{"src/**", "docs/*.md"}, false},
		{"a parent directory is outside", "src/x.go", []string{"src/a/**"}, false},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			if rules.InScope(item.path, item.scope) != item.in {
				t.Fatalf("InScope(%q, %v) expected %v", item.path, item.scope, item.in)
			}
		})
	}
}

func TestTaskRulesScopesOverlap(t *testing.T) {
	rules := policies.TaskRules{}
	cases := []struct {
		name    string
		first   []string
		second  []string
		overlap bool
	}{
		{"an empty scope overlaps everything", nil, []string{"src/a/**"}, true},
		{"two empty scopes overlap", nil, nil, true},
		{"the same directory", []string{"src/a/**"}, []string{"src/a/**"}, true},
		{"a directory and one of its children", []string{"src/**"}, []string{"src/a/extra/**"}, true},
		{"disjoint directories", []string{"src/a/**"}, []string{"src/b/**"}, false},
		{"one pair of several overlaps", []string{"docs/**", "src/a/**"}, []string{"test/**", "src/a/b/**"}, true},
		{"sibling directories that share a name prefix", []string{"src/api/**"}, []string{"src/api-client/**"}, false},
		{"any depth from the root against a directory", []string{"**/*.go"}, []string{"src/a/**"}, true},
		{"everything against a directory", []string{"**"}, []string{"src/a/**"}, true},
		{"a wildcard directory against one of its matches", []string{"src/*/model/**"}, []string{"src/billing/model/**"}, true},
		{"alternatives in braces", []string{"{src,lib}/**"}, []string{"lib/x/**"}, true},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			if rules.ScopesOverlap(item.first, item.second) != item.overlap {
				t.Fatalf("ScopesOverlap(%v, %v) expected %v", item.first, item.second, item.overlap)
			}
			if rules.ScopesOverlap(item.second, item.first) != item.overlap {
				t.Fatalf("ScopesOverlap is not symmetric for %v and %v", item.first, item.second)
			}
		})
	}
}

func TestGraph(t *testing.T) {
	graph := policies.Graph{}
	nodes := []string{"a", "b", "c", "island"}
	edges := map[string][]string{"a": {"b"}, "b": {"c"}, "c": {"a"}}
	if unreachable := graph.Unreachable(nodes, edges, []string{"a"}); !sameTexts(unreachable, []string{"island"}) {
		t.Fatalf("unreachable %v, expected only the island", unreachable)
	}
	if unreachable := graph.Unreachable(nodes, edges, nil); !sameTexts(unreachable, []string{"a", "b", "c", "island"}) {
		t.Fatalf("without a start everything is unreachable, in order: %v", unreachable)
	}
	if cycle := graph.Cycle([]string{"a", "b"}, map[string][]string{"a": {"b"}}); len(cycle) != 0 {
		t.Fatalf("an acyclic graph has no cycle, got %v", cycle)
	}
	if cycle := graph.Cycle(nil, nil); cycle == nil || len(cycle) != 0 {
		t.Fatalf("an empty graph gives an empty list, got %v", cycle)
	}
	cycle := graph.Cycle([]string{"entry", "x", "y"}, map[string][]string{"entry": {"x"}, "x": {"y"}, "y": {"x"}})
	if len(cycle) < 2 || cycle[len(cycle)-1] != "x" {
		t.Fatalf("the cycle must end where it closes, got %v", cycle)
	}
	long := []string{}
	chain := map[string][]string{}
	for index := 0; index < 50000; index++ {
		long = append(long, strconv.Itoa(index))
		chain[strconv.Itoa(index)] = []string{strconv.Itoa(index + 1)}
	}
	if cycle := graph.Cycle(long, chain); len(cycle) != 0 {
		t.Fatalf("a long chain is acyclic, got a cycle of %d nodes", len(cycle))
	}
}

func TestWorkflowNavigator(t *testing.T) {
	navigator := policies.WorkflowNavigator{}
	fast := entities.Workflow{ID: "fast-path", EntersFrom: "classified", Phases: []entities.Phase{{ID: "execution", State: "execution"}, {ID: "verification", State: "verification"}}}
	delivery := entities.Workflow{ID: "delivery", Phases: []entities.Phase{{ID: "delivery", State: "delivery"}, {ID: "cleanup", State: "cleanup"}, {ID: "closed", State: "closed"}}}
	chain := []entities.Workflow{fast, delivery}
	cases := []struct {
		name     string
		chain    []entities.Workflow
		state    string
		workflow string
		inPhase  bool
		target   string
	}{
		{"the entry state targets the first phase", chain, "classified", "fast-path", false, "execution"},
		{"a middle phase targets the next one", chain, "execution", "fast-path", true, "verification"},
		{"the last phase targets the first of the next workflow", chain, "verification", "fast-path", true, "delivery"},
		{"a phase of the second workflow", chain, "cleanup", "delivery", true, "closed"},
		{"the last phase of the chain has no target", chain, "closed", "delivery", true, ""},
		{"a state outside the chain has no target", chain, "blocked", "fast-path", false, ""},
		{"an empty chain", nil, "execution", "", false, ""},
		{"a workflow without phases", []entities.Workflow{{ID: "hollow", EntersFrom: "classified"}}, "classified", "hollow", false, ""},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			position := navigator.Locate(item.chain, item.state)
			if position.Workflow.ID != item.workflow || position.InPhase != item.inPhase || position.Target != item.target {
				t.Fatalf("got workflow=%q inPhase=%v target=%q, expected workflow=%q inPhase=%v target=%q", position.Workflow.ID, position.InPhase, position.Target, item.workflow, item.inPhase, item.target)
			}
		})
	}

	selection := entities.WorkflowSelection{Cases: []entities.WorkflowCase{{Condition: "milestone-required", Workflow: "milestone"}, {Condition: "fast-path-eligible", Workflow: "fast-path"}}, Default: "standard"}
	holding := func(conditions ...string) func(string) bool {
		return func(condition string) bool {
			for _, held := range conditions {
				if held == condition {
					return true
				}
			}
			return false
		}
	}
	if selected := navigator.SelectWorkflow(selection, holding("fast-path-eligible", "milestone-required")); selected != "milestone" {
		t.Fatalf("the first case that holds wins, got %s", selected)
	}
	if selected := navigator.SelectWorkflow(selection, holding()); selected != "standard" {
		t.Fatalf("no case holds, the default is selected, got %s", selected)
	}
	if selected := navigator.SelectWorkflow(entities.WorkflowSelection{}, holding()); selected != "" {
		t.Fatalf("an empty selection selects nothing, got %s", selected)
	}
}

func TestTypographyAndPluginLayout(t *testing.T) {
	violations := policies.Typography{}.Violations("clean line\nan em dash \u2014 twice \u2014 and an ellipsis\u2026\nan en dash \u2013 here")
	expected := []policies.Violation{{Line: 2, Name: "em dash"}, {Line: 2, Name: "ellipsis character"}, {Line: 3, Name: "en dash"}}
	if len(violations) != len(expected) {
		t.Fatalf("got %+v, expected %+v", violations, expected)
	}
	for index, violation := range violations {
		if violation != expected[index] {
			t.Errorf("violation %d: got %+v, expected %+v", index, violation, expected[index])
		}
	}
	if len((policies.Typography{}).Violations("hyphen - and three dots ... are fine")) != 0 {
		t.Error("a hyphen and three dots are accepted")
	}

	layout := policies.PluginLayout{}
	formats := map[string]string{
		"gates/task.xml":               policies.FormatXML,
		"skills/git/SKILL.md":          policies.FormatMarkdownXML,
		"agents/reviewer/AGENT.md":     policies.FormatMarkdownXML,
		"schemas/xml/task-graph.xsd":   policies.FormatSchema,
		"schemas/rules/gate.sch":       policies.FormatAssertions,
		"templates/demand.xml.jinja":   policies.FormatTemplate,
		"docs/README.md":               policies.FormatOther,
		"SKILL.md":                     policies.FormatOther,
		"skills/git/notes-SKILL.md":    policies.FormatOther,
		"":                             policies.FormatOther,
		"protocol/state-machines/task": policies.FormatOther,
	}
	for path, format := range formats {
		if got := layout.Format(path); got != format {
			t.Errorf("Format(%q) = %s, expected %s", path, got, format)
		}
	}
	if !layout.IsDocument(policies.FormatXML) || !layout.IsDocument(policies.FormatMarkdownXML) || layout.IsDocument(policies.FormatSchema) || layout.IsDocument(policies.FormatTemplate) {
		t.Error("only XML and Markdown with XML carry documents")
	}
}
