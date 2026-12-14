package studio

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

const (
	loopbackHost         = "127.0.0.1"
	tokenBytes           = 32
	tokenHeader          = "X-ASDD-Token"
	maximumBodyBytes     = 64 << 10
	maximumFieldBytes    = 4 << 10
	keepAliveInterval    = 20 * time.Second
	defaultPollInterval  = 2 * time.Second
	readHeaderTimeout    = 5 * time.Second
	shutdownTimeout      = 3 * time.Second
	indexDocument        = "index.html"
	developmentDirectory = "mock"
	contentJSON          = "application/json; charset=utf-8"
	contentEvents        = "text/event-stream"
	contentPlain         = "text/plain; charset=utf-8"
	securityPolicy       = "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'"
	jsonFlag             = "--json"
	fetchSiteSameOrigin  = "same-origin"
	fetchSiteNone        = "none"
)

// identifierPattern is what a path value may be: it can never start a flag nor leave a directory.
var identifierPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

var placeholderPattern = regexp.MustCompile(`\{[a-z-]+\}`)

// Executor runs one command of the runtime with JSON output and returns what it printed.
type Executor func(ctx context.Context, arguments []string) (exitCode int, output []byte, errors []byte)

// Options is what the server needs.
type Options struct {
	Port         int
	Assets       fs.FS
	Execute      Executor
	Project      string
	Version      string
	PollInterval time.Duration
}

// Server is the local studio.
type Server struct {
	options  Options
	token    string
	listener net.Listener
	server   *http.Server
}

// NewServer binds the loopback address and prepares the handler. It refuses any other address.
func NewServer(options Options) (*Server, error) {
	secret := make([]byte, tokenBytes)
	if _, err := rand.Read(secret); err != nil {
		return nil, domainerrors.Wrap(domainerrors.StudioUnavailable, err, "the session token cannot be created")
	}
	listener, err := net.Listen("tcp", net.JoinHostPort(loopbackHost, fmt.Sprint(options.Port)))
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.StudioUnavailable, err, "the local address cannot be bound")
	}
	if options.PollInterval <= 0 {
		options.PollInterval = defaultPollInterval
	}
	studio := &Server{options: options, token: hex.EncodeToString(secret), listener: listener}
	studio.server = &http.Server{Handler: studio.Handler(), ReadHeaderTimeout: readHeaderTimeout}
	return studio, nil
}

// Address returns the address the interface opens.
func (s *Server) Address() string { return "http://" + s.listener.Addr().String() + "/" }

// Serve answers requests until the context ends.
func (s *Server) Serve(ctx context.Context) error {
	stopped := make(chan error, 1)
	go func() { stopped <- s.server.Serve(s.listener) }()
	select {
	case err := <-stopped:
		return domainerrors.Wrap(domainerrors.StudioUnavailable, err, "the studio stopped")
	case <-ctx.Done():
	}
	bounded, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	_ = s.server.Shutdown(bounded)
	return nil
}

// Handler returns the request handler: guards first, then the API and the interface.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.alive)
	mux.HandleFunc("GET /readyz", s.alive)
	mux.HandleFunc("GET /api/v1/session", s.session)
	mux.HandleFunc("GET /api/v1/events", s.events)
	for _, current := range routes {
		mux.HandleFunc(current.method+" "+current.pattern, compressed(s.command(current)))
	}
	mux.HandleFunc("/api/", s.unknown)
	mux.Handle("/", s.assets())
	return s.guard(mux)
}

// guard refuses what does not come from this studio and sets the security headers.
func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		header := writer.Header()
		header.Set("Content-Security-Policy", securityPolicy)
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("Referrer-Policy", "no-referrer")
		header.Set("Cross-Origin-Opener-Policy", "same-origin")
		header.Set("Cross-Origin-Resource-Policy", "same-origin")
		if !s.local(request) {
			s.fail(writer, domainerrors.StudioOriginRefused, request.Host)
			return
		}
		if request.Method != http.MethodGet && request.Method != http.MethodHead && !s.authorized(request) {
			s.fail(writer, domainerrors.StudioTokenRequired, request.URL.Path)
			return
		}
		next.ServeHTTP(writer, request)
	})
}

// local reports whether the request names this server as host and comes from its own pages.
// The host check stops a foreign name that resolves to the loopback address.
func (s *Server) local(request *http.Request) bool {
	_, port, err := net.SplitHostPort(s.listener.Addr().String())
	if err != nil {
		return false
	}
	allowed := map[string]bool{net.JoinHostPort(loopbackHost, port): true, net.JoinHostPort("localhost", port): true}
	if !allowed[request.Host] {
		return false
	}
	origin := request.Header.Get("Origin")
	if origin != "" && origin != "http://"+request.Host {
		return false
	}
	site := request.Header.Get("Sec-Fetch-Site")
	return site == "" || site == fetchSiteSameOrigin || site == fetchSiteNone
}

func (s *Server) authorized(request *http.Request) bool {
	return subtle.ConstantTimeCompare([]byte(request.Header.Get(tokenHeader)), []byte(s.token)) == 1
}

