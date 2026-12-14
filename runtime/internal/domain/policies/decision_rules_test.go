package policies_test

import (
	"reflect"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

func decisionTestValid() entities.Decision {
	return entities.Decision{
		ID: "DEC-001", Domain: "architecture", Severity: entities.DecisionSeverityCritical, Status: entities.DecisionUnresolved, Authority: entities.DecisionAuthorityOwner,
		Title: "Which cache holds the sessions?", Context: "A wrong choice loses every session on restart.",
		Alternatives: []entities.DecisionAlternative{
			{ID: "redis", Name: "Redis", Benefits: []string{"survives a restart"}, TradeOffs: []string{"one more service"}},
			{ID: "memory", Name: "In process", Benefits: []string{"nothing to operate"}, TradeOffs: []string{"lost on restart"}},
		},
		Selected: entities.DecisionSelection{Present: true, Ref: "redis", Provisional: true},
	}
}

func decisionTestMachine() entities.StateMachine {
	return entities.StateMachine{
		Entity: "decision",
		States: []entities.State{{ID: "unresolved", Initial: true}, {ID: "inferred"}, {ID: "delegated"}, {ID: "confirmed"}, {ID: "not-applicable", Terminal: true}},
		Transitions: []entities.Transition{
			{ID: "infer", From: []string{"unresolved"}, To: "inferred"},
			{ID: "delegate", From: []string{"unresolved", "inferred"}, To: "delegated", Authority: "user"},
			{ID: "confirm", From: []string{"unresolved", "inferred", "delegated"}, To: "confirmed"},
			{ID: "dismiss", From: []string{"unresolved", "inferred"}, To: "not-applicable"},
			{ID: "reopen", From: []string{"confirmed", "delegated"}, To: "unresolved", Authority: "user"},
		},
	}
}

func TestDecisionRulesCheck(t *testing.T) {
	cases := []struct {
		name    string
		change  func(decision *entities.Decision)
		refusal domainerrors.Identifier
	}{
		{name: "a complete critical decision", change: func(_ *entities.Decision) {}},
		{name: "a decision without a title", change: func(decision *entities.Decision) { decision.Title = "" }, refusal: domainerrors.DecisionInvalid},
		{name: "a decision without a context", change: func(decision *entities.Decision) { decision.Context = "" }, refusal: domainerrors.DecisionInvalid},
		{name: "a category that is not an identifier", change: func(decision *entities.Decision) { decision.Domain = "Software Architecture" }, refusal: domainerrors.DecisionInvalid},
		{name: "an unknown criticality", change: func(decision *entities.Decision) { decision.Severity = "urgent" }, refusal: domainerrors.DecisionInvalid},
		{name: "an unknown authority", change: func(decision *entities.Decision) { decision.Authority = "anyone" }, refusal: domainerrors.DecisionInvalid},
		{name: "an option whose identifier is not a name", change: func(decision *entities.Decision) { decision.Alternatives[0].ID = "1 redis" }, refusal: domainerrors.DecisionInvalid},
		{name: "an option without a text", change: func(decision *entities.Decision) { decision.Alternatives[1].Name = "" }, refusal: domainerrors.DecisionInvalid},
		{name: "an option listed twice", change: func(decision *entities.Decision) { decision.Alternatives[1].ID = "redis" }, refusal: domainerrors.DecisionInvalid},
		{name: "a recommendation that is not an option", change: func(decision *entities.Decision) { decision.Selected.Ref = "memcached" }, refusal: domainerrors.DecisionInvalid},
		{name: "a critical decision with one option", change: func(decision *entities.Decision) { decision.Alternatives = decision.Alternatives[:1] }, refusal: domainerrors.DecisionInvalid},
		{name: "a critical decision with an option that states no cost", change: func(decision *entities.Decision) { decision.Alternatives[1].TradeOffs = nil }, refusal: domainerrors.DecisionInvalid},
		{name: "a decision below critical needs no comparison", change: func(decision *entities.Decision) {
			decision.Severity, decision.Alternatives, decision.Selected = "medium", nil, entities.DecisionSelection{}
		}},
		{name: "a task reference that is not a record", change: func(decision *entities.Decision) { decision.Tasks = []string{"task one"} }, refusal: domainerrors.DecisionInvalid},
		{name: "a question reference that is not a record", change: func(decision *entities.Decision) { decision.Question = "which one" }, refusal: domainerrors.DecisionInvalid},
		{name: "a policy reference that is not an identifier", change: func(decision *entities.Decision) { decision.Policies = []string{"Git Workflow"} }, refusal: domainerrors.DecisionInvalid},
		{name: "well formed references", change: func(decision *entities.Decision) {
			decision.Tasks, decision.Policies, decision.Question = []string{"TASK-001"}, []string{"git.workflow"}, "DEM-ARCH-001"
		}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			decision := decisionTestValid()
			test.change(&decision)
			questionTestExpectError(t, policies.DecisionRules{}.Check(decision), test.refusal)
		})
	}
}

