// Package responses holds the output contracts of the runtime and the mappers that build them.
package responses

// Response is an output contract. It serializes to JSON through its fields
// and to plain text through Lines.
type Response interface {
	Lines() []string
}

// ErrorResponse is the output contract of a failure.
type ErrorResponse struct {
	Identifier string `json:"identifier"`
	Code       int    `json:"code"`
	Message    string `json:"message"`
	Detail     string `json:"detail,omitempty"`
	Severity   string `json:"severity"`
}

// ErrorEnvelope wraps a failure so that callers can tell it from a result.
type ErrorEnvelope struct {
	Error ErrorResponse `json:"error"`
}

// Lines renders the failure as text.
func (e ErrorEnvelope) Lines() []string {
	if e.Error.Detail == "" {
		return []string{"error: " + e.Error.Identifier + ": " + e.Error.Message}
	}
	return []string{"error: " + e.Error.Identifier + ": " + e.Error.Message, "  " + e.Error.Detail}
}
