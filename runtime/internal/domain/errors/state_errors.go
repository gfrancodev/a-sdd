package errors

import "net/http"

const (
	StateStoreUnavailable Identifier = "STATE_STORE_UNAVAILABLE"
	StateConflict         Identifier = "STATE_CONFLICT"
	LeaseHeld             Identifier = "LEASE_HELD"
)

var stateErrors = []Definition{
	{Code: 1500, Identifier: StateStoreUnavailable, Message: "The state of the project cannot be read or written.", Description: "The state store could not be opened, migrated or queried.", Severity: SeverityHigh, Status: http.StatusServiceUnavailable, ExitCode: ExitInputOutput},
	{Code: 1501, Identifier: StateConflict, Message: "The state changed while the operation was running.", Description: "The stored state of the entity is not the state the transition starts from.", Severity: SeverityMedium, Status: http.StatusConflict, ExitCode: ExitTemporary},
	{Code: 1502, Identifier: LeaseHeld, Message: "Another executor holds the task.", Description: "The task is leased to a different owner and the lease has not expired.", Severity: SeverityMedium, Status: http.StatusLocked, ExitCode: ExitBlocked},
}
