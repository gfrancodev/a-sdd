package errors

import "net/http"

const (
	ResourceNotFound      Identifier = "RESOURCE_NOT_FOUND"
	ResourceUnreadable    Identifier = "RESOURCE_UNREADABLE"
	ResourcePathForbidden Identifier = "RESOURCE_PATH_FORBIDDEN"
	ResourceWriteFailed   Identifier = "RESOURCE_WRITE_FAILED"
	FrontmatterInvalid    Identifier = "FRONTMATTER_INVALID"
)

var resourceErrors = []Definition{
	{Code: 1200, Identifier: ResourceNotFound, Message: "The resource does not exist.", Description: "No file or semantic resource matches the given identifier or path.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitNoInput},
	{Code: 1201, Identifier: ResourceUnreadable, Message: "The resource could not be read.", Description: "The file exists but reading it failed.", Severity: SeverityMedium, Status: http.StatusInternalServerError, ExitCode: ExitInputOutput},
	{Code: 1202, Identifier: ResourcePathForbidden, Message: "The path is outside the allowed scope.", Description: "The path is absolute, escapes its root or is not part of an authorized collection.", Severity: SeverityHigh, Status: http.StatusForbidden, ExitCode: ExitNoPermission},
	{Code: 1203, Identifier: ResourceWriteFailed, Message: "The resource could not be written.", Description: "Creating the directory or writing the file failed.", Severity: SeverityMedium, Status: http.StatusInternalServerError, ExitCode: ExitCannotCreate},
	{Code: 1204, Identifier: FrontmatterInvalid, Message: "The frontmatter of the file is invalid.", Description: "A skill or agent file has no YAML frontmatter, or the frontmatter does not parse.", Severity: SeverityMedium, Status: http.StatusUnprocessableEntity, ExitCode: ExitDataError},
}
