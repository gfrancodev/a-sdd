package policies_test

import (
	"reflect"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	questionTestUser  = "user"
	questionTestAgent = "agent"
)

func questionTestExpectError(t *testing.T, err error, expected domainerrors.Identifier) {
	t.Helper()
	if expected == "" && err != nil {
		t.Fatalf("expected no refusal, got %v", err)
	}
	if expected != "" && !domainerrors.Is(err, expected) {
		t.Fatalf("expected %s, got %v", expected, err)
	}
}

func questionTestClassified(state entities.QuestionState, severity string) entities.ClassifiedQuestion {
	return entities.ClassifiedQuestion{Question: questionTestQuestion(questionTestFirst, questionTestPolicy, severity), State: state, Reason: "the reason", CurrentValue: questionTestValueB, PolicyLayer: entities.LayerPlugin}
}

func TestQuestionRulesResolve(t *testing.T) {
	limit := entities.PolicyDefinition{ID: questionTestPolicy, Type: entities.PolicyInteger, HasMinimum: true, Minimum: 1, HasMaximum: true, Maximum: 5}
	cases := []struct {
		name     string
		custom   bool
		policy   string
		given    string
		expected policies.QuestionAnswer
		refusal  domainerrors.Identifier
	}{
		{name: "an option by its identifier", policy: questionTestPolicy, given: questionTestOptionA, expected: policies.QuestionAnswer{Option: questionTestOptionA, Value: questionTestValueA}},
		{name: "an option by its value", policy: questionTestPolicy, given: questionTestValueB, expected: policies.QuestionAnswer{Option: questionTestOptionB, Value: questionTestValueB}},
		{name: "an unknown option without custom answers", policy: questionTestPolicy, given: "third", refusal: domainerrors.OptionUnknown},
		{name: "a custom value the policy accepts", custom: true, policy: questionTestPolicy, given: "3", expected: policies.QuestionAnswer{Value: "3", Custom: true}},
		{name: "a custom value the policy refuses", custom: true, policy: questionTestPolicy, given: "9", refusal: domainerrors.PolicyValueInvalid},
		{name: "an empty custom value", custom: true, policy: questionTestPolicy, given: " ", refusal: domainerrors.OptionUnknown},
		{name: "a custom answer to a question without a policy", custom: true, given: "something else", expected: policies.QuestionAnswer{Value: "something else", Custom: true}},
		{name: "the value of an option means nothing without a policy", given: questionTestValueA, refusal: domainerrors.OptionUnknown},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			classified := questionTestClassified(entities.QuestionAsk, entities.QuestionSeverityCritical)
			classified.Question.Policy, classified.Question.AllowCustom = test.policy, test.custom
			answer, err := policies.QuestionRules{}.Resolve(classified, limit, test.given)
			questionTestExpectError(t, err, test.refusal)
			if answer != test.expected {
				t.Fatalf("got %+v, expected %+v", answer, test.expected)
			}
		})
	}
}

func TestQuestionRulesMayAnswer(t *testing.T) {
	cases := []struct {
		name      string
		authority string
		actor     string
		locked    bool
		refusal   domainerrors.Identifier
	}{
		{name: "the user answers for the owner", authority: entities.DecisionAuthorityOwner, actor: questionTestUser},
		{name: "the user answers for the user", authority: entities.DecisionAuthorityUser, actor: questionTestUser},
		{name: "the agent never answers for the owner", authority: entities.DecisionAuthorityOwner, actor: questionTestAgent, refusal: domainerrors.AuthorityRequired},
		{name: "the agent never answers for the user", authority: entities.DecisionAuthorityUser, actor: questionTestAgent, refusal: domainerrors.AuthorityRequired},
		{name: "the agent answers what belongs to the agent", authority: entities.DecisionAuthorityAgent, actor: questionTestAgent},
		{name: "nobody answers a locked policy", authority: entities.DecisionAuthorityOwner, actor: questionTestUser, locked: true, refusal: domainerrors.PolicyLocked},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			classified := questionTestClassified(entities.QuestionAsk, entities.QuestionSeverityCritical)
			classified.Question.Authority, classified.Locked = test.authority, test.locked
			questionTestExpectError(t, policies.QuestionRules{}.MayAnswer(classified, test.actor), test.refusal)
		})
	}
}

