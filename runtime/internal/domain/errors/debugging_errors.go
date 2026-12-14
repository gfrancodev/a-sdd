package errors

import "net/http"

const (
	DebugSignalUnknown        Identifier = "DEBUG_SIGNAL_UNKNOWN"
	DebugSessionNotFound      Identifier = "DEBUG_SESSION_NOT_FOUND"
	DebugSessionClosed        Identifier = "DEBUG_SESSION_CLOSED"
	DebugHypothesisNotFound   Identifier = "DEBUG_HYPOTHESIS_NOT_FOUND"
	DebugEvidenceRequired     Identifier = "DEBUG_EVIDENCE_REQUIRED"
	DebugEvidenceUnknown      Identifier = "DEBUG_EVIDENCE_UNKNOWN"
	DebugRootCauseUnconfirmed Identifier = "DEBUG_ROOT_CAUSE_UNCONFIRMED"
	DebugOutOfOrder           Identifier = "DEBUG_OUT_OF_ORDER"
	DebugBudgetExhausted      Identifier = "DEBUG_BUDGET_EXHAUSTED"
	ToolNeedUnknown           Identifier = "TOOL_NEED_UNKNOWN"
)

var debuggingErrors = []Definition{
	{Code: 3100, Identifier: DebugSignalUnknown, Message: "No debugging strategy declares that signal.", Description: "The signal given to start a session is not a signal of protocol/debugging/strategies.xml. List them with asdd debug strategy.", Severity: SeverityLow, Status: http.StatusUnprocessableEntity, ExitCode: ExitUsage},
	{Code: 3101, Identifier: DebugSessionNotFound, Message: "No debug session has that identifier.", Description: "The identifier names no session in the debug directory of the demand.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitNoInput},
	{Code: 3102, Identifier: DebugSessionClosed, Message: "The debug session no longer accepts changes.", Description: "The session is verified or blocked. Open a new session for a new investigation.", Severity: SeverityLow, Status: http.StatusConflict, ExitCode: ExitDataError},
	{Code: 3103, Identifier: DebugHypothesisNotFound, Message: "The session has no such hypothesis.", Description: "The hypothesis identifier is not one of the session.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitNoInput},
	{Code: 3104, Identifier: DebugEvidenceRequired, Message: "This step needs evidence.", Description: "A reproduction, a test of a hypothesis and a verification are recorded only with at least one evidence identifier.", Severity: SeverityMedium, Status: http.StatusUnprocessableEntity, ExitCode: ExitBlocked},
	{Code: 3105, Identifier: DebugEvidenceUnknown, Message: "The evidence cited does not exist.", Description: "The identifier is neither an evidence record of the runtime nor an imported capture.", Severity: SeverityHigh, Status: http.StatusUnprocessableEntity, ExitCode: ExitBlocked},
	{Code: 3106, Identifier: DebugRootCauseUnconfirmed, Message: "A root cause comes only from a confirmed hypothesis.", Description: "The hypothesis named for the root cause is proposed, refuted or inconclusive.", Severity: SeverityHigh, Status: http.StatusUnprocessableEntity, ExitCode: ExitBlocked},
	{Code: 3107, Identifier: DebugOutOfOrder, Message: "The session is not at the step this needs.", Description: "A resolution needs a root cause and a regression test; a verification needs a resolution.", Severity: SeverityMedium, Status: http.StatusConflict, ExitCode: ExitBlocked},
	{Code: 3108, Identifier: DebugBudgetExhausted, Message: "The session reached its hypothesis, time or cost budget.", Description: "debugging.hypotheses.max hypotheses were proposed without a confirmed cause, the session stayed open longer than debugging.session.max-minutes or the demand recorded more usage than debugging.session.max-cost-usd while it was open. The session is blocked and escalates to the workflow of its strategy.", Severity: SeverityMedium, Status: http.StatusConflict, ExitCode: ExitBlocked},
	{Code: 3109, Identifier: ToolNeedUnknown, Message: "No need of the routing registry has that identifier.", Description: "List the needs with asdd tool route without arguments.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitUsage},
}
