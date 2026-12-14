package errors

import "net/http"

const (
	TaskNotFound      Identifier = "TASK_NOT_FOUND"
	TaskGraphMissing  Identifier = "TASK_GRAPH_MISSING"
	TaskStateInvalid  Identifier = "TASK_STATE_INVALID"
	TaskScopeConflict Identifier = "TASK_SCOPE_CONFLICT"
)

var taskErrors = []Definition{
	{Code: 2000, Identifier: TaskNotFound, Message: "The task does not exist.", Description: "The task graph of the demand has no task with the given identifier.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitNoInput},
	{Code: 2001, Identifier: TaskGraphMissing, Message: "The demand has no task graph.", Description: "The plan of the demand was not written yet.", Severity: SeverityMedium, Status: http.StatusPreconditionFailed, ExitCode: ExitBlocked},
	{Code: 2002, Identifier: TaskStateInvalid, Message: "The task is not in a state that allows the operation.", Description: "The operation is only valid in other states of the task state machine.", Severity: SeverityMedium, Status: http.StatusConflict, ExitCode: ExitBlocked},
	{Code: 2003, Identifier: TaskScopeConflict, Message: "The write scope collides with a task in progress.", Description: "Another leased task declares a write scope that overlaps this one.", Severity: SeverityMedium, Status: http.StatusConflict, ExitCode: ExitBlocked},
}
