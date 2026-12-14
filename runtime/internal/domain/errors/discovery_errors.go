package errors

import "net/http"

const (
	DiscoveryFailed           Identifier = "DISCOVERY_FAILED"
	EnvironmentNotReady       Identifier = "ENVIRONMENT_NOT_READY"
	DiscoveryScopeUnknown     Identifier = "DISCOVERY_SCOPE_UNKNOWN"
	DiscoveryFindingInvalid   Identifier = "DISCOVERY_FINDING_INVALID"
	DiscoveryFindingConfirmed Identifier = "DISCOVERY_FINDING_CONFIRMED"
	DiscoveryProfileUnknown   Identifier = "DISCOVERY_PROFILE_UNKNOWN"
)

var discoveryErrors = []Definition{
	{Code: 2100, Identifier: DiscoveryFailed, Message: "Discovery could not finish.", Description: "A detector document is invalid or the inspected location cannot be read.", Severity: SeverityMedium, Status: http.StatusUnprocessableEntity, ExitCode: ExitDataError},
	{Code: 2101, Identifier: EnvironmentNotReady, Message: "The environment is missing a required tool.", Description: "A required tool of the environment requirements does not run on this machine.", Severity: SeverityHigh, Status: http.StatusFailedDependency, ExitCode: ExitUnavailable},
	{Code: 2102, Identifier: DiscoveryScopeUnknown, Message: "The discovery scope is not known.", Description: "Discovery recognizes the machine, the harness, the project or all of them.", Severity: SeverityLow, Status: http.StatusUnprocessableEntity, ExitCode: ExitUsage},
	{Code: 2103, Identifier: DiscoveryFindingInvalid, Message: "The finding cannot be recorded.", Description: "A recorded finding needs a subject that is an identifier, a value, a known confidence and at least one piece of evidence.", Severity: SeverityLow, Status: http.StatusUnprocessableEntity, ExitCode: ExitUsage},
	{Code: 2104, Identifier: DiscoveryFindingConfirmed, Message: "A person confirmed this finding.", Description: "A finding with status confirmed is never replaced by a detected or inferred one.", Severity: SeverityMedium, Status: http.StatusConflict, ExitCode: ExitBlocked},
	{Code: 2105, Identifier: DiscoveryProfileUnknown, Message: "The governance profile is not known.", Description: "The project can only start from a profile the plugin ships.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitUsage},
}
