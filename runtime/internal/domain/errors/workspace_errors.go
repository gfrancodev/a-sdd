package errors

import "net/http"

const (
	NotARepository                Identifier = "NOT_A_REPOSITORY"
	GitFailed                     Identifier = "GIT_FAILED"
	WorkspaceUnsafe               Identifier = "WORKSPACE_UNSAFE"
	ResourceNotOwned              Identifier = "RESOURCE_NOT_OWNED"
	WorkspaceResourceNotFound     Identifier = "WORKSPACE_RESOURCE_NOT_FOUND"
	WorkspaceResourceStateInvalid Identifier = "WORKSPACE_RESOURCE_STATE_INVALID"
	BranchNameInvalid             Identifier = "BRANCH_NAME_INVALID"
	SynchronizationConflict       Identifier = "SYNCHRONIZATION_CONFLICT"
	WorkspaceOperationRefused     Identifier = "WORKSPACE_OPERATION_REFUSED"
	DeliveryWaiting               Identifier = "DELIVERY_WAITING"
)

var workspaceErrors = []Definition{
	{Code: 2200, Identifier: NotARepository, Message: "The project is not a Git repository.", Description: "The operation needs Git and the project root has no repository.", Severity: SeverityLow, Status: http.StatusPreconditionFailed, ExitCode: ExitConfiguration},
	{Code: 2201, Identifier: GitFailed, Message: "A Git command failed.", Description: "Git finished with an error for a command the runtime ran.", Severity: SeverityMedium, Status: http.StatusFailedDependency, ExitCode: ExitUnavailable},
	{Code: 2202, Identifier: WorkspaceUnsafe, Message: "The workspace operation would lose work.", Description: "The safe cleanup gate or the synchronization policy refused the operation.", Severity: SeverityHigh, Status: http.StatusPreconditionFailed, ExitCode: ExitBlocked},
	{Code: 2203, Identifier: ResourceNotOwned, Message: "The resource was not created by the runtime.", Description: "The runtime only removes resources it created or adopted explicitly.", Severity: SeverityMedium, Status: http.StatusForbidden, ExitCode: ExitNoPermission},
	{Code: 2204, Identifier: WorkspaceResourceNotFound, Message: "The resource is not in the register.", Description: "No registered resource has the given identifier or location.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitNoInput},
	{Code: 2205, Identifier: WorkspaceResourceStateInvalid, Message: "The resource is not in a state that allows the operation.", Description: "The resource state machine has no transition for the requested change, or the resource still exists.", Severity: SeverityLow, Status: http.StatusConflict, ExitCode: ExitBlocked},
	{Code: 2206, Identifier: BranchNameInvalid, Message: "The branch name is not acceptable.", Description: "The name is not a valid reference, does not follow the pattern of governance or names a protected branch.", Severity: SeverityLow, Status: http.StatusUnprocessableEntity, ExitCode: ExitDataError},
	{Code: 2207, Identifier: SynchronizationConflict, Message: "The branch cannot take in its base without a conflict.", Description: "Synchronization stopped and changed nothing. The conflict is resolved by its authority, never by force.", Severity: SeverityMedium, Status: http.StatusConflict, ExitCode: ExitBlocked},
	{Code: 2208, Identifier: WorkspaceOperationRefused, Message: "Governance or the repository refused the workspace operation.", Description: "A policy of the effective governance, a limit or the state of the repository does not allow the operation.", Severity: SeverityMedium, Status: http.StatusPreconditionFailed, ExitCode: ExitBlocked},
	{Code: 2209, Identifier: DeliveryWaiting, Message: "The delivery did not reach the state governance requires.", Description: "A fact the next delivery state needs is missing or could not be observed.", Severity: SeverityLow, Status: http.StatusPreconditionFailed, ExitCode: ExitBlocked},
}
