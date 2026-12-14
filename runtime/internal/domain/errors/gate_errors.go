package errors

import "net/http"

const (
	GateUnknown Identifier = "GATE_UNKNOWN"
	GateFailed  Identifier = "GATE_FAILED"
)

var gateErrors = []Definition{
	{Code: 1800, Identifier: GateUnknown, Message: "The gate is not declared.", Description: "No gate document declares a gate with the given identifier.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitUsage},
	{Code: 1801, Identifier: GateFailed, Message: "A blocking gate did not pass.", Description: "At least one check of a blocking gate failed, so the transition cannot happen.", Severity: SeverityHigh, Status: http.StatusPreconditionFailed, ExitCode: ExitBlocked},
}
