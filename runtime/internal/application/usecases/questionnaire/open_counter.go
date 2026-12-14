package questionnaire

import (
	"context"
	"strconv"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// OpenCounter keeps the two numbers the gates read equal to what the questions and the
// registers say: the critical onboarding questions without an answer, and the critical
// decisions of a demand without one.
type OpenCounter struct {
	board *Board
	store interfaces.StateStore
}

// NewOpenCounter creates the counter.
func NewOpenCounter(board *Board, store interfaces.StateStore) *OpenCounter {
	return &OpenCounter{board: board, store: store}
}

// Count recounts and stores the open critical questions of the project and, when a demand
// is named, its open critical decisions. A critical question that still waits for another
// one counts: nothing answers it yet.
func (c *OpenCounter) Count(ctx context.Context, demand string) (entities.QuestionOpenCounts, error) {
	project, err := c.board.Classify(ctx, "")
	if err != nil {
		return entities.QuestionOpenCounts{}, err
	}
	counts := entities.QuestionOpenCounts{Demand: demand, OpenQuestions: project.Board.UnresolvedCritical(entities.QuestionScopeOnboarding), OpenDecisions: []string{}, GovernanceGaps: []string{}}
	counts.Questions = len(counts.OpenQuestions)
	if err := c.store.SetSetting(ctx, services.SettingOpenQuestions, strconv.Itoa(counts.Questions)); err != nil {
		return entities.QuestionOpenCounts{}, err
	}
	if demand == "" {
		return counts, nil
	}
	scoped, err := c.board.Classify(ctx, demand)
	if err != nil {
		return entities.QuestionOpenCounts{}, err
	}
	counts.GovernanceGaps = missingFrom(scoped.Board.UnresolvedCritical(entities.QuestionScopeOnboarding), counts.OpenQuestions)
	counts.OpenDecisions = openDecisions(scoped)
	counts.Decisions, counts.DecisionsRecorded = len(counts.OpenDecisions)+len(counts.GovernanceGaps), true
	return counts, c.store.SetSetting(ctx, services.SettingOpenDecisions+demand, strconv.Itoa(counts.Decisions))
}

// CountOpenDecisions recounts and returns the open critical decisions of a demand.
func (c *OpenCounter) CountOpenDecisions(ctx context.Context, demand string) (int, error) {
	counts, err := c.Count(ctx, demand)
	return counts.Decisions, err
}

// openDecisions returns the critical decisions of the register that need their authority,
// and the critical demand questions that are unresolved under another record.
func openDecisions(view View) []string {
	open, counted := []string{}, map[string]bool{}
	for _, decision := range view.Register.OpenCritical() {
		open, counted[decision.ID] = append(open, decision.ID), true
	}
	for _, classified := range view.Board.Questions {
		unresolved := classified.Question.Scope == entities.QuestionScopeDemand && classified.Question.Critical() && classified.Unresolved()
		if unresolved && !counted[classified.Decision] {
			open = append(open, classified.Question.ID)
		}
	}
	return open
}

func missingFrom(values []string, known []string) []string {
	present := map[string]bool{}
	for _, value := range known {
		present[value] = true
	}
	missing := []string{}
	for _, value := range values {
		if !present[value] {
			missing = append(missing, value)
		}
	}
	return missing
}
