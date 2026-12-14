package errors

import "net/http"

const (
	QueryUnknown           Identifier = "QUERY_UNKNOWN"
	QueryParameterInvalid  Identifier = "QUERY_PARAMETER_INVALID"
	CollectionUnknown      Identifier = "COLLECTION_UNKNOWN"
	QueryLimitExceeded     Identifier = "QUERY_LIMIT_EXCEEDED"
	QueryExpressionUnsafe  Identifier = "QUERY_EXPRESSION_UNSAFE"
	QueryDefinitionInvalid Identifier = "QUERY_DEFINITION_INVALID"
	QueryScopeUnresolved   Identifier = "QUERY_SCOPE_UNRESOLVED"
	SkillUnknown           Identifier = "SKILL_UNKNOWN"
	SkillSectionUnknown    Identifier = "SKILL_SECTION_UNKNOWN"
	IndexStale             Identifier = "INDEX_STALE"
)

var queryErrors = []Definition{
	{Code: 1400, Identifier: QueryUnknown, Message: "The query is not registered.", Description: "The query registry has no query with the given identifier.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitUsage},
	{Code: 1401, Identifier: QueryParameterInvalid, Message: "A query parameter is missing or invalid.", Description: "A required parameter was not given or its value does not match the declared pattern.", Severity: SeverityLow, Status: http.StatusUnprocessableEntity, ExitCode: ExitUsage},
	{Code: 1402, Identifier: CollectionUnknown, Message: "The collection is not declared.", Description: "No collection with the given identifier exists in the collection registry.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitUsage},
	{Code: 1403, Identifier: QueryLimitExceeded, Message: "The query exceeded its limits.", Description: "The evaluation passed the operation, time or result limit of the query policy.", Severity: SeverityMedium, Status: http.StatusUnprocessableEntity, ExitCode: ExitDataError},
	{Code: 1404, Identifier: QueryExpressionUnsafe, Message: "The expression is not allowed.", Description: "The expression calls a function that reaches outside the collection, reads an undeclared variable or passes the size limit of the query policy. It was refused before running.", Severity: SeverityHigh, Status: http.StatusForbidden, ExitCode: ExitNoPermission},
	{Code: 1405, Identifier: QueryDefinitionInvalid, Message: "The registered query is inconsistent.", Description: "The query declares a scope, a limit, a parameter or a binding that does not agree with the collection registry or with the query policy.", Severity: SeverityHigh, Status: http.StatusInternalServerError, ExitCode: ExitConfiguration},
	{Code: 1406, Identifier: QueryScopeUnresolved, Message: "The collection needs a demand or a task.", Description: "A collection of the demand or task scope was asked without a valid demand or task identifier and no demand is active.", Severity: SeverityLow, Status: http.StatusUnprocessableEntity, ExitCode: ExitUsage},
	{Code: 1407, Identifier: SkillUnknown, Message: "The skill is not registered.", Description: "The skill registry has no skill with the given identifier.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitUsage},
	{Code: 1408, Identifier: SkillSectionUnknown, Message: "The skill has no such section.", Description: "The body of the skill does not hold a section with the given name.", Severity: SeverityLow, Status: http.StatusNotFound, ExitCode: ExitUsage},
	{Code: 1409, Identifier: IndexStale, Message: "The committed index differs from the generated one.", Description: "The index file of the plugin is missing, invalid or no longer matches the sources. Generate it again with the index build command.", Severity: SeverityMedium, Status: http.StatusConflict, ExitCode: ExitDataError},
}
