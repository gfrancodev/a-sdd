package errors

import "net/http"

const (
	EventUnknown         Identifier = "EVENT_UNKNOWN"
	HookBlocked          Identifier = "HOOK_BLOCKED"
	CapabilityUnknown    Identifier = "CAPABILITY_UNKNOWN"
	CapabilityUnresolved Identifier = "CAPABILITY_UNRESOLVED"
	CapabilityFailed     Identifier = "CAPABILITY_FAILED"
	ProcessFailed        Identifier = "PROCESS_FAILED"
)

var hookErrors = []Definition{
	{Code: 1700, Identifier: EventUnknown, Message: "The lifecycle event is not declared.", Description: "The lifecycle registry has no event with the given identifier.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitUsage},
	{Code: 1701, Identifier: HookBlocked, Message: "A blocking hook failed.", Description: "At least one blocking hook of the event failed and its failure action stops the transition.", Severity: SeverityHigh, Status: http.StatusPreconditionFailed, ExitCode: ExitBlocked},
	{Code: 1702, Identifier: CapabilityUnknown, Message: "The capability is not declared.", Description: "The capability registry has no capability with the given identifier.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitUsage},
	{Code: 1703, Identifier: CapabilityUnresolved, Message: "No provider performs the capability in this project.", Description: "Neither the plugin nor the project declares a provider for the capability.", Severity: SeverityMedium, Status: http.StatusFailedDependency, ExitCode: ExitUnavailable},
	{Code: 1704, Identifier: CapabilityFailed, Message: "The capability ran and failed.", Description: "The provider finished with a failure status.", Severity: SeverityMedium, Status: http.StatusUnprocessableEntity, ExitCode: ExitBlocked},
	{Code: 1705, Identifier: ProcessFailed, Message: "The command could not be started.", Description: "The executable was not found or the operating system refused to start it.", Severity: SeverityMedium, Status: http.StatusFailedDependency, ExitCode: ExitUnavailable},
}
