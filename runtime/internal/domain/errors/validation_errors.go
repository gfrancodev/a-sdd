package errors

import "net/http"

const (
	DocumentKindUnknown Identifier = "DOCUMENT_KIND_UNKNOWN"
	DocumentInvalid     Identifier = "DOCUMENT_INVALID"
	PluginInvalid       Identifier = "PLUGIN_INVALID"
)

var validationErrors = []Definition{
	{Code: 1300, Identifier: DocumentKindUnknown, Message: "No schema is registered for this document.", Description: "The root element of the document is not in the schema catalog.", Severity: SeverityMedium, Status: http.StatusUnprocessableEntity, ExitCode: ExitDataError},
	{Code: 1301, Identifier: DocumentInvalid, Message: "The document is invalid.", Description: "The document violates its schema or its assertions.", Severity: SeverityMedium, Status: http.StatusUnprocessableEntity, ExitCode: ExitDataError},
	{Code: 1302, Identifier: PluginInvalid, Message: "The plugin sources are invalid.", Description: "Self validation of the semantic base found blocking issues.", Severity: SeverityHigh, Status: http.StatusUnprocessableEntity, ExitCode: ExitDataError},
}
