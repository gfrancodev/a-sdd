package errors

import "net/http"

const (
	QuestionUnknown                Identifier = "QUESTION_UNKNOWN"
	OptionUnknown                  Identifier = "OPTION_UNKNOWN"
	QuestionnaireUnknown           Identifier = "QUESTIONNAIRE_UNKNOWN"
	QuestionNotPending             Identifier = "QUESTION_NOT_PENDING"
	QuestionPersistenceUnsupported Identifier = "QUESTION_PERSISTENCE_UNSUPPORTED"
	QuestionCatalogInvalid         Identifier = "QUESTION_CATALOG_INVALID"
	DecisionNotFound               Identifier = "DECISION_NOT_FOUND"
	DecisionInvalid                Identifier = "DECISION_INVALID"
	DecisionSettled                Identifier = "DECISION_SETTLED"
	DecisionAnsweredByQuestion     Identifier = "DECISION_ANSWERED_BY_QUESTION"
)

var questionnaireErrors = []Definition{
	{Code: 2700, Identifier: QuestionUnknown, Message: "The question does not exist.", Description: "No questionnaire declares a question with the given identifier.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitUsage},
	{Code: 2701, Identifier: OptionUnknown, Message: "The option does not exist.", Description: "The question has no option with the given identifier and does not accept custom values.", Severity: SeverityLow, Status: http.StatusUnprocessableEntity, ExitCode: ExitUsage},
	{Code: 2702, Identifier: QuestionnaireUnknown, Message: "The questionnaire does not exist.", Description: "The question catalog lists no questionnaire with the given identifier in the requested scope.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitUsage},
	{Code: 2703, Identifier: QuestionNotPending, Message: "The question is not waiting for a decision.", Description: "The question is already settled, does not apply, or waits for the answer to another question, so it cannot be delegated.", Severity: SeverityLow, Status: http.StatusConflict, ExitCode: ExitUsage},
	{Code: 2704, Identifier: QuestionPersistenceUnsupported, Message: "The answer cannot be stored at the level the question names.", Description: "The persistence of the question names a governance layer that is not decided in the session of a project.", Severity: SeverityMedium, Status: http.StatusUnprocessableEntity, ExitCode: ExitNoPermission},
	{Code: 2705, Identifier: QuestionCatalogInvalid, Message: "The question catalog cannot be interpreted.", Description: "A questionnaire of the catalog is missing or a question cannot be read, so no question is selected.", Severity: SeverityHigh, Status: http.StatusUnprocessableEntity, ExitCode: ExitConfiguration},
	{Code: 2710, Identifier: DecisionNotFound, Message: "The decision does not exist.", Description: "The decision register holds no decision with the given identifier.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitUsage},
	{Code: 2711, Identifier: DecisionInvalid, Message: "The decision is not well formed.", Description: "The decision lacks a field the register requires, repeats an alternative, or selects an alternative it does not list.", Severity: SeverityLow, Status: http.StatusUnprocessableEntity, ExitCode: ExitUsage},
	{Code: 2712, Identifier: DecisionSettled, Message: "The decision is already settled.", Description: "A confirmed or delegated decision is changed only by the user, who reopens it by deciding again.", Severity: SeverityMedium, Status: http.StatusForbidden, ExitCode: ExitNoPermission},
	{Code: 2713, Identifier: DecisionAnsweredByQuestion, Message: "The decision records a question that sets a governance policy.", Description: "The decision and the policy change together, so the decision is settled by answering or delegating its question.", Severity: SeverityLow, Status: http.StatusConflict, ExitCode: ExitUsage},
}
