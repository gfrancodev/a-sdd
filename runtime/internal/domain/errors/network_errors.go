package errors

import "net/http"

const (
	NetworkArchiveInvalid   Identifier = "NETWORK_ARCHIVE_INVALID"
	NetworkArchiveTooLarge  Identifier = "NETWORK_ARCHIVE_TOO_LARGE"
	NetworkCaptureNotFound  Identifier = "NETWORK_CAPTURE_NOT_FOUND"
	NetworkCaptureStoreFail Identifier = "NETWORK_CAPTURE_STORE_FAILED"
	NetworkQueryInvalid     Identifier = "NETWORK_QUERY_INVALID"
)

var networkErrors = []Definition{
	{Code: 3000, Identifier: NetworkArchiveInvalid, Message: "The file is not an HTTP Archive the runtime can read.", Description: "The JSON does not parse, the log or its entries are missing, or an entry has no request, response or start time.", Severity: SeverityLow, Status: http.StatusUnprocessableEntity, ExitCode: ExitDataError},
	{Code: 3001, Identifier: NetworkArchiveTooLarge, Message: "The capture is larger than governance allows.", Description: "The file is above debugging.har.max-size-mb. Capture a shorter scenario or raise the limit through governance.", Severity: SeverityLow, Status: http.StatusRequestEntityTooLarge, ExitCode: ExitDataError},
	{Code: 3002, Identifier: NetworkCaptureNotFound, Message: "No capture has that identifier.", Description: "The identifier names no capture in the local store of the project; it may have expired after the retention of governance.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitNoInput},
	{Code: 3003, Identifier: NetworkCaptureStoreFail, Message: "The capture could not be stored or read.", Description: "The local store of the project could not be written or holds a capture that no longer decodes.", Severity: SeverityMedium, Status: http.StatusInternalServerError, ExitCode: ExitInputOutput},
	{Code: 3004, Identifier: NetworkQueryInvalid, Message: "The query of the capture is not valid.", Description: "A status is outside 100 to 599, a duration is negative or the minimum is above the maximum.", Severity: SeverityLow, Status: http.StatusUnprocessableEntity, ExitCode: ExitUsage},
}
