// Package studio serves the local interface of A-SDD and its API. The API is the command line:
// every endpoint runs one command of the runtime and returns what it prints as JSON, so the
// interface and the terminal can never disagree.
package studio

import "net/http"

// route maps one endpoint to the command that answers it. The text {name} in an argument is
// replaced by the path value, the query value or the body field of that name.
type route struct {
	method    string
	pattern   string
	arguments []string
	query     []string
	body      []string
	optional  []string
	content   string
}

const contentXML = "application/xml; charset=utf-8"

// routes is the whole API. Nothing else reaches the runtime.
var routes = []route{
	{method: http.MethodGet, pattern: "/api/v1/status", arguments: []string{"status"}},
	{method: http.MethodGet, pattern: "/api/v1/demands", arguments: []string{"demand", "list"}},
	{method: http.MethodGet, pattern: "/api/v1/demands/{demand}", arguments: []string{"demand", "next", "--demand={demand}"}},
	{method: http.MethodGet, pattern: "/api/v1/demands/{demand}/tasks", arguments: []string{"task", "list", "--demand={demand}"}},
	{method: http.MethodGet, pattern: "/api/v1/demands/{demand}/evidence", arguments: []string{"evidence", "list", "--demand={demand}"}},
	{method: http.MethodGet, pattern: "/api/v1/demands/{demand}/evidence/{evidence}", arguments: []string{"evidence", "show", "--demand={demand}", "--", "{evidence}"}},
	{method: http.MethodGet, pattern: "/api/v1/demands/{demand}/metrics", arguments: []string{"metrics", "show", "--demand={demand}"}},
	{method: http.MethodGet, pattern: "/api/v1/metrics", arguments: []string{"metrics", "show", "--all"}},
	{method: http.MethodGet, pattern: "/api/v1/governance", arguments: []string{"governance", "show"}},
	{method: http.MethodGet, pattern: "/api/v1/hooks", arguments: []string{"hook", "list"}},
	{method: http.MethodGet, pattern: "/api/v1/gates", arguments: []string{"gate", "list"}},
	{method: http.MethodGet, pattern: "/api/v1/capabilities", arguments: []string{"capability", "list"}},
	{method: http.MethodGet, pattern: "/api/v1/evaluations", arguments: []string{"eval", "list"}},
	{method: http.MethodGet, pattern: "/api/v1/documents", arguments: []string{"studio", "documents", "--scope={scope}"}, query: []string{"scope"}},
	{method: http.MethodGet, pattern: "/api/v1/documents/content", arguments: []string{"studio", "document", "--scope={scope}", "--path={path}"}, query: []string{"scope", "path"}, content: contentXML},
	{method: http.MethodGet, pattern: "/api/v1/glossary", arguments: []string{"studio", "glossary"}},
	{method: http.MethodGet, pattern: "/api/v1/renderers", arguments: []string{"studio", "renderers"}},
	{method: http.MethodGet, pattern: "/api/v1/demands/{demand}/decisions", arguments: []string{"decision", "list", "--demand={demand}"}},
	{method: http.MethodGet, pattern: "/api/v1/demands/{demand}/trace", arguments: []string{"trace", "show", "--demand={demand}"}},
	{method: http.MethodGet, pattern: "/api/v1/demands/{demand}/checkpoint", arguments: []string{"checkpoint", "restore", "--demand={demand}"}},
	{method: http.MethodGet, pattern: "/api/v1/governance/questions", arguments: []string{"governance", "questions", "--all"}},
	{method: http.MethodGet, pattern: "/api/v1/skills", arguments: []string{"skill", "list"}},
	{method: http.MethodGet, pattern: "/api/v1/agents", arguments: []string{"agent", "list"}},
	{method: http.MethodGet, pattern: "/api/v1/mcp/servers", arguments: []string{"mcp", "servers"}},
	{method: http.MethodGet, pattern: "/api/v1/mcp/tools", arguments: []string{"mcp", "tools"}},
	{method: http.MethodGet, pattern: "/api/v1/environment", arguments: []string{"doctor"}},
	{method: http.MethodGet, pattern: "/api/v1/workspace", arguments: []string{"workspace", "status"}},
	{method: http.MethodGet, pattern: "/api/v1/audit", arguments: []string{"audit"}},
	{method: http.MethodGet, pattern: "/api/v1/network/captures", arguments: []string{"har", "list"}},
	{method: http.MethodGet, pattern: "/api/v1/network/captures/{capture}", arguments: []string{"har", "summary", "--", "{capture}"}},
	{method: http.MethodGet, pattern: "/api/v1/network/captures/{capture}/requests", arguments: []string{"har", "query", "--limit=500", "--", "{capture}"}},
	{method: http.MethodGet, pattern: "/api/v1/network/captures/{capture}/requests/{request}", arguments: []string{"har", "request", "--", "{capture}", "{request}"}},
	{method: http.MethodGet, pattern: "/api/v1/network/captures/{capture}/waterfall", arguments: []string{"har", "waterfall", "--", "{capture}"}},
	{method: http.MethodGet, pattern: "/api/v1/network/compare", arguments: []string{"har", "compare", "--", "{before}", "{after}"}, query: []string{"before", "after"}},
	{method: http.MethodGet, pattern: "/api/v1/debug/strategies", arguments: []string{"debug", "strategy"}},
	{method: http.MethodGet, pattern: "/api/v1/demands/{demand}/debug", arguments: []string{"debug", "list", "--demand={demand}"}},
	{method: http.MethodGet, pattern: "/api/v1/demands/{demand}/debug/{session}", arguments: []string{"debug", "show", "--demand={demand}", "--", "{session}"}},
	// The person who uses the studio is the owner at the keyboard: what they record carries the
	// authority of the user, exactly as when they type it in the terminal.
	{method: http.MethodPost, pattern: "/api/v1/governance/questions/{question}/answer", arguments: []string{"governance", "answer", "--authority=user", "--rationale={rationale}", "--", "{question}", "{value}"}, body: []string{"value", "rationale"}, optional: []string{"rationale"}},
	{method: http.MethodPost, pattern: "/api/v1/governance/questions/{question}/delegate", arguments: []string{"governance", "delegate", "--authority=user", "--rationale={rationale}", "--", "{question}"}, body: []string{"rationale"}, optional: []string{"rationale"}},
	{method: http.MethodPost, pattern: "/api/v1/demands/{demand}/decisions/{decision}/resolve", arguments: []string{"decision", "resolve", "--authority=user", "--demand={demand}", "--rationale={rationale}", "--", "{decision}", "{option}"}, body: []string{"option", "rationale"}, optional: []string{"rationale"}},
}

// Commands returns the command line of every endpoint, so a test can prove that each one names
// a command and flags the runtime really has.
func Commands() [][]string {
	commands := make([][]string, 0, len(routes))
	for _, current := range routes {
		commands = append(commands, append([]string(nil), current.arguments...))
	}
	return commands
}
