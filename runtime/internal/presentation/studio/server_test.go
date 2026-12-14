package studio

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"
)

// recorder is an Executor that answers from a table and keeps every command it was asked to run.
type recorder struct {
	mutex    sync.Mutex
	commands [][]string
	answers  map[string]answer
}

type answer struct {
	exitCode int
	output   string
	errors   string
}

func (r *recorder) execute(_ context.Context, arguments []string) (int, []byte, []byte) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.commands = append(r.commands, append([]string{}, arguments...))
	key := strings.Join(arguments, " ")
	for prefix, reply := range r.answers {
		if strings.HasPrefix(key, prefix) {
			return reply.exitCode, []byte(reply.output), []byte(reply.errors)
		}
	}
	return 0, []byte(`{"ok":true}`), nil
}

func (r *recorder) last() []string {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if len(r.commands) == 0 {
		return nil
	}
	return r.commands[len(r.commands)-1]
}

func (r *recorder) count() int {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return len(r.commands)
}

func newStudio(t *testing.T, answers map[string]answer) (*Server, *recorder) {
	t.Helper()
	executor := &recorder{answers: answers}
	assets := fstest.MapFS{
		"index.html":         {Data: []byte("<!doctype html><title>studio</title>")},
		"core/app.js":        {Data: []byte("export {}")},
		"mock/data/api.json": {Data: []byte(`{"mock":true}`)},
	}
	server, err := NewServer(Options{Assets: assets, Execute: executor.execute, Project: "/project", Version: "test", PollInterval: 20 * time.Millisecond})
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	t.Cleanup(func() { _ = server.listener.Close() })
	return server, executor
}

func (s *Server) host() string {
	return s.listener.Addr().String()
}

func request(server *Server, method string, target string, body string, headers map[string]string) *httptest.ResponseRecorder {
	incoming := httptest.NewRequest(method, target, strings.NewReader(body))
	incoming.Host = server.host()
	for name, value := range headers {
		incoming.Header.Set(name, value)
	}
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, incoming)
	return response
}

func identifierOf(t *testing.T, response *httptest.ResponseRecorder) string {
	t.Helper()
	failure := failureBody{}
	if err := json.Unmarshal(response.Body.Bytes(), &failure); err != nil {
		t.Fatalf("the refusal is not JSON: %q", response.Body.String())
	}
	return failure.Error.Identifier
}

func TestTheStudioBindsOnlyTheLoopback(t *testing.T) {
	server, _ := newStudio(t, nil)
	if !strings.HasPrefix(server.Address(), "http://127.0.0.1:") {
		t.Fatalf("the studio listens on %s", server.Address())
	}
}

func TestTheGuardRefusesForeignRequests(t *testing.T) {
	server, executor := newStudio(t, nil)
	cases := []struct {
		name    string
		host    string
		headers map[string]string
	}{
		{name: "a foreign host name that resolves to the loopback", host: "attacker.example:80"},
		{name: "the right port under another name", host: "evil.example:" + strings.Split(server.host(), ":")[1]},
		{name: "a page of another origin", headers: map[string]string{"Origin": "http://attacker.example"}},
		{name: "a cross site fetch", headers: map[string]string{"Sec-Fetch-Site": "cross-site"}},
		{name: "a same site fetch from another port", headers: map[string]string{"Sec-Fetch-Site": "same-site"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			incoming := httptest.NewRequest(http.MethodGet, "/api/v1/status", nil)
			incoming.Host = server.host()
			if testCase.host != "" {
				incoming.Host = testCase.host
			}
			for name, value := range testCase.headers {
				incoming.Header.Set(name, value)
			}
			response := httptest.NewRecorder()
			server.Handler().ServeHTTP(response, incoming)
			if response.Code != http.StatusForbidden || identifierOf(t, response) != "STUDIO_ORIGIN_REFUSED" {
				t.Fatalf("expected 403 STUDIO_ORIGIN_REFUSED, got %d %s", response.Code, response.Body.String())
			}
		})
	}
	if executor.count() != 0 {
		t.Fatalf("a refused request reached the runtime %d times", executor.count())
	}
}

func TestEveryAnswerCarriesTheSecurityHeaders(t *testing.T) {
	server, _ := newStudio(t, nil)
	for _, target := range []string{"/", "/api/v1/status", "/api/v1/nothing", "/healthz"} {
		response := request(server, http.MethodGet, target, "", nil)
		header := response.Header()
		if !strings.Contains(header.Get("Content-Security-Policy"), "default-src 'self'") || header.Get("X-Content-Type-Options") != "nosniff" || header.Get("Referrer-Policy") != "no-referrer" {
			t.Fatalf("%s lacks a security header: %v", target, header)
		}
	}
}

