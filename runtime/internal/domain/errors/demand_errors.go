package errors

import "net/http"

const (
	ProjectNotInitialized Identifier = "PROJECT_NOT_INITIALIZED"
	DemandNotFound        Identifier = "DEMAND_NOT_FOUND"
	DemandNotSelected     Identifier = "DEMAND_NOT_SELECTED"
	DemandStateInvalid    Identifier = "DEMAND_STATE_INVALID"
	WorkflowUnknown       Identifier = "WORKFLOW_UNKNOWN"
	TransitionNotAllowed  Identifier = "TRANSITION_NOT_ALLOWED"
	BudgetExhausted       Identifier = "BUDGET_EXHAUSTED"
	ClassificationInvalid Identifier = "CLASSIFICATION_INVALID"
)

var demandErrors = []Definition{
	{Code: 1900, Identifier: ProjectNotInitialized, Message: "The project was not initialized.", Description: "The project has no state directory or no project record.", Severity: SeverityLow, Status: http.StatusPreconditionFailed, ExitCode: ExitConfiguration},
	{Code: 1901, Identifier: DemandNotFound, Message: "The demand does not exist.", Description: "No demand with the given identifier exists in the project.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitNoInput},
	{Code: 1902, Identifier: DemandNotSelected, Message: "No demand is active.", Description: "The command needs a demand and the project has no active demand.", Severity: SeverityLow, Status: http.StatusPreconditionFailed, ExitCode: ExitUsage},
	{Code: 1903, Identifier: DemandStateInvalid, Message: "The demand is not in a state that allows the operation.", Description: "The operation is only valid in other states of the demand state machine.", Severity: SeverityMedium, Status: http.StatusConflict, ExitCode: ExitBlocked},
	{Code: 1904, Identifier: WorkflowUnknown, Message: "The workflow does not exist.", Description: "The classification names a workflow that the protocol does not declare.", Severity: SeverityMedium, Status: http.StatusNotFound, ExitCode: ExitConfiguration},
	{Code: 1905, Identifier: TransitionNotAllowed, Message: "The state machine has no such transition.", Description: "No transition leads from the current state to the requested one.", Severity: SeverityMedium, Status: http.StatusConflict, ExitCode: ExitBlocked},
	{Code: 1907, Identifier: BudgetExhausted, Message: "The budget of the demand is exhausted.", Description: "The reported cost reached the budget governance sets for a demand and the runtime blocked the demand.", Severity: SeverityHigh, Status: http.StatusPaymentRequired, ExitCode: ExitBlocked},
	{Code: 1906, Identifier: ClassificationInvalid, Message: "The classification is not valid.", Description: "Type, complexity or risk is missing or outside the accepted values.", Severity: SeverityLow, Status: http.StatusUnprocessableEntity, ExitCode: ExitUsage},
}
