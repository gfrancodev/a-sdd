package questionnaire

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// DelegateRemainingInput says who delegates every question that is left.
type DelegateRemainingInput struct {
	Authority string
	Rationale string
	Demand    string
}

// DelegateRemainingUseCase records as delegated every pending question one delegation may
// settle: what the ask threshold delegated and, on the word of the authority, the questions
// that would be asked, except the critical ones. Questions that a delegation makes pending
// are delegated in the same run.
type DelegateRemainingUseCase struct {
	board     *Board
	recorder  *Recorder
	counter   *OpenCounter
	rules     policies.QuestionRules
	decisions policies.DecisionRules
}

// NewDelegateRemainingUseCase creates the use case.
func NewDelegateRemainingUseCase(board *Board, recorder *Recorder, counter *OpenCounter) *DelegateRemainingUseCase {
	return &DelegateRemainingUseCase{board: board, recorder: recorder, counter: counter}
}

// Execute records the delegations.
func (u *DelegateRemainingUseCase) Execute(ctx context.Context, input DelegateRemainingInput) (QuestionOutcome, error) {
	if err := u.checkInput(input); err != nil {
		return QuestionOutcome{}, err
	}
	settled, done := []SettledQuestion{}, map[string]bool{}
	for {
		view, pending, err := u.pending(ctx, input, done)
		if err != nil {
			return QuestionOutcome{}, err
		}
		if len(pending) == 0 {
			break
		}
		recorded, err := u.record(ctx, view, pending, input)
		settled = append(settled, recorded...)
		if err != nil {
			return QuestionOutcome{}, err
		}
		done = u.mark(done, pending)
	}
	return u.recount(ctx, input, settled)
}

func (u *DelegateRemainingUseCase) checkInput(input DelegateRemainingInput) error {
	return u.decisions.Actor(input.Authority)
}

// pending classifies again and returns the questions this run has not delegated yet.
func (u *DelegateRemainingUseCase) pending(ctx context.Context, input DelegateRemainingInput, done map[string]bool) (View, []entities.ClassifiedQuestion, error) {
	view, err := u.board.Classify(ctx, input.Demand)
	if err != nil {
		return View{}, nil, err
	}
	inherited, err := u.board.Inherited(ctx)
	if err != nil {
		return View{}, nil, err
	}
	pending := []entities.ClassifiedQuestion{}
	for _, classified := range u.rules.Remaining(view.Board, input.Authority) {
		excepted := u.rules.MayExcept(classified, classified.Advice.DelegatedValue, inherited)
		if !done[classified.Question.ID] && excepted == nil {
			pending = append(pending, classified)
		}
	}
	return view, pending, nil
}

func (u *DelegateRemainingUseCase) record(ctx context.Context, view View, pending []entities.ClassifiedQuestion, input DelegateRemainingInput) ([]SettledQuestion, error) {
	settled := []SettledQuestion{}
	for _, classified := range pending {
		recorded, err := u.recorder.Settle(ctx, view.Board.Governance, delegation(classified, view, input.Authority, input.Rationale))
		if err != nil {
			return settled, err
		}
		settled = append(settled, recorded)
	}
	return settled, nil
}

func (u *DelegateRemainingUseCase) mark(done map[string]bool, pending []entities.ClassifiedQuestion) map[string]bool {
	for _, classified := range pending {
		done[classified.Question.ID] = true
	}
	return done
}

func (u *DelegateRemainingUseCase) recount(ctx context.Context, input DelegateRemainingInput, settled []SettledQuestion) (QuestionOutcome, error) {
	counts, err := u.counter.Count(ctx, input.Demand)
	return QuestionOutcome{Demand: input.Demand, Settled: settled, Counts: counts}, err
}