func TestAWriteNeedsTheSessionToken(t *testing.T) {
	server, executor := newStudio(t, nil)
	target := "/api/v1/governance/questions/GOV-ENG-001/answer"
	body := `{"value":"ready-for-review"}`
	for _, token := range []string{"", "wrong", strings.Repeat("0", 64)} {
		response := request(server, http.MethodPost, target, body, map[string]string{tokenHeader: token})
		if response.Code != http.StatusForbidden || identifierOf(t, response) != "STUDIO_TOKEN_REQUIRED" {
			t.Fatalf("token %q: expected 403 STUDIO_TOKEN_REQUIRED, got %d %s", token, response.Code, response.Body.String())
		}
	}
	if executor.count() != 0 {
		t.Fatal("a write without the token reached the runtime")
	}
	session := request(server, http.MethodGet, "/api/v1/session", "", nil)
	granted := sessionResponse{}
	if err := json.Unmarshal(session.Body.Bytes(), &granted); err != nil || len(granted.Token) != 2*tokenBytes || granted.Project != "/project" {
		t.Fatalf("the session hands the token to the pages: %s", session.Body.String())
	}
	response := request(server, http.MethodPost, target, body, map[string]string{tokenHeader: granted.Token})
	if response.Code != http.StatusOK {
		t.Fatalf("with the token the write runs, got %d %s", response.Code, response.Body.String())
	}
	expected := "--json governance answer --authority=user --rationale= -- GOV-ENG-001 ready-for-review"
	if got := strings.Join(executor.last(), " "); got != expected {
		t.Fatalf("the write runs\n  %s\nexpected\n  %s", got, expected)
	}
}

func TestABodyIsBoundedAndStrict(t *testing.T) {
	server, executor := newStudio(t, nil)
	token := server.token
	target := "/api/v1/demands/DEMAND-001/decisions/DEC-001/resolve"
	cases := []struct {
		name string
		body string
	}{
		{name: "not JSON", body: "option=A"},
		{name: "an unknown field", body: `{"option":"A","authority":"agent"}`},
		{name: "a required field missing", body: `{"rationale":"because"}`},
		{name: "a field too long", body: `{"option":"` + strings.Repeat("A", maximumFieldBytes+1) + `"}`},
		{name: "a body too large", body: `{"option":"A","rationale":"` + strings.Repeat("r", maximumBodyBytes) + `"}`},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			response := request(server, http.MethodPost, target, testCase.body, map[string]string{tokenHeader: token})
			if response.Code != http.StatusBadRequest && response.Code != http.StatusUnprocessableEntity {
				t.Fatalf("expected a refusal of the request, got %d %s", response.Code, response.Body.String())
			}
			if identifierOf(t, response) != "STUDIO_REQUEST_INVALID" {
				t.Fatalf("expected STUDIO_REQUEST_INVALID, got %s", response.Body.String())
			}
		})
	}
	if executor.count() != 0 {
		t.Fatal("an invalid body reached the runtime")
	}
	response := request(server, http.MethodPost, target, `{"option":"--authority=agent","rationale":"{demand}"}`, map[string]string{tokenHeader: token})
	if response.Code != http.StatusOK {
		t.Fatalf("a value that looks like a flag is still a value, got %d", response.Code)
	}
	expected := "--json decision resolve --authority=user --demand=DEMAND-001 --rationale={demand} -- DEC-001 --authority=agent"
	if got := strings.Join(executor.last(), " "); got != expected {
		t.Fatalf("a value can neither become a flag nor be expanded again:\n  %s\nexpected\n  %s", got, expected)
	}
}

func TestAPathValueMustBeAnIdentifier(t *testing.T) {
	server, executor := newStudio(t, nil)
	for _, value := range []string{"--help", "-x", "..", ".hidden", "a%20b", strings.Repeat("a", 129)} {
		response := request(server, http.MethodGet, "/api/v1/demands/"+value+"/tasks", "", nil)
		if response.Code == http.StatusOK {
			t.Fatalf("%q was accepted as a demand", value)
		}
	}
	if executor.count() != 0 {
		t.Fatalf("an invalid identifier reached the runtime: %v", executor.last())
	}
	response := request(server, http.MethodGet, "/api/v1/demands/DEMAND-001/evidence/EV-000001", "", nil)
	if response.Code != http.StatusOK {
		t.Fatalf("a valid identifier is accepted, got %d", response.Code)
	}
	if got := strings.Join(executor.last(), " "); got != "--json evidence show --demand=DEMAND-001 -- EV-000001" {
		t.Fatalf("the evidence route runs %s", got)
	}
}

