package questionnaire

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/decision"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

const (
	detailOnboarding = " is an onboarding question: governance settles it, see asdd governance questions"
	detailRecorded   = " is already recorded as "
)

// OpenQuestionInput names the demand question the analysis of a demand found open.
type OpenQuestionInput struct {
	Question string
	Demand   string
}

// OpenQuestionUseCase records a demand question of the catalog as an unresolved decision
// of the demand, which makes the question pending.
type OpenQuestionUseCase struct {
	board    *Board
	recorder *Recorder
	counter  *OpenCounter
}

// NewOpenQuestionUseCase creates the use case.
func NewOpenQuestionUseCase(board *Board, recorder *Recorder, counter *OpenCounter) *OpenQuestionUseCase {
	return &OpenQuestionUseCase{board: board, recorder: recorder, counter: counter}
}

// Execute opens the decision.
func (u *OpenQuestionUseCase) Execute(ctx context.Context, input OpenQuestionInput) (decision.DecisionOutcome, error) {
	located, err := u.locate(ctx, input)
	if err != nil {
		return decision.DecisionOutcome{}, err
	}
	if err := u.check(located); err != nil {
		return decision.DecisionOutcome{}, err
	}
	entry, err := u.record(ctx, located)
	if err != nil {
		return decision.DecisionOutcome{}, err
	}
	return u.recount(ctx, entry)
}

func (u *OpenQuestionUseCase) locate(ctx context.Context, input OpenQuestionInput) (Located, error) {
	return u.board.Locate(ctx, input.Question, input.Demand)
}

func (u *OpenQuestionUseCase) check(located Located) error {
	question := located.Question.Question
	if question.Scope != entities.QuestionScopeDemand {
		return domainerrors.New(domainerrors.ArgumentInvalid, question.ID+detailOnboarding)
	}
	if recorded, exists := located.View.Register.ForQuestion(question.ID); exists {
		return domainerrors.New(domainerrors.ArgumentInvalid, question.ID+detailRecorded+recorded.ID)
	}
	return nil
}

func (u *OpenQuestionUseCase) record(ctx context.Context, located Located) (entities.DecisionEntry, error) {
	return u.recorder.Open(ctx, located.View.Register, located.Question)
}

func (u *OpenQuestionUseCase) recount(ctx context.Context, entry entities.DecisionEntry) (decision.DecisionOutcome, error) {
	open, err := u.counter.CountOpenDecisions(ctx, entry.Register.Demand)
	return decision.DecisionOutcome{Entry: entry, OpenCritical: open}, err
}
