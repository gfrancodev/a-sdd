package policies

import (
	"regexp"
	"sort"
	"strconv"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

var queryParameterShapes = map[entities.QueryParameterType]*regexp.Regexp{
	entities.QueryParameterString:     regexp.MustCompile(`^[^\x00-\x1f\x7f]*$`),
	entities.QueryParameterIdentifier: regexp.MustCompile(`^[a-z][a-z0-9]*([.\-][a-z0-9]+)*$`),
	entities.QueryParameterRecord:     regexp.MustCompile(`^[A-Z][A-Z0-9]*(-[A-Z0-9]+)*$`),
	entities.QueryParameterName:       regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9._\-]*$`),
	entities.QueryParameterInteger:    regexp.MustCompile(`^-?[0-9]{1,9}$`),
	entities.QueryParameterBoolean:    regexp.MustCompile(`^(true|false)$`),
}

var queryVariableName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9._\-]*$`)

// QueryParameterBinder turns the values a caller supplies into the variables of an expression.
// A value is validated against the declared type and pattern and is then bound as a variable.
// It is never written into the expression text.
type QueryParameterBinder struct{}

// Bind validates the supplied values against the declared parameters and returns one value
// per declared parameter.
func (b QueryParameterBinder) Bind(parameters []entities.QueryParameter, supplied map[string]string, limits QueryLimits) (map[string]string, error) {
	if err := b.rejectUndeclared(parameters, supplied); err != nil {
		return nil, err
	}
	bound := map[string]string{}
	for _, parameter := range parameters {
		value, given := supplied[parameter.Name]
		if !given && parameter.Required {
			return nil, domainerrors.New(domainerrors.QueryParameterInvalid, "parameter "+parameter.Name+" is required")
		}
		if !given && !parameter.HasDefault {
			bound[parameter.Name] = ""
			continue
		}
		if !given {
			value = parameter.Default
		}
		if err := b.validate(parameter, value, limits); err != nil {
			return nil, err
		}
		bound[parameter.Name] = value
	}
	return bound, nil
}

// BindFree validates the values of an expression that has no registered parameters: every
// value is a string bound to the variable of its name.
func (b QueryParameterBinder) BindFree(supplied map[string]string, limits QueryLimits) (map[string]string, error) {
	if len(supplied) > limits.ParameterCount {
		return nil, domainerrors.New(domainerrors.QueryParameterInvalid, "at most "+strconv.Itoa(limits.ParameterCount)+" parameters are accepted")
	}
	bound := map[string]string{}
	for _, name := range querySortedNames(supplied) {
		if !queryVariableName.MatchString(name) {
			return nil, domainerrors.New(domainerrors.QueryParameterInvalid, "parameter name "+strconv.Quote(name)+" is not a variable name")
		}
		parameter := entities.QueryParameter{Name: name, Type: entities.QueryParameterString}
		if err := b.validate(parameter, supplied[name], limits); err != nil {
			return nil, err
		}
		bound[name] = supplied[name]
	}
	return bound, nil
}

// Record reports whether a value has the shape of a record identifier such as DEMAND-001.
func (QueryParameterBinder) Record(value string) bool {
	return queryParameterShapes[entities.QueryParameterRecord].MatchString(value)
}

func (QueryParameterBinder) rejectUndeclared(parameters []entities.QueryParameter, supplied map[string]string) error {
	declared := map[string]bool{}
	for _, parameter := range parameters {
		declared[parameter.Name] = true
	}
	for _, name := range querySortedNames(supplied) {
		if !declared[name] {
			return domainerrors.New(domainerrors.QueryParameterInvalid, "parameter "+strconv.Quote(name)+" is not declared by the query")
		}
	}
	return nil
}

func (QueryParameterBinder) validate(parameter entities.QueryParameter, value string, limits QueryLimits) error {
	if len(value) > limits.ParameterLength {
		return domainerrors.New(domainerrors.QueryParameterInvalid, "parameter "+parameter.Name+" is longer than "+strconv.Itoa(limits.ParameterLength)+" bytes")
	}
	shape, known := queryParameterShapes[parameter.Type]
	if !known {
		return domainerrors.New(domainerrors.QueryDefinitionInvalid, "parameter "+parameter.Name+" declares the unknown type "+strconv.Quote(string(parameter.Type)))
	}
	if !shape.MatchString(value) {
		return domainerrors.New(domainerrors.QueryParameterInvalid, "parameter "+parameter.Name+" must be of type "+string(parameter.Type))
	}
	if parameter.Pattern == "" {
		return nil
	}
	pattern, err := regexp.Compile("^(?:" + parameter.Pattern + ")$")
	if err != nil {
		return domainerrors.Wrap(domainerrors.QueryDefinitionInvalid, err, "parameter "+parameter.Name+" declares a pattern that does not compile")
	}
	if !pattern.MatchString(value) {
		return domainerrors.New(domainerrors.QueryParameterInvalid, "parameter "+parameter.Name+" must match "+parameter.Pattern)
	}
	return nil
}

func querySortedNames(values map[string]string) []string {
	names := make([]string, 0, len(values))
	for name := range values {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