func (s *Server) alive(writer http.ResponseWriter, _ *http.Request) {
	writer.Header().Set("Content-Type", contentPlain)
	_, _ = io.WriteString(writer, "ok\n")
}

type sessionResponse struct {
	Token   string `json:"token"`
	Project string `json:"project"`
	Version string `json:"version"`
}

// session hands the token to the pages of this studio. A page of another site cannot read the
// answer, and a request that declares another site is refused before it gets here.
func (s *Server) session(writer http.ResponseWriter, _ *http.Request) {
	body, err := json.Marshal(sessionResponse{Token: s.token, Project: s.options.Project, Version: s.options.Version})
	if err != nil {
		s.fail(writer, domainerrors.StudioUnavailable, "session")
		return
	}
	s.write(writer, http.StatusOK, contentJSON, body)
}

func (s *Server) unknown(writer http.ResponseWriter, request *http.Request) {
	s.fail(writer, domainerrors.StudioRouteUnknown, request.Method+" "+request.URL.Path)
}

// command answers one endpoint with the output of its command.
func (s *Server) command(current route) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		values, err := s.values(current, request)
		if err != nil {
			s.fail(writer, domainerrors.StudioRequestInvalid, err.Error())
			return
		}
		arguments := []string{jsonFlag}
		for _, argument := range current.arguments {
			arguments = append(arguments, substitute(argument, values))
		}
		exitCode, output, errors := s.options.Execute(request.Context(), arguments)
		if exitCode != 0 {
			s.write(writer, statusOf(errors, output), contentJSON, firstFilled(output, errors))
			return
		}
		if current.content == "" {
			s.write(writer, http.StatusOK, contentJSON, output)
			return
		}
		document := struct {
			Content string `json:"content"`
		}{}
		if err := json.Unmarshal(output, &document); err != nil {
			s.fail(writer, domainerrors.StudioUnavailable, current.pattern)
			return
		}
		// A document of the project is data. In its own response it runs nothing, even if it
		// holds markup a browser would execute: the sandbox gives it no origin and no scripts.
		writer.Header().Set("Content-Security-Policy", securityPolicy+"; sandbox")
		s.write(writer, http.StatusOK, current.content, []byte(document.Content))
	}
}

// values collects what the arguments of a route may use. A path value must be an identifier.
// Query values and body fields are bounded and only ever placed after the equals sign of a flag
// or after the end of the flags, so none of them can become a flag.
func (s *Server) values(current route, request *http.Request) (map[string]string, error) {
	values := map[string]string{}
	for _, name := range pathNames(current.pattern) {
		value := request.PathValue(name)
		if !identifierPattern.MatchString(value) {
			return nil, fmt.Errorf("%s is not an identifier", name)
		}
		values[name] = value
	}
	for _, name := range current.query {
		value := request.URL.Query().Get(name)
		if value == "" || len(value) > maximumFieldBytes {
			return nil, fmt.Errorf("%s is missing or too long", name)
		}
		values[name] = value
	}
	if len(current.body) == 0 {
		return values, nil
	}
	fields := map[string]string{}
	decoder := json.NewDecoder(http.MaxBytesReader(nil, request.Body, maximumBodyBytes))
	if err := decoder.Decode(&fields); err != nil {
		return nil, fmt.Errorf("the body is not a JSON object of texts")
	}
	for name := range fields {
		if !slices.Contains(current.body, name) {
			return nil, fmt.Errorf("%s is not a field of this request", name)
		}
	}
	for _, name := range current.body {
		if len(fields[name]) > maximumFieldBytes {
			return nil, fmt.Errorf("%s is too long", name)
		}
		if strings.TrimSpace(fields[name]) == "" && !slices.Contains(current.optional, name) {
			return nil, fmt.Errorf("%s is required", name)
		}
		values[name] = fields[name]
	}
	return values, nil
}

type lifecycleEvents struct {
	Events []json.RawMessage `json:"events"`
}

type lifecycleSequence struct {
	Sequence int64 `json:"sequence"`
}

// events streams the lifecycle events the runtime records from now on.
func (s *Server) events(writer http.ResponseWriter, request *http.Request) {
	flusher, streaming := writer.(http.Flusher)
	if !streaming {
		s.fail(writer, domainerrors.StudioUnavailable, "the connection cannot stream")
		return
	}
	header := writer.Header()
	header.Set("Content-Type", contentEvents)
	header.Set("Cache-Control", "no-store")
	writer.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(writer, ": connected\n\n")
	flusher.Flush()
	cursor := s.poll(request.Context(), writer, -1, false)
	poll := time.NewTicker(s.options.PollInterval)
	defer poll.Stop()
	alive := time.NewTicker(keepAliveInterval)
	defer alive.Stop()
	for {
		select {
		case <-request.Context().Done():
			return
		case <-alive.C:
			_, _ = io.WriteString(writer, ": alive\n\n")
		case <-poll.C:
			cursor = s.poll(request.Context(), writer, cursor, true)
		}
		flusher.Flush()
	}
}

