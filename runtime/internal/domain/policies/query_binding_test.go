package policies

import (
	"strings"
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

func TestQueryParameterBinderBind(t *testing.T) {
	status := entities.QueryParameter{Name: "status", Type: entities.QueryParameterIdentifier, Required: true, Pattern: "pending|ready"}
	task := entities.QueryParameter{Name: "task", Type: entities.QueryParameterRecord, Required: true}
	term := entities.QueryParameter{Name: "term", Type: entities.QueryParameterName, Required: true}
	depth := entities.QueryParameter{Name: "depth", Type: entities.QueryParameterInteger, HasDefault: true, Default: "2"}
	strict := entities.QueryParameter{Name: "strict", Type: entities.QueryParameterBoolean}
	text := entities.QueryParameter{Name: "text", Type: entities.QueryParameterString}
	cases := []struct {
		name       string
		parameters []entities.QueryParameter
		supplied   map[string]string
		bound      map[string]string
		failure    domainerrors.Identifier
	}{
		{name: "valid identifier", parameters: []entities.QueryParameter{status}, supplied: map[string]string{"status": "ready"}, bound: map[string]string{"status": "ready"}},
		{name: "missing required", parameters: []entities.QueryParameter{status}, supplied: map[string]string{}, failure: domainerrors.QueryParameterInvalid},
		{name: "outside the pattern", parameters: []entities.QueryParameter{status}, supplied: map[string]string{"status": "done"}, failure: domainerrors.QueryParameterInvalid},
		{name: "pattern is anchored", parameters: []entities.QueryParameter{status}, supplied: map[string]string{"status": "ready-or-not"}, failure: domainerrors.QueryParameterInvalid},
		{name: "undeclared parameter", parameters: []entities.QueryParameter{status}, supplied: map[string]string{"status": "ready", "other": "x"}, failure: domainerrors.QueryParameterInvalid},
		{name: "quote breaks out of nothing", parameters: []entities.QueryParameter{status}, supplied: map[string]string{"status": "x'] | //secret | //task[@id='"}, failure: domainerrors.QueryParameterInvalid},
		{name: "record", parameters: []entities.QueryParameter{task}, supplied: map[string]string{"task": "TASK-001"}, bound: map[string]string{"task": "TASK-001"}},
		{name: "record refuses a path", parameters: []entities.QueryParameter{task}, supplied: map[string]string{"task": "../../etc"}, failure: domainerrors.QueryParameterInvalid},
		{name: "record refuses lower case", parameters: []entities.QueryParameter{task}, supplied: map[string]string{"task": "task-001"}, failure: domainerrors.QueryParameterInvalid},
		{name: "name", parameters: []entities.QueryParameter{term}, supplied: map[string]string{"term": "query-registry"}, bound: map[string]string{"term": "query-registry"}},
		{name: "name refuses a space", parameters: []entities.QueryParameter{term}, supplied: map[string]string{"term": "a b"}, failure: domainerrors.QueryParameterInvalid},
		{name: "default applies", parameters: []entities.QueryParameter{depth}, supplied: map[string]string{}, bound: map[string]string{"depth": "2"}},
		{name: "integer refuses text", parameters: []entities.QueryParameter{depth}, supplied: map[string]string{"depth": "two"}, failure: domainerrors.QueryParameterInvalid},
		{name: "optional without default binds empty", parameters: []entities.QueryParameter{strict}, supplied: map[string]string{}, bound: map[string]string{"strict": ""}},
		{name: "boolean refuses other words", parameters: []entities.QueryParameter{strict}, supplied: map[string]string{"strict": "yes"}, failure: domainerrors.QueryParameterInvalid},
		{name: "string keeps quotes as data", parameters: []entities.QueryParameter{text}, supplied: map[string]string{"text": `it's "quoted"`}, bound: map[string]string{"text": `it's "quoted"`}},
		{name: "string refuses control characters", parameters: []entities.QueryParameter{text}, supplied: map[string]string{"text": "a\x00b"}, failure: domainerrors.QueryParameterInvalid},
		{name: "string refuses a long value", parameters: []entities.QueryParameter{text}, supplied: map[string]string{"text": strings.Repeat("a", 257)}, failure: domainerrors.QueryParameterInvalid},
		{name: "unknown type is a definition error", parameters: []entities.QueryParameter{{Name: "x", Type: "xml", Required: true}}, supplied: map[string]string{"x": "1"}, failure: domainerrors.QueryDefinitionInvalid},
		{name: "broken pattern is a definition error", parameters: []entities.QueryParameter{{Name: "x", Type: entities.QueryParameterString, Required: true, Pattern: "("}}, supplied: map[string]string{"x": "1"}, failure: domainerrors.QueryDefinitionInvalid},
	}
	for _, current := range cases {
		t.Run(current.name, func(t *testing.T) {
			bound, err := QueryParameterBinder{}.Bind(current.parameters, current.supplied, DefaultQueryLimits())
			if current.failure != "" {
				if !domainerrors.Is(err, current.failure) {
					t.Fatalf("expected %s, got %v", current.failure, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(bound) != len(current.bound) {
				t.Fatalf("expected %v, got %v", current.bound, bound)
			}
			for name, value := range current.bound {
				if bound[name] != value {
					t.Fatalf("parameter %s: expected %q, got %q", name, value, bound[name])
				}
			}
		})
	}
}

func TestQueryParameterBinderBindFree(t *testing.T) {
	limits := DefaultQueryLimits()
	bound, err := QueryParameterBinder{}.BindFree(map[string]string{"task-id": "TASK-001", "text": "a'b"}, limits)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if bound["task-id"] != "TASK-001" || bound["text"] != "a'b" {
		t.Fatalf("values must be kept as given, got %v", bound)
	}
	if _, err := (QueryParameterBinder{}).BindFree(map[string]string{"a b": "1"}, limits); !domainerrors.Is(err, domainerrors.QueryParameterInvalid) {
		t.Fatalf("a name that is not a variable name must be refused, got %v", err)
	}
	many := map[string]string{}
	for index := 0; index <= limits.ParameterCount; index++ {
		many["p"+strings.Repeat("x", index)] = "1"
	}
	if _, err := (QueryParameterBinder{}).BindFree(many, limits); !domainerrors.Is(err, domainerrors.QueryParameterInvalid) {
		t.Fatalf("too many parameters must be refused, got %v", err)
	}
}

func TestQueryParameterBinderRecord(t *testing.T) {
	binder := QueryParameterBinder{}
	for value, expected := range map[string]bool{"DEMAND-001": true, "TASK-12": true, "": false, "../x": false, "demand-1": false, "A/B": false} {
		if binder.Record(value) != expected {
			t.Errorf("Record(%q) should be %v", value, expected)
		}
	}
}