func TestTheAnswerIsTheOutputOfTheCommand(t *testing.T) {
	server, _ := newStudio(t, map[string]answer{
		"--json status":       {output: `{"project":{"name":"fixture"}}`},
		"--json demand list":  {exitCode: 64, output: `{"error":{"identifier":"PROJECT_NOT_INITIALIZED","code":1000}}`},
		"--json task list":    {exitCode: 66, errors: `{"error":{"identifier":"DEMAND_NOT_FOUND","code":1901}}`},
		"--json gate list":    {exitCode: 1, errors: "panic: not JSON"},
		"--json studio docum": {output: `{"scope":"project","path":"project.xml","content":"<project id=\"fixture\"/>"}`},
	})
	status := request(server, http.MethodGet, "/api/v1/status", "", nil)
	if status.Code != http.StatusOK || status.Body.String() != `{"project":{"name":"fixture"}}` || !strings.HasPrefix(status.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("status: %d %s", status.Code, status.Body.String())
	}
	refused := request(server, http.MethodGet, "/api/v1/demands", "", nil)
	if refused.Code == http.StatusOK || refused.Code >= 500 || identifierOf(t, refused) != "PROJECT_NOT_INITIALIZED" {
		t.Fatalf("a refusal keeps the status of its identifier, got %d %s", refused.Code, refused.Body.String())
	}
	missing := request(server, http.MethodGet, "/api/v1/demands/DEMAND-404/tasks", "", nil)
	if missing.Code != http.StatusNotFound {
		t.Fatalf("an error printed on the error stream keeps its status, got %d %s", missing.Code, missing.Body.String())
	}
	broken := request(server, http.MethodGet, "/api/v1/gates", "", nil)
	if broken.Code < 500 {
		t.Fatalf("an answer that is not JSON is a failure of the studio, got %d", broken.Code)
	}
	document := request(server, http.MethodGet, "/api/v1/documents/content?scope=project&path=project.xml", "", nil)
	if document.Code != http.StatusOK || document.Body.String() != `<project id="fixture"/>` || !strings.HasPrefix(document.Header().Get("Content-Type"), "application/xml") {
		t.Fatalf("a document is served as XML, got %d %q %s", document.Code, document.Body.String(), document.Header().Get("Content-Type"))
	}
	if !strings.HasSuffix(document.Header().Get("Content-Security-Policy"), "; sandbox") {
		t.Fatalf("a document is served in a sandbox, got %q", document.Header().Get("Content-Security-Policy"))
	}
	incomplete := request(server, http.MethodGet, "/api/v1/documents/content?scope=project", "", nil)
	if incomplete.Code == http.StatusOK {
		t.Fatal("a document needs its path")
	}
}

func TestUnknownRoutesAndTheInterface(t *testing.T) {
	server, executor := newStudio(t, nil)
	unknown := request(server, http.MethodGet, "/api/v1/shell?command=id", "", nil)
	if unknown.Code != http.StatusNotFound || identifierOf(t, unknown) != "STUDIO_ROUTE_UNKNOWN" {
		t.Fatalf("an unknown endpoint is refused, got %d %s", unknown.Code, unknown.Body.String())
	}
	if executor.count() != 0 {
		t.Fatal("an unknown endpoint reached the runtime")
	}
	for _, target := range []string{"/mock/data/api.json", "/mock/", "/mock", "/core/../mock/data/api.json"} {
		response := request(server, http.MethodGet, target, "", nil)
		if response.Code == http.StatusOK && strings.Contains(response.Body.String(), "mock") {
			t.Fatalf("%s served a development file", target)
		}
	}
	view := request(server, http.MethodGet, "/demands/DEMAND-001", "", nil)
	if view.Code != http.StatusOK || !strings.Contains(view.Body.String(), "<title>studio</title>") {
		t.Fatalf("a view of the interface gets the entry document, got %d %q", view.Code, view.Body.String())
	}
	script := request(server, http.MethodGet, "/core/app.js", "", nil)
	if script.Code != http.StatusOK || script.Body.String() != "export {}" {
		t.Fatalf("an asset is served as it is, got %d %q", script.Code, script.Body.String())
	}
}

func TestTheEventStreamSendsOnlyNewEvents(t *testing.T) {
	server, executor := newStudio(t, nil)
	executor.answers = map[string]answer{
		"--json studio events --after=-1": {output: `{"events":[{"sequence":7,"event":"demand.created"}]}`},
		"--json studio events --after=7":  {output: `{"events":[{"sequence":8,"event":"task.started","subject":"TASK-001"}]}`},
		"--json studio events --after=8":  {output: `{"events":[]}`},
	}
	running := httptest.NewUnstartedServer(server.Handler())
	running.Listener = server.listener
	running.Start()
	defer running.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	incoming, _ := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+server.host()+"/api/v1/events", nil)
	response, err := http.DefaultClient.Do(incoming)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer response.Body.Close()
	if !strings.HasPrefix(response.Header.Get("Content-Type"), contentEvents) {
		t.Fatalf("the stream is %s", response.Header.Get("Content-Type"))
	}
	reader := bufio.NewReader(response.Body)
	lines := []string{}
	for !strings.Contains(strings.Join(lines, "\n"), "data:") {
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatalf("read: %v (got %q)", err, lines)
		}
		lines = append(lines, strings.TrimSpace(line))
	}
	stream := strings.Join(lines, "\n")
	if strings.Contains(stream, `"sequence":7`) {
		t.Fatalf("an event recorded before the connection was sent: %s", stream)
	}
	if !strings.Contains(stream, "id: 8") || !strings.Contains(stream, "event: lifecycle") || !strings.Contains(stream, `data: {"sequence":8,"event":"task.started","subject":"TASK-001"}`) {
		t.Fatalf("the new event is sent once with its sequence: %s", stream)
	}
}