func TestDecisionRulesAuthority(t *testing.T) {
	cases := []struct {
		name      string
		authority string
		status    entities.DecisionStatus
		actor     string
		refusal   domainerrors.Identifier
	}{
		{name: "the user decides for the owner", authority: entities.DecisionAuthorityOwner, status: entities.DecisionUnresolved, actor: questionTestUser},
		{name: "the agent never decides for the owner", authority: entities.DecisionAuthorityOwner, status: entities.DecisionUnresolved, actor: questionTestAgent, refusal: domainerrors.AuthorityRequired},
		{name: "the agent never decides for the user", authority: entities.DecisionAuthorityUser, status: entities.DecisionUnresolved, actor: questionTestAgent, refusal: domainerrors.AuthorityRequired},
		{name: "the agent never decides for a maintainer", authority: entities.DecisionAuthorityMaintainer, status: entities.DecisionUnresolved, actor: questionTestAgent, refusal: domainerrors.AuthorityRequired},
		{name: "the agent never decides for the organization", authority: entities.DecisionAuthorityOrganization, status: entities.DecisionUnresolved, actor: questionTestAgent, refusal: domainerrors.AuthorityRequired},
		{name: "the agent decides what belongs to the agent", authority: entities.DecisionAuthorityAgent, status: entities.DecisionUnresolved, actor: questionTestAgent},
		{name: "the agent never changes a confirmed decision", authority: entities.DecisionAuthorityAgent, status: entities.DecisionConfirmed, actor: questionTestAgent, refusal: domainerrors.DecisionSettled},
		{name: "the agent never changes a delegated decision", authority: entities.DecisionAuthorityAgent, status: entities.DecisionDelegated, actor: questionTestAgent, refusal: domainerrors.DecisionSettled},
		{name: "the user reopens a confirmed decision by deciding again", authority: entities.DecisionAuthorityOwner, status: entities.DecisionConfirmed, actor: questionTestUser},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			decision := decisionTestValid()
			decision.Authority, decision.Status = test.authority, test.status
			questionTestExpectError(t, policies.DecisionRules{}.MayDecide(decision, test.actor), test.refusal)
		})
	}
	rules := policies.DecisionRules{}
	questionTestExpectError(t, rules.MayDelegate(decisionTestValid(), questionTestAgent), domainerrors.AuthorityRequired)
	questionTestExpectError(t, rules.MayDelegate(decisionTestValid(), questionTestUser), "")
	questionTestExpectError(t, rules.Actor(questionTestUser), "")
	questionTestExpectError(t, rules.Actor(questionTestAgent), "")
	questionTestExpectError(t, rules.Actor("owner"), domainerrors.ArgumentInvalid)
}

func TestDecisionRulesSettledHere(t *testing.T) {
	plain, written, governed := decisionTestValid(), decisionTestValid(), decisionTestValid()
	written.Question = "DEM-ARCH-001"
	governed.Question, governed.Policies = "DEM-DEL-001", []string{"engineering.delivery-target"}
	rules := policies.DecisionRules{}

	questionTestExpectError(t, rules.SettledHere(plain), "")
	questionTestExpectError(t, rules.SettledHere(written), "")
	questionTestExpectError(t, rules.SettledHere(governed), domainerrors.DecisionAnsweredByQuestion)
}

func TestDecisionRulesSelect(t *testing.T) {
	rules := policies.DecisionRules{}
	listed, err := rules.Select(decisionTestValid(), "memory")
	questionTestExpectError(t, err, "")
	if listed != (entities.DecisionSelection{Present: true, Ref: "memory"}) {
		t.Fatalf("a listed option is selected by reference and is final, got %+v", listed)
	}
	_, err = rules.Select(decisionTestValid(), "memcached")
	questionTestExpectError(t, err, domainerrors.OptionUnknown)

	open := decisionTestValid()
	open.Alternatives = nil
	written, err := rules.Select(open, " keep the current cache ")
	questionTestExpectError(t, err, "")
	if written != (entities.DecisionSelection{Present: true, Text: "keep the current cache"}) {
		t.Fatalf("a decision without options records the text, got %+v", written)
	}
	_, err = rules.Select(open, "  ")
	questionTestExpectError(t, err, domainerrors.DecisionInvalid)
}

func TestDecisionRulesRecommended(t *testing.T) {
	rules := policies.DecisionRules{}
	applied, err := rules.Recommended(decisionTestValid())
	questionTestExpectError(t, err, "")
	if applied != (entities.DecisionSelection{Present: true, Ref: "redis"}) {
		t.Fatalf("a delegation applies the recommendation as final, got %+v", applied)
	}
	bare := decisionTestValid()
	bare.Selected = entities.DecisionSelection{}
	_, err = rules.Recommended(bare)
	questionTestExpectError(t, err, domainerrors.DecisionInvalid)
}

func TestDecisionRulesRoute(t *testing.T) {
	cases := []struct {
		name     string
		current  string
		target   string
		expected []string
	}{
		{name: "a direct transition", current: "unresolved", target: "confirmed", expected: []string{"confirmed"}},
		{name: "a delegated decision is confirmed directly", current: "delegated", target: "confirmed", expected: []string{"confirmed"}},
		{name: "a confirmed decision is reopened before it is delegated", current: "confirmed", target: "delegated", expected: []string{"unresolved", "delegated"}},
		{name: "a terminal state has no way out", current: "not-applicable", target: "confirmed", expected: nil},
		{name: "a state the machine does not know has no path", current: "detected", target: "confirmed", expected: nil},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			route, reason := policies.DecisionRules{}.Route(decisionTestMachine(), test.current, test.target)
			if !reflect.DeepEqual(route, test.expected) {
				t.Fatalf("got %v, expected %v", route, test.expected)
			}
			if (reason == "") != (test.expected != nil) {
				t.Fatalf("a missing path is explained and a found one is not, got %q", reason)
			}
		})
	}
}
