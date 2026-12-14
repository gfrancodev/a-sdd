package errors

import "net/http"

const (
	McpFailed             Identifier = "MCP_FAILED"
	ToolUnknown           Identifier = "TOOL_UNKNOWN"
	ToolArgumentInvalid   Identifier = "TOOL_ARGUMENT_INVALID"
	ToolDefinitionInvalid Identifier = "TOOL_DEFINITION_INVALID"
)

var mcpErrors = []Definition{
	{Code: 2500, Identifier: McpFailed, Message: "The protocol server failed.", Description: "The transport closed or the server could not register its tools.", Severity: SeverityMedium, Status: http.StatusServiceUnavailable, ExitCode: ExitUnavailable},
	{Code: 2501, Identifier: ToolUnknown, Message: "The tool does not exist.", Description: "The tool registry has no tool with the given name.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitNoInput},
	{Code: 2502, Identifier: ToolArgumentInvalid, Message: "The arguments of the tool call are invalid.", Description: "A required parameter is missing, a parameter is not declared, or a value does not have the declared type or option.", Severity: SeverityLow, Status: http.StatusUnprocessableEntity, ExitCode: ExitUsage},
	{Code: 2503, Identifier: ToolDefinitionInvalid, Message: "A tool of the registry is unsafe or inconsistent.", Description: "An argument template could let a value become a flag, names a parameter that is not declared, or an enum has no options. The server refuses to start rather than serve it.", Severity: SeverityHigh, Status: http.StatusInternalServerError, ExitCode: ExitConfiguration},
}
