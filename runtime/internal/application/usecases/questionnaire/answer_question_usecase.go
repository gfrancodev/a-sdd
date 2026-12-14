package questionnaire

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

// AnswerQuestionInput is the answer of the authority of a question.
type AnswerQuestionInput struct {
	Question  string
	Value     string
	Authority string
	Rationale string
	Demand    string
}

// QuestionOutcome is the questions a command settled and the numbers the gates read after it.
type QuestionOutcome struct {
	Demand  string
	Settled []SettledQuestion
	Counts  entities.QuestionOpenCounts
}

// AnswerQuestionUseCase records the answer to a question as a confirmed decision and, when
// the question has a policy, as the confirmed value of that policy.
type AnswerQuestionUseCase struct {
	board     *Board
	recorder  *Recorder
	counter   *OpenCounter
	rules     policies.QuestionRules
	decisions policies.DecisionRules
}

// NewAnswerQuestionUseCase creates the use case.
func NewAnswerQuestionUseCase(board *Board, recorder *Recorder, counter *OpenCounter) *AnswerQuestionUseCase {
	return &AnswerQuestionUseCase{board: board, recorder: recorder, counter: counter}
}

// Execute records the answer.
func (u *AnswerQuestionUseCase) Execute(ctx context.Context, input AnswerQuestionInput) (QuestionOutcome, error) {
	located, err := u.locate(ctx, input)
	if err != nil {
		return QuestionOutcome{}, err
	}
	answer, err := u.check(located, input)
	if err != nil {
		return QuestionOutcome{}, err
	}
	settled, err := u.record(ctx, located, answer, input)
	if err != nil {
		return QuestionOutcome{}, err
	}
	return u.recount(ctx, located, settled)
}

func (u *AnswerQuestionUseCase) locate(ctx context.Context, input AnswerQuestionInput) (Located, error) {
	if err := u.decisions.Actor(input.Authority); err != nil {
		return Located{}, err
	}
	return u.board.Locate(ctx, input.Question, input.Demand)
}

func (u *AnswerQuestionUseCase) check(located Located, input AnswerQuestionInput) (policies.QuestionAnswer, error) {
	if err := u.rules.MayAnswer(located.Question, input.Authority); err != nil {
		return policies.QuestionAnswer{}, err
	}
	definition := located.View.Board.Governance.Policies[located.Question.Question.Policy].Definition
	answer, err := u.rules.Resolve(located.Question, definition, input.Value)
	if err != nil {
		return policies.QuestionAnswer{}, err
	}
	return answer, u.rules.MayExcept(located.Question, answer.Value, located.Inherited)
}

func (u *AnswerQuestionUseCase) record(ctx context.Context, located Located, answer policies.QuestionAnswer, input AnswerQuestionInput) (SettledQuestion, error) {
	return u.recorder.Settle(ctx, located.View.Board.Governance, Settlement{
		Question: located.Question, Option: answer.Option, Value: answer.Value, Status: entities.DecisionConfirmed,
		Actor: input.Authority, Rationale: input.Rationale, Demand: located.View.Demand,
		Evidence: evidenceAnswered + input.Authority + evidenceEnd,
	})
}

func (u *AnswerQuestionUseCase) recount(ctx context.Context, located Located, settled SettledQuestion) (QuestionOutcome, error) {
	counts, err := u.counter.Count(ctx, located.View.Demand)
	return QuestionOutcome{Demand: located.View.Demand, Settled: []SettledQuestion{settled}, Counts: counts}, err
}
