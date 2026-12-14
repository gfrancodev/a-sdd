package composition

import (
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/decision"
	"github.com/gfrancodev/a-sdd/runtime/internal/application/usecases/questionnaire"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/xmlstore"
)

// QuestionnaireUseCases are the use cases of the governance questions and of the decision register.
type QuestionnaireUseCases struct {
	Questions         *questionnaire.ListQuestionsUseCase
	Recount           *questionnaire.RecountOpenUseCase
	Answer            *questionnaire.AnswerQuestionUseCase
	Delegate          *questionnaire.DelegateQuestionUseCase
	DelegateRemaining *questionnaire.DelegateRemainingUseCase
	OpenDecision      *questionnaire.OpenQuestionUseCase
	AddDecision       *decision.AddDecisionUseCase
	ListDecisions     *decision.ListDecisionsUseCase
	ResolveDecision   *decision.ResolveDecisionUseCase
	DelegateDecision  *decision.DelegateDecisionUseCase
}

// Questionnaire builds the use cases of the governance questions and of the decision register.
func (c *Container) Questionnaire() QuestionnaireUseCases {
	k := c.Kernel
	registers := xmlstore.NewDecisionRegisterRepository(c.Project, c.Machine)
	board := questionnaire.NewBoard(xmlstore.NewQuestionCatalogRepository(c.Resources), registers, k.Documents, k.Governance, k.Facts, k.Flow)
	counter := questionnaire.NewOpenCounter(board, k.Store)
	ledger := decision.NewLedger(registers, k.Protocol, k.Transitions)
	machine := questionnaire.NewMachinePolicyWriter(k.Documents, k.Governance, k.Clock)
	recorder := questionnaire.NewRecorder(registers, ledger, c.Governance.Set, machine, k.Clock)
	locator := decision.NewLocator(k.Documents, k.Flow, registers)
	return QuestionnaireUseCases{
		Questions:         questionnaire.NewListQuestionsUseCase(board),
		Recount:           questionnaire.NewRecountOpenUseCase(counter),
		Answer:            questionnaire.NewAnswerQuestionUseCase(board, recorder, counter),
		Delegate:          questionnaire.NewDelegateQuestionUseCase(board, recorder, counter),
		DelegateRemaining: questionnaire.NewDelegateRemainingUseCase(board, recorder, counter),
		OpenDecision:      questionnaire.NewOpenQuestionUseCase(board, recorder, counter),
		AddDecision:       decision.NewAddDecisionUseCase(locator, ledger, counter),
		ListDecisions:     decision.NewListDecisionsUseCase(locator, registers),
		ResolveDecision:   decision.NewResolveDecisionUseCase(locator, ledger, counter, k.Clock),
		DelegateDecision:  decision.NewDelegateDecisionUseCase(locator, ledger, counter, k.Clock),
	}
}
