package responses

import domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"

// ErrorMapper builds the output contract of failures.
type ErrorMapper struct{}

// ToResponse maps any error to the failure contract.
func (ErrorMapper) ToResponse(err error) ErrorEnvelope {
	domainError := domainerrors.From(err)
	definition := domainError.Definition()
	return ErrorEnvelope{Error: ErrorResponse{
		Identifier: string(definition.Identifier),
		Code:       definition.Code,
		Message:    definition.Message,
		Detail:     domainError.Detail(),
		Severity:   string(definition.Severity),
	}}
}
