package errors

import "net/http"

const (
	StudioUnavailable      Identifier = "STUDIO_UNAVAILABLE"
	StudioDocumentNotFound Identifier = "STUDIO_DOCUMENT_NOT_FOUND"
	StudioDocumentTooLarge Identifier = "STUDIO_DOCUMENT_TOO_LARGE"
	StudioTokenRequired    Identifier = "STUDIO_TOKEN_REQUIRED"
	StudioOriginRefused    Identifier = "STUDIO_ORIGIN_REFUSED"
	StudioRequestInvalid   Identifier = "STUDIO_REQUEST_INVALID"
	StudioRouteUnknown     Identifier = "STUDIO_ROUTE_UNKNOWN"
	StudioExportFailed     Identifier = "STUDIO_EXPORT_FAILED"
)

var studioErrors = []Definition{
	{Code: 2400, Identifier: StudioUnavailable, Message: "The studio could not start.", Description: "The local address is in use, the assets are missing or the runtime did not answer.", Severity: SeverityMedium, Status: http.StatusServiceUnavailable, ExitCode: ExitUnavailable},
	{Code: 2401, Identifier: StudioDocumentNotFound, Message: "The document is not one the studio can open.", Description: "The path is not among the documents of the scope. The studio opens only what it lists.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitNoInput},
	{Code: 2402, Identifier: StudioDocumentTooLarge, Message: "The document is too large to show.", Description: "The document is larger than the studio serves in one response.", Severity: SeverityLow, Status: http.StatusRequestEntityTooLarge, ExitCode: ExitDataError},
	{Code: 2403, Identifier: StudioTokenRequired, Message: "The session token is missing or wrong.", Description: "A request that changes something did not carry the token of this studio session.", Severity: SeverityHigh, Status: http.StatusForbidden, ExitCode: ExitNoPermission},
	{Code: 2404, Identifier: StudioOriginRefused, Message: "The request does not come from the studio.", Description: "The host or the origin of the request is not the local address of this studio.", Severity: SeverityHigh, Status: http.StatusForbidden, ExitCode: ExitNoPermission},
	{Code: 2405, Identifier: StudioRequestInvalid, Message: "The request is not valid.", Description: "A parameter has characters that an identifier does not have, or the body is not the expected JSON.", Severity: SeverityLow, Status: http.StatusUnprocessableEntity, ExitCode: ExitUsage},
	{Code: 2406, Identifier: StudioRouteUnknown, Message: "The studio has no such endpoint.", Description: "The path and the method match no endpoint of the studio contract.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitUsage},
	{Code: 2407, Identifier: StudioExportFailed, Message: "The studio report could not be written.", Description: "An interface module has a form the exporter does not join, the imports form a cycle, or the report could not be written to the output path.", Severity: SeverityMedium, Status: http.StatusInternalServerError, ExitCode: ExitSoftware},
}