// poll asks the runtime for the events after the cursor, writes them when asked to and returns
// the new cursor. The first call only finds where the stream starts.
func (s *Server) poll(ctx context.Context, writer io.Writer, cursor int64, emit bool) int64 {
	exitCode, output, _ := s.options.Execute(ctx, []string{jsonFlag, "studio", "events", fmt.Sprintf("--after=%d", cursor)})
	recorded := lifecycleEvents{}
	if exitCode != 0 || json.Unmarshal(output, &recorded) != nil {
		return cursor
	}
	if !emit && cursor < 0 {
		cursor = 0
	}
	for _, event := range recorded.Events {
		position := lifecycleSequence{}
		if json.Unmarshal(event, &position) != nil {
			continue
		}
		cursor = max(cursor, position.Sequence)
		if emit {
			_, _ = fmt.Fprintf(writer, "id: %d\nevent: lifecycle\ndata: %s\n\n", position.Sequence, compact(event))
		}
	}
	return cursor
}

// assets serves the interface. A path without an extension is a view of the interface, so it
// gets the entry document. Development files never leave the machine through the server.
func (s *Server) assets() http.Handler {
	files := http.FileServerFS(s.options.Assets)
	served := &delivery{assets: s.options.Assets}
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		name := strings.TrimPrefix(path.Clean(request.URL.Path), "/")
		if name == developmentDirectory || strings.HasPrefix(name, developmentDirectory+"/") {
			s.fail(writer, domainerrors.StudioRouteUnknown, request.URL.Path)
			return
		}
		page, script := served.entry()
		if page != nil && (name == "" || path.Ext(name) == "") {
			page.send(writer, request)
			return
		}
		if script != nil && name == bundleDocument {
			script.send(writer, request)
			return
		}
		if file, found := served.text(name); found {
			file.send(writer, request)
			return
		}
		if name != "" && path.Ext(name) == "" {
			request = request.Clone(request.Context())
			request.URL.Path = "/"
		}
		writer.Header().Set("Cache-Control", "no-cache")
		files.ServeHTTP(writer, request)
	})
}

type failureBody struct {
	Error failureDetail `json:"error"`
}

type failureDetail struct {
	Identifier string `json:"identifier"`
	Code       int    `json:"code"`
	Message    string `json:"message"`
	Detail     string `json:"detail,omitempty"`
	Severity   string `json:"severity"`
}

func (s *Server) fail(writer http.ResponseWriter, identifier domainerrors.Identifier, detail string) {
	definition, _ := domainerrors.Lookup(identifier)
	body, _ := json.Marshal(failureBody{Error: failureDetail{Identifier: string(identifier), Code: definition.Code, Message: definition.Message, Detail: detail, Severity: string(definition.Severity)}})
	s.write(writer, definition.Status, contentJSON, body)
}

func (s *Server) write(writer http.ResponseWriter, status int, content string, body []byte) {
	header := writer.Header()
	header.Set("Content-Type", content)
	header.Set("Cache-Control", "no-store")
	writer.WriteHeader(status)
	_, _ = writer.Write(body)
}

// statusOf reads the identifier of the error a command printed and returns its status in the catalog.
func statusOf(outputs ...[]byte) int {
	for _, output := range outputs {
		failure := failureBody{}
		for _, line := range jsonDocuments(output) {
			if json.Unmarshal(line, &failure) != nil || failure.Error.Identifier == "" {
				continue
			}
			if definition, found := domainerrors.Lookup(domainerrors.Identifier(failure.Error.Identifier)); found {
				return definition.Status
			}
		}
	}
	definition, _ := domainerrors.Lookup(domainerrors.StudioUnavailable)
	return definition.Status
}

// jsonDocuments splits what a command printed into its JSON documents: a command that refuses
// prints its answer and then the error.
func jsonDocuments(output []byte) []json.RawMessage {
	documents := []json.RawMessage{}
	decoder := json.NewDecoder(strings.NewReader(string(output)))
	for {
		document := json.RawMessage{}
		if err := decoder.Decode(&document); err != nil {
			return documents
		}
		documents = append(documents, document)
	}
}

func pathNames(pattern string) []string {
	names := []string{}
	for _, segment := range strings.Split(pattern, "/") {
		if strings.HasPrefix(segment, "{") && strings.HasSuffix(segment, "}") {
			names = append(names, strings.Trim(segment, "{}"))
		}
	}
	return names
}

// substitute replaces every {name} once. A value is never read again, so a value that holds
// braces stays as it was written.
func substitute(argument string, values map[string]string) string {
	return placeholderPattern.ReplaceAllStringFunc(argument, func(placeholder string) string {
		value, known := values[strings.Trim(placeholder, "{}")]
		if !known {
			return placeholder
		}
		return value
	})
}

func firstFilled(candidates ...[]byte) []byte {
	for _, candidate := range candidates {
		if len(strings.TrimSpace(string(candidate))) > 0 {
			return candidate
		}
	}
	return []byte("{}")
}

func compact(document json.RawMessage) string {
	buffer := bytes.Buffer{}
	if err := json.Compact(&buffer, document); err != nil {
		return "{}"
	}
	return buffer.String()
}
