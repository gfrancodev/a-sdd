package factories_test

import (
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/factories"
)

func TestDecisionFactoryIdentifier(t *testing.T) {
	cases := []struct {
		name     string
		existing []string
		expected string
	}{
		{name: "an empty register starts at one", expected: "DEC-001"},
		{name: "the next number follows the highest, not the count", existing: []string{"DEC-001", "DEC-007", "DEC-003"}, expected: "DEC-008"},
		{name: "identifiers of another shape are ignored", existing: []string{"ADR-041", "DEC-X", "DEC-002"}, expected: "DEC-003"},
		{name: "numbers past three digits keep growing", existing: []string{"DEC-999"}, expected: "DEC-1000"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			register := entities.DecisionRegister{}
			for _, id := range test.existing {
				register.Decisions = append(register.Decisions, entities.Decision{ID: id})
			}
			if identifier := (factories.DecisionFactory{}).Identifier(register); identifier != test.expected {
				t.Fatalf("got %s, expected %s", identifier, test.expected)
			}
		})
	}
}

func TestDecisionFactoryCreate(t *testing.T) {
	factory := factories.DecisionFactory{}
	recommended := factory.Create("DEC-001", factories.DecisionDraft{Domain: " data ", Title: " Which store? ", Context: " It holds orders. ", Severity: "high", Authority: "owner", Recommendation: "postgres", Justification: " Already operated. "})

	if recommended.Status != entities.DecisionUnresolved || recommended.Domain != "data" || recommended.Title != "Which store?" || recommended.Context != "It holds orders." || recommended.Justification != "Already operated." {
		t.Fatalf("a new decision is unresolved and trimmed, got %+v", recommended)
	}
	if recommended.Selected != (entities.DecisionSelection{Present: true, Ref: "postgres", Provisional: true}) {
		t.Fatalf("the recommendation is a provisional selection, got %+v", recommended.Selected)
	}
	if bare := factory.Create("DEC-002", factories.DecisionDraft{}); bare.Selected.Present {
		t.Fatalf("a decision without a recommendation selects nothing, got %+v", bare.Selected)
	}
}

func TestDecisionFactoryFromQuestion(t *testing.T) {
	question := entities.Question{
		ID: "DEM-DEL-001", Domain: "delivery", Policy: "engineering.delivery-target", Severity: "high", Authority: "owner", Title: "Where does this demand end?", Context: "It changes what done means.",
		Options:        []entities.QuestionOption{{ID: "merged", Value: "merged", Label: "Merged", Benefits: []string{"integrated"}, TradeOffs: []string{"waits for review"}}, {ID: "verified", Value: "verified", Label: "Verified"}},
		Recommendation: entities.QuestionRecommendation{Option: "verified", Text: "Nothing leaves the machine."},
	}
	classified := entities.ClassifiedQuestion{Question: question, Advice: entities.QuestionAdvice{Option: "merged"}}
	decision := factories.DecisionFactory{}.FromQuestion("DEC-004", classified)

	if decision.ID != "DEC-004" || decision.Question != "DEM-DEL-001" || decision.Domain != "delivery" || decision.Severity != "high" || decision.Authority != "owner" || decision.Status != entities.DecisionUnresolved {
		t.Fatalf("the decision carries the attributes of its question, got %+v", decision)
	}
	if len(decision.Alternatives) != 2 || decision.Alternatives[0].Name != "Merged" || decision.Alternatives[0].Benefits[0] != "integrated" || decision.Alternatives[0].TradeOffs[0] != "waits for review" {
		t.Fatalf("the alternatives are the options of the question, unchanged, got %+v", decision.Alternatives)
	}
	if decision.Selected != (entities.DecisionSelection{Present: true, Ref: "merged", Provisional: true}) {
		t.Fatalf("the recommendation of the runtime is recorded as provisional, got %+v", decision.Selected)
	}
	if len(decision.Policies) != 1 || decision.Policies[0] != "engineering.delivery-target" {
		t.Fatalf("the policy of the question is what the decision affects, got %v", decision.Policies)
	}
	question.Policy = ""
	if written := (factories.DecisionFactory{}).FromQuestion("DEC-005", entities.ClassifiedQuestion{Question: question}); len(written.Policies) != 0 || written.Selected.Present {
		t.Fatalf("a question without a policy and without advice affects and selects nothing, got %+v", written)
	}
}
