package errors

import "net/http"

const (
	GuardDenied    Identifier = "GUARD_DENIED"
	SecretDetected Identifier = "SECRET_DETECTED"
)

var guardErrors = []Definition{
	{Code: 2600, Identifier: GuardDenied, Message: "A guard denied the action.", Description: "A permission guard or the secret firewall refused the command or the path.", Severity: SeverityHigh, Status: http.StatusForbidden, ExitCode: ExitNoPermission},
	{Code: 2601, Identifier: SecretDetected, Message: "A secret was found.", Description: "The secret scan found a value that matches a secret pattern.", Severity: SeverityCritical, Status: http.StatusUnprocessableEntity, ExitCode: ExitBlocked},
}
