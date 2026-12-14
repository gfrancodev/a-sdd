package decision

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/factories"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// AddDecisionInput describes a choice the analysis of a demand found open.
type AddDecisionInput struct {
	Demand         string
	Category       string
	Question       string
	Context        string
	Options        []entities.DecisionAlternative
	Recommendation string
	Criticality    string
	Authority      string
	Rationale      string
	Evidence       []string
	Tasks          []string
	Policies       []string
}

// DecisionOutcome is a decision after a command changed it, with the number the gate reads.
type DecisionOutcome struct {
	Entry        entities.DecisionEntry
	OpenCritical int
}

// AddDecisionUseCase registers an unresolved decision in the register of a demand.
type AddDecisionUseCase struct {
	locator *Locator
	ledger  *Ledger
	counter interfaces.DecisionOpenCounter
	rules   policies.DecisionRules
	factory factories.DecisionFactory
}

// NewAddDecisionUseCase creates the use case.
func NewAddDecisionUseCase(locator *Locator, ledger *Ledger, counter interfaces.DecisionOpenCounter) *AddDecisionUseCase {
	return &AddDecisionUseCase{locator: locator, ledger: ledger, counter: counter}
}

// Execute registers the decision.
func (u *AddDecisionUseCase) Execute(ctx context.Context, input AddDecisionInput) (DecisionOutcome, error) {
	register, err := u.locate(ctx, input)
	if err != nil {
		return DecisionOutcome{}, err
	}
	decision, err := u.draft(register, input)
	if err != nil {
		return DecisionOutcome{}, err
	}
	entry, err := u.record(ctx, register, decision)
	if err != nil {
		return DecisionOutcome{}, err
	}
	return u.recount(ctx, entry)
}

func (u *AddDecisionUseCase) locate(ctx context.Context, input AddDecisionInput) (entities.DecisionRegister, error) {
	return u.locator.Register(ctx, input.Demand)
}

func (u *AddDecisionUseCase) draft(register entities.DecisionRegister, input AddDecisionInput) (entities.Decision, error) {
	decision := u.factory.Create(u.factory.Identifier(register), factories.DecisionDraft{
		Domain: input.Category, Title: input.Question, Context: input.Context, Severity: input.Criticality, Authority: input.Authority,
		Alternatives: input.Options, Recommendation: input.Recommendation, Justification: input.Rationale,
		Evidence: input.Evidence, Tasks: input.Tasks, Policies: input.Policies,
	})
	return decision, u.rules.Check(decision)
}

func (u *AddDecisionUseCase) record(ctx context.Context, register entities.DecisionRegister, decision entities.Decision) (entities.DecisionEntry, error) {
	return u.ledger.Commit(ctx, register, decision, services.ActorAgent)
}

func (u *AddDecisionUseCase) recount(ctx context.Context, entry entities.DecisionEntry) (DecisionOutcome, error) {
	open, err := u.counter.CountOpenDecisions(ctx, entry.Register.Demand)
	return DecisionOutcome{Entry: entry, OpenCritical: open}, err
}
