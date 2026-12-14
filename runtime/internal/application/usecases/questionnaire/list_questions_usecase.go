package questionnaire

import (
	"context"
	"strconv"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	fallbackBatchLimit  = 5
	detailQuestionnaire = " is not a questionnaire of the catalog"
)

// ListQuestionsInput selects the questions to present.
type ListQuestionsInput struct {
	Demand        string
	Questionnaire string
	Maximum       int
	All           bool
}

// QuestionBatch is the next questions to ask and what the rules decided about the others.
type QuestionBatch struct {
	Demand     string
	Threshold  string
	Limit      int
	Ask        []entities.ClassifiedQuestion
	Later      []entities.ClassifiedQuestion
	Delegated  []entities.ClassifiedQuestion
	Deferred   []entities.ClassifiedQuestion
	Waiting    []entities.ClassifiedQuestion
	Others     []entities.ClassifiedQuestion
	Governance entities.EffectiveGovernance
}

// ListQuestionsUseCase selects the next batch of pending questions.
type ListQuestionsUseCase struct {
	board    *Board
	selector policies.QuestionSelector
}

// NewListQuestionsUseCase creates the use case.
func NewListQuestionsUseCase(board *Board) *ListQuestionsUseCase {
	return &ListQuestionsUseCase{board: board}
}

// Execute returns the batch.
func (u *ListQuestionsUseCase) Execute(ctx context.Context, input ListQuestionsInput) (QuestionBatch, error) {
	view, err := u.classify(ctx, input)
	if err != nil {
		return QuestionBatch{}, err
	}
	narrowed, err := u.narrow(view, input)
	if err != nil {
		return QuestionBatch{}, err
	}
	return u.batch(view, narrowed, input), nil
}

func (u *ListQuestionsUseCase) classify(ctx context.Context, input ListQuestionsInput) (View, error) {
	return u.board.Classify(ctx, input.Demand)
}

// narrow keeps the questions of one questionnaire when the caller names it.
func (u *ListQuestionsUseCase) narrow(view View, input ListQuestionsInput) (entities.QuestionBoard, error) {
	if input.Questionnaire == "" {
		return view.Board, nil
	}
	if _, listed := view.Catalog.Questionnaire(input.Questionnaire); !listed {
		return entities.QuestionBoard{}, domainerrors.New(domainerrors.QuestionnaireUnknown, input.Questionnaire+detailQuestionnaire)
	}
	narrowed := view.Board
	narrowed.Questions = []entities.ClassifiedQuestion{}
	for _, classified := range view.Board.Questions {
		if classified.Question.Questionnaire == input.Questionnaire {
			narrowed.Questions = append(narrowed.Questions, classified)
		}
	}
	return narrowed, nil
}

func (u *ListQuestionsUseCase) batch(view View, board entities.QuestionBoard, input ListQuestionsInput) QuestionBatch {
	limit := batchLimit(board.Governance, input.Maximum)
	asked := board.InState(entities.QuestionAsk)
	batch := QuestionBatch{
		Demand: view.Demand, Threshold: board.Threshold, Limit: limit, Governance: board.Governance,
		Ask:       u.selector.Batch(view.Catalog, asked, limit),
		Delegated: board.InState(entities.QuestionDelegate), Deferred: board.InState(entities.QuestionDefer), Waiting: board.InState(entities.QuestionWait),
		Later: []entities.ClassifiedQuestion{}, Others: []entities.ClassifiedQuestion{},
	}
	presented := map[string]bool{}
	for _, classified := range batch.Ask {
		presented[classified.Question.ID] = true
	}
	for _, classified := range asked {
		if !presented[classified.Question.ID] {
			batch.Later = append(batch.Later, classified)
		}
	}
	if input.All {
		batch.Others = board.InState(entities.QuestionSkip, entities.QuestionNotApplicable)
	}
	return batch
}

// batchLimit returns the size of a batch: what governance sets, lowered by the caller.
func batchLimit(governance entities.EffectiveGovernance, requested int) int {
	configured, _ := governance.Value(policies.QuestionBatchLimitPolicy)
	limit, err := strconv.Atoi(configured)
	if err != nil || limit < 1 {
		limit = fallbackBatchLimit
	}
	if requested > 0 && requested < limit {
		return requested
	}
	return limit
}
