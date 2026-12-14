package errors

import "net/http"

const (
	EvalFailed          Identifier = "EVAL_FAILED"
	EvalNotFound        Identifier = "EVAL_NOT_FOUND"
	EvalFixtureMissing  Identifier = "EVAL_FIXTURE_MISSING"
	EvalCommandRefused  Identifier = "EVAL_COMMAND_REFUSED"
	EvalHarnessUnknown  Identifier = "EVAL_HARNESS_UNKNOWN"
	EvalHarnessRequired Identifier = "EVAL_HARNESS_REQUIRED"
)

var evaluationErrors = []Definition{
	{Code: 2800, Identifier: EvalFailed, Message: "At least one evaluation scenario failed.", Description: "A scenario of the evaluation dataset did not meet its expectations, or a scenario that passed in the baseline does not pass now.", Severity: SeverityMedium, Status: http.StatusUnprocessableEntity, ExitCode: ExitBlocked},
	{Code: 2801, Identifier: EvalNotFound, Message: "No evaluation scenario matches.", Description: "The dataset or the scenario named on the command line does not exist.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitNoInput},
	{Code: 2802, Identifier: EvalFixtureMissing, Message: "The fixture of the scenario cannot be prepared.", Description: "The fixture does not exist under evals/fixtures or Git could not create its repository.", Severity: SeverityMedium, Status: http.StatusFailedDependency, ExitCode: ExitConfiguration},
	{Code: 2803, Identifier: EvalCommandRefused, Message: "The scenario asks for a command it may not run.", Description: "A step of an evaluation scenario runs only the runtime itself and Git.", Severity: SeverityHigh, Status: http.StatusForbidden, ExitCode: ExitNoPermission},
	{Code: 2804, Identifier: EvalHarnessUnknown, Message: "The harness or the model is not in the matrix.", Description: "The harness or the model named on the command line is not declared under evals/harness-matrix or evals/model-matrix, or its executable is not installed.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitConfiguration},
	{Code: 2805, Identifier: EvalHarnessRequired, Message: "The model needs a harness.", Description: "A model was named without the harness that runs it.", Severity: SeverityLow, Status: http.StatusUnprocessableEntity, ExitCode: ExitUsage},
}
