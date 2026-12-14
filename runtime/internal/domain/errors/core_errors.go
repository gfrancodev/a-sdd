package errors

import "net/http"

const (
	InternalFailure       Identifier = "INTERNAL_FAILURE"
	ArgumentInvalid       Identifier = "ARGUMENT_INVALID"
	OperationNotSupported Identifier = "OPERATION_NOT_SUPPORTED"
)

var coreErrors = []Definition{
	{Code: 1000, Identifier: InternalFailure, Message: "The runtime failed unexpectedly.", Description: "An error without a catalog entry reached the boundary of the runtime.", Severity: SeverityCritical, Status: http.StatusInternalServerError, ExitCode: ExitSoftware},
	{Code: 1001, Identifier: ArgumentInvalid, Message: "An argument is missing or invalid.", Description: "The caller sent an argument that the command or tool does not accept.", Severity: SeverityLow, Status: http.StatusUnprocessableEntity, ExitCode: ExitUsage},
	{Code: 1002, Identifier: OperationNotSupported, Message: "The operation is not supported in this build or environment.", Description: "The requested feature depends on an optional provider that is not present.", Severity: SeverityMedium, Status: http.StatusNotImplemented, ExitCode: ExitUnavailable},
}
