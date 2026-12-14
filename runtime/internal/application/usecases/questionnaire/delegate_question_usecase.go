package questionnaire

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// DelegateQuestionInput names the question its authority leaves to the agent.
type DelegateQuestionInput struct {
	Question  string
	Authority string
	Rationale string
	Demand    string
}

// DelegateQuestionUseCase records one question as delegated: the recommendation applies.
// The agent delegates only what the ask threshold already delegated; any other pending
// question needs the word of its authority.
type DelegateQuestionUseCase struct {
	board     *Board
	recorder  *Recorder
	counter   *OpenCounter
	rules     policies.QuestionRules
	decisions policies.DecisionRules
}

// NewDelegateQuestionUseCase creates the use case.
func NewDelegateQuestionUseCase(board *Board, recorder *Recorder, counter *OpenCounter) *DelegateQuestionUseCase {
	return &DelegateQuestionUseCase{board: board, recorder: recorder, counter: counter}
}

// Execute records the delegation.
func (u *DelegateQuestionUseCase) Execute(ctx context.Context, input DelegateQuestionInput) (QuestionOutcome, error) {
	located, err := u.locate(ctx, input)
	if err != nil {
		return QuestionOutcome{}, err
	}
	if err := u.check(located, input); err != nil {
		return QuestionOutcome{}, err
	}
	settled, err := u.record(ctx, located, input)
	if err != nil {
		return QuestionOutcome{}, err
	}
	return u.recount(ctx, located, settled)
}

func (u *DelegateQuestionUseCase) locate(ctx context.Context, input DelegateQuestionInput) (Located, error) {
	if err := u.decisions.Actor(input.Authority); err != nil {
		return Located{}, err
	}
	return u.board.Locate(ctx, input.Question, input.Demand)
}

func (u *DelegateQuestionUseCase) check(located Located, input DelegateQuestionInput) error {
	if err := u.rules.MayDelegate(located.Question, input.Authority); err != nil {
		return err
	}
	return u.rules.MayExcept(located.Question, located.Question.Advice.DelegatedValue, located.Inherited)
}

func (u *DelegateQuestionUseCase) record(ctx context.Context, located Located, input DelegateQuestionInput) (SettledQuestion, error) {
	return u.recorder.Settle(ctx, located.View.Board.Governance, delegation(located.Question, located.View, input.Authority, input.Rationale))
}

func (u *DelegateQuestionUseCase) recount(ctx context.Context, located Located, settled SettledQuestion) (QuestionOutcome, error) {
	counts, err := u.counter.Count(ctx, located.View.Demand)
	return QuestionOutcome{Demand: located.View.Demand, Settled: []SettledQuestion{settled}, Counts: counts}, err
}

// delegation builds the settlement of a delegated question: the value the rules name for
// a delegation, and whether the authority spoke or the ask threshold did.
func delegation(classified entities.ClassifiedQuestion, view View, actor string, rationale string) Settlement {
	settlement := Settlement{
		Question: classified, Option: classified.Advice.DelegatedOption, Value: classified.Advice.DelegatedValue, Status: entities.DecisionDelegated,
		Actor: actor, Rationale: rationale, Demand: view.Demand, Reason: classified.Reason,
		Evidence: evidenceThreshold + view.Board.Threshold + evidenceBecause + classified.Reason + evidenceReopen + evidenceEnd,
	}
	if actor == services.ActorUser {
		settlement.Reason, settlement.Evidence = reasonAuthority, evidenceDelegated+actor+evidenceEnd
	}
	return settlement
}
