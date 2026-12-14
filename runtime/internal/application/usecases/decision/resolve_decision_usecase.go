package decision

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	evidenceConfirmedBy = "Confirmed by the "
	evidenceDelegatedBy = "Delegated to the agent by the "
	evidenceRecommended = "; the recorded recommendation was applied"
	evidenceEnd         = "."
)

// ResolveDecisionInput names the option an authority chose.
type ResolveDecisionInput struct {
	Demand    string
	Decision  string
	Option    string
	Rationale string
	Authority string
}

// ResolveDecisionUseCase records the choice of the authority of a decision as confirmed.
type ResolveDecisionUseCase struct {
	locator *Locator
	ledger  *Ledger
	counter interfaces.DecisionOpenCounter
	clock   interfaces.Clock
	rules   policies.DecisionRules
}

// NewResolveDecisionUseCase creates the use case.
func NewResolveDecisionUseCase(locator *Locator, ledger *Ledger, counter interfaces.DecisionOpenCounter, clock interfaces.Clock) *ResolveDecisionUseCase {
	return &ResolveDecisionUseCase{locator: locator, ledger: ledger, counter: counter, clock: clock}
}

// Execute confirms the decision.
func (u *ResolveDecisionUseCase) Execute(ctx context.Context, input ResolveDecisionInput) (DecisionOutcome, error) {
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

func (u *ResolveDecisionUseCase) locate(ctx context.Context, input ResolveDecisionInput) (entities.DecisionRegister, error) {
	if err := u.rules.Actor(input.Authority); err != nil {
		return entities.DecisionRegister{}, err
	}
	return u.locator.Register(ctx, input.Demand)
}

func (u *ResolveDecisionUseCase) settle(register entities.DecisionRegister, input ResolveDecisionInput) (entities.Decision, error) {
	decision, err := u.locator.Decision(register, input.Decision)
	if err != nil {
		return entities.Decision{}, err
	}
	if err := u.rules.MayDecide(decision, input.Authority); err != nil {
		return entities.Decision{}, err
	}
	if err := u.rules.SettledHere(decision); err != nil {
		return entities.Decision{}, err
	}
	selection, err := u.rules.Select(decision, input.Option)
	if err != nil {
		return entities.Decision{}, err
	}
	decision.Status, decision.Selected = entities.DecisionConfirmed, selection
	decision.DecidedAt = u.clock.Now().Format(services.TimeFormat)
	decision.Evidence = append(decision.Evidence, evidenceConfirmedBy+input.Authority+evidenceEnd)
	if input.Rationale != "" {
		decision.Justification = input.Rationale
	}
	return decision, nil
}

func (u *ResolveDecisionUseCase) record(ctx context.Context, register entities.DecisionRegister, decision entities.Decision, input ResolveDecisionInput) (entities.DecisionEntry, error) {
	return u.ledger.Commit(ctx, register, decision, input.Authority)
}

func (u *ResolveDecisionUseCase) recount(ctx context.Context, entry entities.DecisionEntry) (DecisionOutcome, error) {
	open, err := u.counter.CountOpenDecisions(ctx, entry.Register.Demand)
	return DecisionOutcome{Entry: entry, OpenCritical: open}, err
}
