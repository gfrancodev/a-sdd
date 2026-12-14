// Package errors holds the error catalog of the runtime.
//
// Every failure the runtime reports is an entry of this catalog. An entry carries
// a stable identifier, a message that is safe to show, an internal description,
// a severity, the HTTP status used by the Studio API and the process exit code
// used by the command line.
package errors

// Identifier names one catalog entry. It never changes between releases.
type Identifier string

// Severity grades the impact of a failure.
type Severity string

const (
	SeverityNone     Severity = "N"
	SeverityLow      Severity = "L"
	SeverityMedium   Severity = "M"
	SeverityHigh     Severity = "H"
	SeverityCritical Severity = "C"
)

const (
	ExitUsage         = 64
	ExitDataError     = 65
	ExitNoInput       = 66
	ExitUnavailable   = 69
	ExitSoftware      = 70
	ExitCannotCreate  = 73
	ExitInputOutput   = 74
	ExitTemporary     = 75
	ExitNoPermission  = 77
	ExitConfiguration = 78
	ExitBlocked       = 10
)

// Definition is one entry of the catalog.
type Definition struct {
	Code        int
	Identifier  Identifier
	Message     string
	Description string
	Severity    Severity
	Status      int
	ExitCode    int
}

var catalog = index(
	coreErrors,
	xmlErrors,
	resourceErrors,
	validationErrors,
	queryErrors,
	stateErrors,
	governanceErrors,
	hookErrors,
	gateErrors,
	demandErrors,
	taskErrors,
	discoveryErrors,
	workspaceErrors,
	adapterErrors,
	studioErrors,
	mcpErrors,
	guardErrors,
	questionnaireErrors,
	evaluationErrors,
	specificationErrors,
	networkErrors,
	debuggingErrors,
)

func index(groups ...[]Definition) map[Identifier]Definition {
	entries := map[Identifier]Definition{}
	for _, group := range groups {
		for _, definition := range group {
			entries[definition.Identifier] = definition
		}
	}
	return entries
}

// Lookup returns the definition of an identifier and whether it exists.
func Lookup(identifier Identifier) (Definition, bool) {
	definition, found := catalog[identifier]
	return definition, found
}

// Definitions returns every entry of the catalog.
func Definitions() []Definition {
	definitions := make([]Definition, 0, len(catalog))
	for _, definition := range catalog {
		definitions = append(definitions, definition)
	}
	return definitions
}
