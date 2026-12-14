package errors

import (
	stderrors "errors"
	"fmt"
)

// DomainError is the only error type that crosses the layers of the runtime.
type DomainError struct {
	definition Definition
	detail     string
	cause      error
}

// New creates an error from a catalog identifier.
func New(identifier Identifier, detail string) *DomainError {
	return &DomainError{definition: resolve(identifier), detail: detail}
}

// Wrap creates an error from a catalog identifier and keeps the original cause.
func Wrap(identifier Identifier, cause error, detail string) *DomainError {
	return &DomainError{definition: resolve(identifier), detail: detail, cause: cause}
}

// From converts any error into a DomainError. Unknown errors become INTERNAL_FAILURE.
func From(err error) *DomainError {
	var domainError *DomainError
	if stderrors.As(err, &domainError) {
		return domainError
	}
	return Wrap(InternalFailure, err, err.Error())
}

// Is reports whether err is a DomainError with the given identifier.
func Is(err error, identifier Identifier) bool {
	var domainError *DomainError
	if !stderrors.As(err, &domainError) {
		return false
	}
	return domainError.definition.Identifier == identifier
}

func resolve(identifier Identifier) Definition {
	definition, found := catalog[identifier]
	if found {
		return definition
	}
	return catalog[InternalFailure]
}

func (e *DomainError) Error() string {
	if e.detail == "" {
		return fmt.Sprintf("%s: %s", e.definition.Identifier, e.definition.Message)
	}
	return fmt.Sprintf("%s: %s (%s)", e.definition.Identifier, e.definition.Message, e.detail)
}

// Unwrap returns the original cause.
func (e *DomainError) Unwrap() error { return e.cause }

// Definition returns the catalog entry of the error.
func (e *DomainError) Definition() Definition { return e.definition }

// Detail returns the context given when the error was created.
func (e *DomainError) Detail() string { return e.detail }
