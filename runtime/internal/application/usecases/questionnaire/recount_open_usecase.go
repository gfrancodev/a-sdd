package questionnaire

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// RecountOpenInput names the demand whose open decisions are recounted with the open questions.
type RecountOpenInput struct {
	Demand string
}

// RecountOpenUseCase stores the numbers the gates of governance and of decisions read.
type RecountOpenUseCase struct {
	counter *OpenCounter
}

// NewRecountOpenUseCase creates the use case.
func NewRecountOpenUseCase(counter *OpenCounter) *RecountOpenUseCase {
	return &RecountOpenUseCase{counter: counter}
}

// Execute recounts and stores the numbers.
func (u *RecountOpenUseCase) Execute(ctx context.Context, input RecountOpenInput) (entities.QuestionOpenCounts, error) {
	return u.recount(ctx, input)
}

func (u *RecountOpenUseCase) recount(ctx context.Context, input RecountOpenInput) (entities.QuestionOpenCounts, error) {
	return u.counter.Count(ctx, input.Demand)
}
