package decision

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// DelegateDecisionInput names the decision its authority hands to the agent.
type DelegateDecisionInput struct {
	Demand    string
	Decision  string
	Rationale string
	Authority string
}

// DelegateDecisionUseCase records that the authority left a decision to the agent: the
// recommendation the decision records is applied and the status says delegated.
type DelegateDecisionUseCase struct {
	locator *Locator
	ledger  *Ledger
	counter interfaces.DecisionOpenCounter
	clock   interfaces.Clock
	rules   policies.DecisionRules
}

// NewDelegateDecisionUseCase creates the use case.
func NewDelegateDecisionUseCase(locator *Locator, ledger *Ledger, counter interfaces.DecisionOpenCounter, clock interfaces.Clock) *DelegateDecisionUseCase {
	return &DelegateDecisionUseCase{locator: locator, ledger: ledger, counter: counter, clock: clock}
}

// Execute delegates the decision.
func (u *DelegateDecisionUseCase) Execute(ctx context.Context, input DelegateDecisionInput) (DecisionOutcome, error) {
	register, err := u.locate(ctx, input)
	if err != nil {
		return DecisionOutcome{}, err
	}
	decision, err := u.settle(register, input)
	if err != nil {
		return DecisionOutcome{}, err
	}
	entry, err := u.record(ctx, register, decision, input)
	if err != nil {
		return DecisionOutcome{}, err
	}
	return u.recount(ctx, entry)
}

func (u *DelegateDecisionUseCase) locate(ctx context.Context, input DelegateDecisionInput) (entities.DecisionRegister, error) {
	if err := u.rules.Actor(input.Authority); err != nil {
		return entities.DecisionRegister{}, err
	}
	return u.locator.Register(ctx, input.Demand)
}

func (u *DelegateDecisionUseCase) settle(register entities.DecisionRegister, input DelegateDecisionInput) (entities.Decision, error) {
	decision, err := u.locator.Decision(register, input.Decision)
	if err != nil {
		return entities.Decision{}, err
	}
	if err := u.rules.MayDelegate(decision, input.Authority); err != nil {
		return entities.Decision{}, err
	}
	if err := u.rules.SettledHere(decision); err != nil {
		return entities.Decision{}, err
	}
	selection, err := u.rules.Recommended(decision)
	if err != nil {
		return entities.Decision{}, err
	}
	decision.Status, decision.Selected = entities.DecisionDelegated, selection
	decision.DecidedAt = u.clock.Now().Format(services.TimeFormat)
	decision.Evidence = append(decision.Evidence, evidenceDelegatedBy+input.Authority+evidenceRecommended+evidenceEnd)
	if input.Rationale != "" {
		decision.Justification = input.Rationale
	}
	return decision, nil
}

func (u *DelegateDecisionUseCase) record(ctx context.Context, register entities.DecisionRegister, decision entities.Decision, input DelegateDecisionInput) (entities.DecisionEntry, error) {
	return u.ledger.Commit(ctx, register, decision, input.Authority)
}

func (u *DelegateDecisionUseCase) recount(ctx context.Context, entry entities.DecisionEntry) (DecisionOutcome, error) {
	open, err := u.counter.CountOpenDecisions(ctx, entry.Register.Demand)
	return DecisionOutcome{Entry: entry, OpenCritical: open}, err
}
