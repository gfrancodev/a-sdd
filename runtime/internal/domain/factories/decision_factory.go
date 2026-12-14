package factories

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	decisionIdentifierPrefix = "DEC-"
	decisionIdentifierFormat = "DEC-%03d"
)

// DecisionDraft is what a caller states about a new decision.
type DecisionDraft struct {
	Domain         string
	Title          string
	Context        string
	Severity       string
	Authority      string
	Alternatives   []entities.DecisionAlternative
	Recommendation string
	Justification  string
	Evidence       []string
	Tasks          []string
	Policies       []string
}

// DecisionFactory builds decisions in a valid initial shape.
type DecisionFactory struct{}

// Identifier returns the next identifier of a register: one more than the highest number it holds.
func (DecisionFactory) Identifier(register entities.DecisionRegister) string {
	highest := 0
	for _, decision := range register.Decisions {
		number, err := strconv.Atoi(strings.TrimPrefix(decision.ID, decisionIdentifierPrefix))
		if err == nil && strings.HasPrefix(decision.ID, decisionIdentifierPrefix) && number > highest {
			highest = number
		}
	}
	return fmt.Sprintf(decisionIdentifierFormat, highest+1)
}

// Create builds an unresolved decision. Its recommendation is recorded as a provisional selection.
func (DecisionFactory) Create(id string, draft DecisionDraft) entities.Decision {
	decision := entities.Decision{
		ID: id, Domain: strings.TrimSpace(draft.Domain), Severity: draft.Severity, Status: entities.DecisionUnresolved, Authority: draft.Authority,
		Title: strings.TrimSpace(draft.Title), Context: strings.TrimSpace(draft.Context), Alternatives: draft.Alternatives,
		Justification: strings.TrimSpace(draft.Justification), Evidence: draft.Evidence, Tasks: draft.Tasks, Policies: draft.Policies,
	}
	if draft.Recommendation != "" {
		decision.Selected = entities.DecisionSelection{Present: true, Ref: draft.Recommendation, Provisional: true}
	}
	return decision
}

// FromQuestion builds the unresolved decision that records a question of the catalog:
// its alternatives are the options of the question and its recommendation is provisional.
func (f DecisionFactory) FromQuestion(id string, classified entities.ClassifiedQuestion) entities.Decision {
	question := classified.Question
	draft := DecisionDraft{
		Domain: question.Domain, Title: question.Title, Context: question.Context, Severity: question.Severity, Authority: question.Authority,
		Recommendation: classified.Advice.Option, Justification: question.Recommendation.Text,
	}
	for _, option := range question.Options {
		draft.Alternatives = append(draft.Alternatives, entities.DecisionAlternative{ID: option.ID, Name: option.Label, Benefits: option.Benefits, TradeOffs: option.TradeOffs})
	}
	if question.Policy != "" {
		draft.Policies = []string{question.Policy}
	}
	decision := f.Create(id, draft)
	decision.Question = question.ID
	return decision
}
