package errors

import "net/http"

const (
	XMLMalformed           Identifier = "XML_MALFORMED"
	XMLDoctypeForbidden    Identifier = "XML_DOCTYPE_FORBIDDEN"
	XMLSchemaUnavailable   Identifier = "XML_SCHEMA_UNAVAILABLE"
	XMLAssertionsInvalid   Identifier = "XML_ASSERTIONS_INVALID"
	XMLExpressionInvalid   Identifier = "XML_EXPRESSION_INVALID"
	XMLEvaluationFailed    Identifier = "XML_EVALUATION_FAILED"
	XMLSerializationFailed Identifier = "XML_SERIALIZATION_FAILED"
)

var xmlErrors = []Definition{
	{Code: 1100, Identifier: XMLMalformed, Message: "The document is not well formed XML.", Description: "The parser rejected the document.", Severity: SeverityMedium, Status: http.StatusUnprocessableEntity, ExitCode: ExitDataError},
	{Code: 1101, Identifier: XMLDoctypeForbidden, Message: "Document type declarations are not allowed.", Description: "A-SDD documents never carry a DOCTYPE. This removes entity expansion and external entity attacks.", Severity: SeverityHigh, Status: http.StatusUnprocessableEntity, ExitCode: ExitDataError},
	{Code: 1102, Identifier: XMLSchemaUnavailable, Message: "The schema of the document could not be loaded.", Description: "The schema file is missing from the plugin resources or does not compile.", Severity: SeverityHigh, Status: http.StatusInternalServerError, ExitCode: ExitConfiguration},
	{Code: 1103, Identifier: XMLAssertionsInvalid, Message: "The assertion file could not be compiled.", Description: "A Schematron file of the plugin is invalid.", Severity: SeverityHigh, Status: http.StatusInternalServerError, ExitCode: ExitConfiguration},
	{Code: 1104, Identifier: XMLExpressionInvalid, Message: "The XPath expression is invalid.", Description: "The expression does not compile as XPath 3.1.", Severity: SeverityLow, Status: http.StatusUnprocessableEntity, ExitCode: ExitUsage},
	{Code: 1105, Identifier: XMLEvaluationFailed, Message: "The XPath expression could not be evaluated.", Description: "Evaluation failed or exceeded the operation limit of the query policy.", Severity: SeverityMedium, Status: http.StatusUnprocessableEntity, ExitCode: ExitDataError},
	{Code: 1106, Identifier: XMLSerializationFailed, Message: "The document could not be written.", Description: "Serialization or canonicalization of the document tree failed.", Severity: SeverityMedium, Status: http.StatusInternalServerError, ExitCode: ExitSoftware},
}
