package errors

import "net/http"

const (
	GovernanceInvalid  Identifier = "GOVERNANCE_INVALID"
	PolicyUnknown      Identifier = "POLICY_UNKNOWN"
	PolicyValueInvalid Identifier = "POLICY_VALUE_INVALID"
	PolicyLocked       Identifier = "POLICY_LOCKED"
	AuthorityRequired  Identifier = "AUTHORITY_REQUIRED"
)

var governanceErrors = []Definition{
	{Code: 1600, Identifier: GovernanceInvalid, Message: "The governance of the project does not compile.", Description: "A layer sets an unknown policy, an invalid value or overrides a locked policy.", Severity: SeverityHigh, Status: http.StatusUnprocessableEntity, ExitCode: ExitConfiguration},
	{Code: 1601, Identifier: PolicyUnknown, Message: "The policy is not defined.", Description: "No policy catalog defines a policy with the given identifier.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitUsage},
	{Code: 1602, Identifier: PolicyValueInvalid, Message: "The value is not valid for the policy.", Description: "The value does not match the type, the options or the range of the policy.", Severity: SeverityLow, Status: http.StatusUnprocessableEntity, ExitCode: ExitUsage},
	{Code: 1603, Identifier: PolicyLocked, Message: "The policy is locked by a higher layer.", Description: "A layer with more authority locked the policy and it cannot be overridden here.", Severity: SeverityMedium, Status: http.StatusForbidden, ExitCode: ExitNoPermission},
	{Code: 1604, Identifier: AuthorityRequired, Message: "The action needs the authority of the owner.", Description: "The policy is protected or the action is reserved, and the caller did not state the required authority.", Severity: SeverityMedium, Status: http.StatusForbidden, ExitCode: ExitNoPermission},
}
