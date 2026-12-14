package errors

import "net/http"

const (
	SpecificationExists   Identifier = "SPECIFICATION_EXISTS"
	SpecificationMissing  Identifier = "SPECIFICATION_MISSING"
	TemplateInvalid       Identifier = "TEMPLATE_INVALID"
	TaskGraphCycle        Identifier = "TASK_GRAPH_CYCLE"
	TaskDependencyUnknown Identifier = "TASK_DEPENDENCY_UNKNOWN"
	ChangeNotFound        Identifier = "CHANGE_NOT_FOUND"
	ChangeStateInvalid    Identifier = "CHANGE_STATE_INVALID"
	ChangeRequired        Identifier = "CHANGE_REQUIRED"
	CheckpointMissing     Identifier = "CHECKPOINT_MISSING"
	RecordDuplicate       Identifier = "RECORD_DUPLICATE"
)

var specificationErrors = []Definition{
	{Code: 2900, Identifier: SpecificationExists, Message: "The specification document already exists.", Description: "The runtime never overwrites a specification. Edit the existing document or request a change.", Severity: SeverityLow, Status: http.StatusConflict, ExitCode: ExitBlocked},
	{Code: 2901, Identifier: SpecificationMissing, Message: "The specification document does not exist.", Description: "The operation needs a specification that was not written yet.", Severity: SeverityMedium, Status: http.StatusPreconditionFailed, ExitCode: ExitBlocked},
	{Code: 2902, Identifier: TemplateInvalid, Message: "A specification template does not render.", Description: "The template of the plugin is missing or malformed, or what it rendered is not a valid document.", Severity: SeverityHigh, Status: http.StatusInternalServerError, ExitCode: ExitConfiguration},
	{Code: 2903, Identifier: TaskGraphCycle, Message: "The task would create a dependency cycle.", Description: "With the stated dependencies a task would depend on itself, directly or through other tasks.", Severity: SeverityMedium, Status: http.StatusConflict, ExitCode: ExitDataError},
	{Code: 2904, Identifier: TaskDependencyUnknown, Message: "The task names a task that does not exist.", Description: "A dependency or a dependent task is not part of the task graph of the demand.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitDataError},
	{Code: 2905, Identifier: ChangeNotFound, Message: "The change request does not exist.", Description: "The change control register of the demand has no change with the given identifier.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitNoInput},
	{Code: 2906, Identifier: ChangeStateInvalid, Message: "The change request is not in a status that allows the operation.", Description: "Only a proposed change is approved or rejected, and only an approved change is applied.", Severity: SeverityMedium, Status: http.StatusConflict, ExitCode: ExitBlocked},
	{Code: 2907, Identifier: ChangeRequired, Message: "The master specification is approved, so the plan changes only through an approved change request.", Description: "Record the change, have it approved by its authority and name it in the operation.", Severity: SeverityMedium, Status: http.StatusPreconditionFailed, ExitCode: ExitBlocked},
	{Code: 2908, Identifier: CheckpointMissing, Message: "The demand has no checkpoint.", Description: "No checkpoint was recorded for the demand, so there is nothing to restore.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitNoInput},
	{Code: 2909, Identifier: RecordDuplicate, Message: "A record with this identifier already exists.", Description: "Identifiers are unique inside a register. Choose another identifier.", Severity: SeverityLow, Status: http.StatusConflict, ExitCode: ExitDataError},
}
