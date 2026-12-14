package responses

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	queryFooterPrefix   = "-- "
	queryAdHocName      = "expression"
	queryOptionalMarker = "?"
)

// QueryParameterResponse is one parameter of a registered query.
type QueryParameterResponse struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Required    bool   `json:"required"`
	Default     string `json:"default,omitempty"`
	Pattern     string `json:"pattern,omitempty"`
	Description string `json:"description,omitempty"`
}

// QueryDefinitionResponse is one registered query.
type QueryDefinitionResponse struct {
	ID          string                   `json:"id"`
	Collection  string                   `json:"collection"`
	Scope       string                   `json:"scope"`
	Description string                   `json:"description"`
	Tags        []string                 `json:"tags"`
	Limit       int                      `json:"limit"`
	Parameters  []QueryParameterResponse `json:"parameters"`
	Binds       []string                 `json:"binds,omitempty"`
	Expression  string                   `json:"expression"`
}

// QueryListResponse is the output contract of the query listing.
type QueryListResponse struct {
	Tag     string                    `json:"tag,omitempty"`
	Count   int                       `json:"count"`
	Queries []QueryDefinitionResponse `json:"queries"`
}

// Lines renders one line per query: identifier with its parameters, collection and purpose.
func (r QueryListResponse) Lines() []string {
	lines := make([]string, 0, len(r.Queries)+1)
	for _, query := range r.Queries {
		names := make([]string, 0, len(query.Parameters))
		for _, parameter := range query.Parameters {
			names = append(names, parameter.Name+map[bool]string{true: "", false: queryOptionalMarker}[parameter.Required])
		}
		lines = append(lines, fmt.Sprintf("%s(%s)  %s  %s", query.ID, strings.Join(names, ", "), query.Collection, query.Description))
	}
	return append(lines, fmt.Sprintf("%s%d registered; run one with asdd query run ID --param name=value", queryFooterPrefix, r.Count))
}

// QueryListMapper builds the output contract of the query listing.
type QueryListMapper struct{}

// ToResponse maps the registered queries to their output contract.
func (QueryListMapper) ToResponse(tag string, queries []entities.QueryDefinition) QueryListResponse {
	response := QueryListResponse{Tag: tag, Count: len(queries), Queries: make([]QueryDefinitionResponse, 0, len(queries))}
	for _, query := range queries {
		parameters := make([]QueryParameterResponse, 0, len(query.Parameters))
		for _, parameter := range query.Parameters {
			parameters = append(parameters, QueryParameterResponse{Name: parameter.Name, Type: string(parameter.Type), Required: parameter.Required, Default: parameter.Default, Pattern: parameter.Pattern, Description: parameter.Description})
		}
		binds := make([]string, 0, len(query.Bindings))
		for _, binding := range query.Bindings {
			binds = append(binds, binding.Collection)
		}
		response.Queries = append(response.Queries, QueryDefinitionResponse{ID: query.ID, Collection: query.Collection, Scope: string(query.Scope), Description: query.Description, Tags: query.Tags, Limit: query.Limit, Parameters: parameters, Binds: binds, Expression: query.Expression})
	}
	return response
}

// QueryItemResponse is one matched fragment: where it lives, what it is and its content.
type QueryItemResponse struct {
	Path      string `json:"path"`
	Line      int    `json:"line,omitempty"`
	Location  string `json:"location"`
	Kind      string `json:"kind"`
	Name      string `json:"name,omitempty"`
	Value     string `json:"value"`
	Truncated bool   `json:"truncated,omitempty"`
}

// QueryResultResponse is the output contract of a query run.
type QueryResultResponse struct {
	Query      string              `json:"query,omitempty"`
	Collection string              `json:"collection"`
	Scope      string              `json:"scope"`
	Demand     string              `json:"demand,omitempty"`
	Task       string              `json:"task,omitempty"`
	Documents  int                 `json:"documents"`
	Count      int                 `json:"count"`
	Bytes      int                 `json:"bytes"`
	Limit      int                 `json:"limit"`
	Truncated  bool                `json:"truncated"`
	Truncation string              `json:"truncation,omitempty"`
	Items      []QueryItemResponse `json:"items"`
}

// Lines renders the matched fragments as they are, then one footer line that says what was
// read, and one more when the result was cut.
func (r QueryResultResponse) Lines() []string {
	lines := queryFragmentLines(r.Items)
	lines = append(lines, queryFooterPrefix+queryFooter(r))
	if r.Documents == 0 {
		lines = append(lines, queryFooterPrefix+"no document: collection "+r.Collection+" has no file in this scope")
	}
	if r.Truncated {
		lines = append(lines, queryFooterPrefix+"truncated: "+r.Truncation+"; narrow the expression or pass --limit")
	}
	return lines
}

// queryFragmentLines prints each fragment. A location line comes before a fragment only
// when the fragments come from more than one document.
func queryFragmentLines(items []QueryItemResponse) []string {
	paths := map[string]bool{}
	for _, item := range items {
		paths[item.Path] = true
	}
	lines := make([]string, 0, len(items))
	for _, item := range items {
		if len(paths) > 1 {
			lines = append(lines, queryFooterPrefix+item.Location)
		}
		lines = append(lines, item.Value)
	}
	return lines
}

func queryFooter(r QueryResultResponse) string {
	name := queryAdHocName
	if r.Query != "" {
		name = r.Query
	}
	parts := []string{fmt.Sprintf("%s: %s, %d bytes, collection %s", name, queryCount(r.Count, "item"), r.Bytes, r.Collection)}
	if r.Demand != "" {
		parts = append(parts, "demand "+r.Demand)
	}
	if r.Task != "" {
		parts = append(parts, "task "+r.Task)
	}
	return strings.Join(append(parts, queryCount(r.Documents, "document")), ", ")
}

// queryCount renders a number with its noun, plural unless the number is one.
func queryCount(count int, noun string) string {
	if count == 1 {
		return "1 " + noun
	}
	return strconv.Itoa(count) + " " + noun + "s"
}

// QueryResultMapper builds the output contract of a query run.
type QueryResultMapper struct{}

// ToResponse maps a bounded result to its output contract.
func (QueryResultMapper) ToResponse(result entities.QueryResult) QueryResultResponse {
	items := make([]QueryItemResponse, 0, len(result.Items))
	for _, item := range result.Items {
		items = append(items, QueryItemResponse{Path: item.Path, Line: item.Line, Location: queryLocation(item.Path, item.Line), Kind: item.Kind, Name: item.Name, Value: item.Value, Truncated: item.Truncated})
	}
	return QueryResultResponse{
		Query:      result.Query,
		Collection: result.Collection,
		Scope:      string(result.Scope),
		Demand:     result.Demand,
		Task:       result.Task,
		Documents:  result.Documents,
		Count:      len(result.Items),
		Bytes:      result.Bytes,
		Limit:      result.Limit,
		Truncated:  result.Truncated,
		Truncation: result.Truncation,
		Items:      items,
	}
}

// queryLocation names a place in a document as path:line, or the path when no line is known.
func queryLocation(path string, line int) string {
	if line <= 0 {
		return path
	}
	return path + ":" + strconv.Itoa(line)
}
