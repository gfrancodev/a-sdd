// Package questionnaire holds the use cases of the governance questions: which ones are
// pending, how an answer or a delegation is recorded and how many critical ones stay open.
package questionnaire

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	detailInitialize = "run asdd init"
	detailCatalog    = " is not a question of the catalog; list them with asdd governance questions --all"
)

// View is the catalog with the verdict of every question of the project or of one demand.
type View struct {
	Demand   string
	Catalog  entities.QuestionCatalog
	Board    entities.QuestionBoard
	Register entities.DecisionRegister
}

// Located is one question with its verdict in the scope a command works on.
type Located struct {
	View      View
	Question  entities.ClassifiedQuestion
	Inherited entities.EffectiveGovernance
}

// Board classifies the questions of the catalog with the selection rules.
type Board struct {
	catalog    interfaces.QuestionCatalogRepository
	registers  interfaces.DecisionRegisterRepository
	project    interfaces.ProjectRepository
	governance *services.GovernanceService
	facts      *services.FactService
	flow       *services.DemandFlowService
	selector   policies.QuestionSelector
}

// NewBoard creates the board.
func NewBoard(catalog interfaces.QuestionCatalogRepository, registers interfaces.DecisionRegisterRepository, project interfaces.ProjectRepository, governance *services.GovernanceService, facts *services.FactService, flow *services.DemandFlowService) *Board {
	return &Board{catalog: catalog, registers: registers, project: project, governance: governance, facts: facts, flow: flow}
}

// Classify returns the verdict of the onboarding questions for the project. With a demand
// it classifies them under the governance and the facts of the demand, together with the
// demand questions.
func (b *Board) Classify(ctx context.Context, demand string) (View, error) {
	if !b.project.Initialized(ctx) {
		return View{}, domainerrors.New(domainerrors.ProjectNotInitialized, detailInitialize)
	}
	catalog, err := b.catalog.Load(ctx)
	if err != nil {
		return View{}, err
	}
	evidence, register, err := b.evidence(ctx, demand)
	if err != nil {
		return View{}, err
	}
	return View{Demand: demand, Catalog: catalog, Board: b.selector.Classify(catalog, evidence), Register: register}, nil
}

// Locate returns one question with its verdict. A demand question without a named demand
// is located in the active demand.
func (b *Board) Locate(ctx context.Context, id string, demand string) (Located, error) {
	catalog, err := b.catalog.Load(ctx)
	if err != nil {
		return Located{}, err
	}
	question, declared := catalog.Find(id)
	if !declared {
		return Located{}, domainerrors.New(domainerrors.QuestionUnknown, id+detailCatalog)
	}
	if question.Scope == entities.QuestionScopeDemand && demand == "" {
		demand, err = b.flow.Active(ctx, "")
	}
	if err != nil {
		return Located{}, err
	}
	view, err := b.Classify(ctx, demand)
	if err != nil {
		return Located{}, err
	}
	inherited, err := b.Inherited(ctx)
	classified, _ := view.Board.Find(id)
	return Located{View: view, Question: classified, Inherited: inherited}, err
}

// Inherited returns the governance of the project, which a demand inherits.
func (b *Board) Inherited(ctx context.Context) (entities.EffectiveGovernance, error) {
	return b.governance.Effective(ctx, "")
}

// evidence gathers what the selection rules read for a scope.
func (b *Board) evidence(ctx context.Context, demand string) (policies.QuestionEvidence, entities.DecisionRegister, error) {
	governance, err := b.governance.Effective(ctx, demand)
	if err != nil {
		return policies.QuestionEvidence{}, entities.DecisionRegister{}, err
	}
	facts, err := b.facts.Facts(ctx, entities.ScopeContext{DemandID: demand})
	if err != nil {
		return policies.QuestionEvidence{}, entities.DecisionRegister{}, err
	}
	evaluator, err := b.facts.Evaluator(ctx)
	if err != nil {
		return policies.QuestionEvidence{}, entities.DecisionRegister{}, err
	}
	findings, err := b.findings(ctx, demand)
	if err != nil {
		return policies.QuestionEvidence{}, entities.DecisionRegister{}, err
	}
	evidence := policies.QuestionEvidence{Governance: governance, Findings: findings, Facts: facts, Evaluator: evaluator, Demand: demand, Decisions: map[string]entities.Decision{}, Scopes: []entities.QuestionScope{entities.QuestionScopeOnboarding}}
	if demand == "" {
		return evidence, entities.DecisionRegister{}, nil
	}
	register, err := b.registers.Load(ctx, entities.DecisionRegisterScope{Kind: entities.DecisionRegisterDemand, Demand: demand})
	if err != nil {
		return policies.QuestionEvidence{}, entities.DecisionRegister{}, err
	}
	evidence.Scopes = append(evidence.Scopes, entities.QuestionScopeDemand)
	for _, decision := range register.Decisions {
		if decision.Question != "" {
			evidence.Decisions[decision.Question] = decision
		}
	}
	return evidence, register, nil
}

// findings returns the values discovery left in the layers without the word of an
// authority: the assignments that are detected or inferred. A later layer wins.
func (b *Board) findings(ctx context.Context, demand string) (map[string]entities.PolicyAssignment, error) {
	layers, _, err := b.project.GovernanceLayers(ctx, demand)
	if err != nil {
		return nil, err
	}
	findings := map[string]entities.PolicyAssignment{}
	for _, layer := range layers {
		for _, assignment := range layer.Assignments {
			if assignment.Status == entities.StatusDetected || assignment.Status == entities.StatusInferred {
				findings[assignment.ID] = assignment
			}
		}
	}
	return findings, nil
}