func TestQuestionRulesMayDelegate(t *testing.T) {
	cases := []struct {
		name    string
		state   entities.QuestionState
		actor   string
		locked  bool
		refusal domainerrors.Identifier
	}{
		{name: "the agent records what the threshold delegated", state: entities.QuestionDelegate, actor: questionTestAgent},
		{name: "the agent never delegates a question that is asked", state: entities.QuestionAsk, actor: questionTestAgent, refusal: domainerrors.AuthorityRequired},
		{name: "the agent never delegates a deferred question", state: entities.QuestionDefer, actor: questionTestAgent, refusal: domainerrors.AuthorityRequired},
		{name: "the agent cannot delegate a settled question", state: entities.QuestionSkip, actor: questionTestAgent, refusal: domainerrors.QuestionNotPending},
		{name: "the agent cannot delegate a waiting question", state: entities.QuestionWait, actor: questionTestAgent, refusal: domainerrors.QuestionNotPending},
		{name: "the authority delegates a question that is asked", state: entities.QuestionAsk, actor: questionTestUser},
		{name: "the authority delegates a deferred question", state: entities.QuestionDefer, actor: questionTestUser},
		{name: "the authority delegates below the threshold", state: entities.QuestionDelegate, actor: questionTestUser},
		{name: "the authority cannot delegate a settled question", state: entities.QuestionSkip, actor: questionTestUser, refusal: domainerrors.QuestionNotPending},
		{name: "the authority cannot delegate what does not apply", state: entities.QuestionNotApplicable, actor: questionTestUser, refusal: domainerrors.QuestionNotPending},
		{name: "nobody delegates a locked policy", state: entities.QuestionAsk, actor: questionTestUser, locked: true, refusal: domainerrors.PolicyLocked},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			classified := questionTestClassified(test.state, entities.QuestionSeverityHigh)
			classified.Locked = test.locked
			questionTestExpectError(t, policies.QuestionRules{}.MayDelegate(classified, test.actor), test.refusal)
		})
	}
}

func TestQuestionRulesMayExcept(t *testing.T) {
	project := entities.EffectiveGovernance{Policies: map[string]entities.EffectivePolicy{questionTestPolicy: {Value: questionTestValueB}}}
	cases := []struct {
		name        string
		persistence string
		protected   bool
		value       string
		refusal     domainerrors.Identifier
	}{
		{name: "a demand changes a policy that is not protected", persistence: entities.QuestionPersistenceDemand, value: questionTestValueA},
		{name: "a demand restates a protected policy", persistence: entities.QuestionPersistenceDemand, protected: true, value: questionTestValueB},
		{name: "a demand never changes a protected policy", persistence: entities.QuestionPersistenceDemand, protected: true, value: questionTestValueA, refusal: domainerrors.AuthorityRequired},
		{name: "the question of the project changes a protected policy", persistence: entities.QuestionPersistenceRepository, protected: true, value: questionTestValueA},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			classified := questionTestClassified(entities.QuestionAsk, entities.QuestionSeverityCritical)
			classified.Question.Persistence, classified.Protected = test.persistence, test.protected
			questionTestExpectError(t, policies.QuestionRules{}.MayExcept(classified, test.value, project), test.refusal)
		})
	}
}

func TestQuestionRulesRemaining(t *testing.T) {
	named := func(id string, state entities.QuestionState, severity string) entities.ClassifiedQuestion {
		classified := questionTestClassified(state, severity)
		classified.Question.ID = id
		return classified
	}
	board := entities.QuestionBoard{Questions: []entities.ClassifiedQuestion{
		named("GOV-GIT-001", entities.QuestionAsk, entities.QuestionSeverityCritical),
		named("GOV-GIT-002", entities.QuestionAsk, entities.QuestionSeverityHigh),
		named("GOV-GIT-003", entities.QuestionDelegate, entities.QuestionSeverityMedium),
		named("GOV-GIT-004", entities.QuestionDefer, entities.QuestionSeverityHigh),
		named("GOV-GIT-005", entities.QuestionWait, entities.QuestionSeverityHigh),
		named("GOV-GIT-006", entities.QuestionSkip, entities.QuestionSeverityHigh),
	}}
	cases := []struct {
		name     string
		actor    string
		expected []string
	}{
		{name: "the agent takes only what the threshold delegated", actor: questionTestAgent, expected: []string{"GOV-GIT-003"}},
		{name: "the word of the authority also covers what would be asked, never a critical question", actor: questionTestUser, expected: []string{"GOV-GIT-003", "GOV-GIT-002"}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if identifiers := questionTestIdentifiers(policies.QuestionRules{}.Remaining(board, test.actor)); !reflect.DeepEqual(identifiers, test.expected) {
				t.Fatalf("got %v, expected %v", identifiers, test.expected)
			}
		})
	}
}
