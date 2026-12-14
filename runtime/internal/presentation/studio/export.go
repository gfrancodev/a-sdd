package studio

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path"
	"regexp"
	"strings"

	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

const (
	exportEntry       = "core/app.js"
	exportDarkStyle   = "styles/themes/dark.css"
	exportIcon        = "assets/icons/mark.svg"
	exportFonts       = "assets/fonts/"
	exportCharset     = "<meta charset=\"utf-8\">\n"
	exportTitle       = "<title>A-SDD Studio report</title>"
	exportPolicyTail  = "font-src data:; img-src data:; base-uri 'none'; form-action 'none'"
	exportModuleState = "visiting"
	exportModuleDone  = "done"
)

// exportStyles are the style sheets of the interface in the order the page loads them.
var exportStyles = []string{
	"styles/tokens.css", "styles/reset.css", "styles/themes/light.css", exportDarkStyle,
	"styles/layout.css", "styles/components.css", "styles/utilities.css",
}

// exportReadings are the endpoints of the project that the report keeps as they answer.
var exportReadings = []string{
	"/api/v1/status", "/api/v1/metrics", "/api/v1/governance", "/api/v1/governance/questions", "/api/v1/hooks",
	"/api/v1/gates", "/api/v1/capabilities", "/api/v1/skills", "/api/v1/agents", "/api/v1/workspace",
	"/api/v1/environment", "/api/v1/glossary", "/api/v1/renderers", "/api/v1/audit", "/api/v1/evaluations",
}

// exportDemandReadings are the endpoints read for each demand, after its own path.
var exportDemandReadings = []string{"", "/tasks", "/metrics", "/decisions", "/trace", "/checkpoint"}

// exportSkipped are the statuses of an endpoint the runtime does not offer: the report leaves it
// out, and the interface shows it as missing, as it does with an older runtime.
var exportSkipped = map[int]bool{http.StatusNotFound: true, http.StatusMethodNotAllowed: true, http.StatusNotImplemented: true}

var (
	importNamed       = regexp.MustCompile(`(?m)^import\s*\{([^}]*)\}\s*from\s*'([^']+)';\s*$`)
	importAll         = regexp.MustCompile(`(?m)^import\s+\*\s+as\s+(\w+)\s+from\s*'([^']+)';\s*$`)
	importBare        = regexp.MustCompile(`(?m)^import\s+'([^']+)';\s*$`)
	exportDeclaration = regexp.MustCompile(`(?m)^export\s+((?:async\s+)?function\*?|const|let|class)\s+([A-Za-z0-9_$]+)`)
	exportList        = regexp.MustCompile(`(?m)^export\s*\{([^}]*)\};?\s*$`)
	moduleLeftover    = regexp.MustCompile(`(?m)^\s*(import|export)\b`)
	aliasSeparator    = regexp.MustCompile(`\s+as\s+`)
	fontReference     = regexp.MustCompile(`url\("\.\./assets/fonts/([^"]+)"\)`)
	headLinks         = regexp.MustCompile(`\s*<link rel="(stylesheet|preload|modulepreload|manifest)"[^>]*>`)
	moduleScripts     = regexp.MustCompile(`\s*<script type="module"[^>]*></script>`)
	preloadComment    = regexp.MustCompile(`\s*<!-- Every module of the static graph[^>]*-->`)
)

// Report is the self contained page and how many endpoints its snapshot holds.
type Report struct {
	Page      []byte
	Endpoints int
}

// Exporter writes the studio as one HTML file: the modules joined into one script, the styles
// and fonts inlined, and a snapshot of the API that the interface reads instead of the server.
// The snapshot is taken through the handler of a studio that never listens, so the report holds
// exactly what the API answers, after the same guards.
type Exporter struct {
	server *Server
	assets fs.FS
}

// NewExporter prepares a studio whose handler is called in process. It reserves a loopback
// address only to name the host of its requests; nothing is served on it.
func NewExporter(options Options) (*Exporter, error) {
	options.Port = 0
	server, err := NewServer(options)
	if err != nil {
		return nil, err
	}
	return &Exporter{server: server, assets: options.Assets}, nil
}

// Close releases the reserved address.
func (e *Exporter) Close() error {
	return e.server.listener.Close()
}

// Export takes the snapshot, joins the interface and writes the page. A demand keeps only that
// demand in the snapshot; empty, every demand is kept.
func (e *Exporter) Export(ctx context.Context, demand string) (Report, error) {
	snapshot, err := e.collect(ctx, demand)
	if err != nil {
		return Report{}, err
	}
	script, err := e.bundle()
	if err != nil {
		return Report{}, err
	}
	light, dark, err := e.styles()
	if err != nil {
		return Report{}, err
	}
	return e.assemble(snapshot, script, light, dark)
}

type exportListing struct {
	Demands   []exportIdentified `json:"demands"`
	Evidence  []exportIdentified `json:"evidence"`
	Documents []exportDocument   `json:"documents"`
}

type exportIdentified struct {
	ID string `json:"id"`
}

type exportDocument struct {
	Path string `json:"path"`
}

func (e *Exporter) collect(ctx context.Context, demand string) (map[string]json.RawMessage, error) {
	snapshot := map[string]json.RawMessage{}
	for _, reading := range exportReadings {
		e.keep(ctx, snapshot, reading)
	}
	demands := e.keep(ctx, snapshot, "/api/v1/demands").Demands
	chosen := 0
	for _, current := range demands {
		if demand != "" && current.ID != demand {
			continue
		}
		chosen++
		e.keepDemand(ctx, snapshot, current.ID)
	}
	if demand != "" && chosen == 0 {
		return nil, domainerrors.New(domainerrors.DemandNotFound, demand)
	}
	for _, scope := range []string{"project", "plugin"} {
		for _, document := range e.keep(ctx, snapshot, "/api/v1/documents?scope="+scope).Documents {
			e.keepDocument(ctx, snapshot, scope, document.Path)
		}
	}
	return snapshot, nil
}

func (e *Exporter) keepDemand(ctx context.Context, snapshot map[string]json.RawMessage, demand string) {
	prefix := "/api/v1/demands/" + url.PathEscape(demand)
	for _, suffix := range exportDemandReadings {
		e.keep(ctx, snapshot, prefix+suffix)
	}
	for _, record := range e.keep(ctx, snapshot, prefix+"/evidence").Evidence {
		e.keep(ctx, snapshot, prefix+"/evidence/"+url.PathEscape(record.ID))
	}
}

// keep stores the answer of an endpoint and returns the identifiers it lists, if any.
func (e *Exporter) keep(ctx context.Context, snapshot map[string]json.RawMessage, endpoint string) exportListing {
	status, body := e.fetch(ctx, endpoint)
	listing := exportListing{}
	if exportSkipped[status] || !json.Valid(body) {
		return listing
	}
	snapshot[endpoint] = json.RawMessage(body)
	_ = json.Unmarshal(body, &listing)
	return listing
}

func (e *Exporter) keepDocument(ctx context.Context, snapshot map[string]json.RawMessage, scope string, document string) {
	status, body := e.fetch(ctx, "/api/v1/documents/content?scope="+scope+"&path="+url.QueryEscape(document))
	if status != http.StatusOK {
		return
	}
	text, err := json.Marshal(string(body))
	if err != nil {
		return
	}
	snapshot["/api/v1/documents/content?scope="+scope+"&path="+document] = text
}

func (e *Exporter) fetch(ctx context.Context, endpoint string) (int, []byte) {
	request := httptest.NewRequest(http.MethodGet, "http://"+e.server.listener.Addr().String()+endpoint, nil).WithContext(ctx)
	recorder := httptest.NewRecorder()
	e.server.Handler().ServeHTTP(recorder, request)
	return recorder.Code, recorder.Body.Bytes()
}

// bundle joins the modules in dependency order. Each module becomes a function scope that
// returns its exports, and an import becomes a read of the module it names.
func (e *Exporter) bundle() (string, error) {
	ordered, err := e.orderModules()
	if err != nil {
		return "", err
	}
	parts := []string{
		"'use strict';",
		"globalThis.__ASDD_SNAPSHOT__ = JSON.parse(document.getElementById('asdd-snapshot').textContent);",
		"const __modules = {};",
	}
	for _, module := range ordered {
		text, err := fs.ReadFile(e.assets, module)
		if err != nil {
			return "", domainerrors.Wrap(domainerrors.StudioExportFailed, err, module)
		}
		transformed, err := transformModule(module, string(text))
		if err != nil {
			return "", err
		}
		parts = append(parts, transformed)
	}
	return strings.Join(parts, "\n"), nil
}

func (e *Exporter) orderModules() ([]string, error) {
	ordered, state := []string{}, map[string]string{}
	var visit func(module string, trail []string) error
	visit = func(module string, trail []string) error {
		if state[module] == exportModuleDone {
			return nil
		}
		if state[module] == exportModuleState {
			return domainerrors.New(domainerrors.StudioExportFailed, "import cycle: "+strings.Join(append(trail, module), " -> "))
		}
		state[module] = exportModuleState
		text, err := fs.ReadFile(e.assets, module)
		if err != nil {
			return domainerrors.Wrap(domainerrors.StudioExportFailed, err, module)
		}
		for _, dependency := range moduleDependencies(module, string(text)) {
			if err := visit(dependency, append(trail, module)); err != nil {
				return err
			}
		}
		state[module] = exportModuleDone
		ordered = append(ordered, module)
		return nil
	}
	return ordered, visit(exportEntry, nil)
}

func (e *Exporter) styles() (string, string, error) {
	light := []string{}
	dark := ""
	for _, sheet := range exportStyles {
		text, err := fs.ReadFile(e.assets, sheet)
		if err != nil {
			return "", "", domainerrors.Wrap(domainerrors.StudioExportFailed, err, sheet)
		}
		inlined := e.inlineFonts(string(text))
		if sheet == exportDarkStyle {
			dark = inlined
			continue
		}
		light = append(light, inlined)
	}
	return strings.Join(light, "\n"), dark, nil
}

func (e *Exporter) inlineFonts(text string) string {
	return fontReference.ReplaceAllStringFunc(text, func(match string) string {
		name := fontReference.FindStringSubmatch(match)[1]
		return `url("` + e.dataURL(exportFonts+name, "font/woff2") + `")`
	})
}

func (e *Exporter) dataURL(asset string, kind string) string {
	content, err := fs.ReadFile(e.assets, asset)
	if err != nil {
		return ""
	}
	return "data:" + kind + ";base64," + base64.StdEncoding.EncodeToString(content)
}

func (e *Exporter) assemble(snapshot map[string]json.RawMessage, script string, light string, dark string) (Report, error) {
	page, err := fs.ReadFile(e.assets, indexDocument)
	if err != nil {
		return Report{}, domainerrors.Wrap(domainerrors.StudioExportFailed, err, indexDocument)
	}
	// encoding/json escapes <, > and & inside strings, so no value can close the script element.
	payload, err := json.Marshal(snapshot)
	if err != nil {
		return Report{}, domainerrors.Wrap(domainerrors.StudioExportFailed, err, "snapshot")
	}
	policy := "default-src 'none'; script-src " + hashOf(script) + "; style-src " + hashOf(light) + " " + hashOf(dark) + "; " + exportPolicyTail
	icon := e.dataURL(exportIcon, "image/svg+xml")
	text := string(page)
	text = headLinks.ReplaceAllString(text, "")
	text = moduleScripts.ReplaceAllString(text, "")
	text = preloadComment.ReplaceAllString(text, "")
	text = strings.Replace(text, `<link rel="icon" href="`+exportIcon+`" type="image/svg+xml">`, `<link rel="icon" href="`+icon+`">`, 1)
	text = strings.ReplaceAll(text, `src="`+exportIcon+`"`, `src="`+icon+`"`)
	text = strings.Replace(text, "<title>A-SDD Studio</title>", exportTitle, 1)
	head := `  <meta http-equiv="Content-Security-Policy" content="` + policy + `">` + "\n" +
		"  <style>" + light + "</style>\n" +
		`  <style media="(prefers-color-scheme: dark)" id="theme-dark">` + dark + "</style>\n"
	text = strings.Replace(text, exportCharset, exportCharset+head, 1)
	body := `  <script type="application/json" id="asdd-snapshot">` + string(payload) + "</script>\n" +
		"  <script>" + script + "</script>\n</body>"
	text = strings.Replace(text, "</body>", body, 1)
	return Report{Page: []byte(text), Endpoints: len(snapshot)}, nil
}

func moduleDependencies(module string, text string) []string {
	found := []string{}
	for _, match := range importNamed.FindAllStringSubmatch(text, -1) {
		found = append(found, resolveModule(module, match[2]))
	}
	for _, match := range importAll.FindAllStringSubmatch(text, -1) {
		found = append(found, resolveModule(module, match[2]))
	}
	for _, match := range importBare.FindAllStringSubmatch(text, -1) {
		found = append(found, resolveModule(module, match[1]))
	}
	return found
}

func resolveModule(module string, specifier string) string {
	return path.Clean(path.Join(path.Dir(module), specifier))
}

// transformModule rewrites the imports and exports of one module into a function scope.
func transformModule(module string, text string) (string, error) {
	names := []string{}
	text = importNamed.ReplaceAllStringFunc(text, func(match string) string {
		groups := importNamed.FindStringSubmatch(match)
		parts := []string{}
		for _, item := range strings.Split(groups[1], ",") {
			pieces := aliasSeparator.Split(strings.TrimSpace(item), -1)
			if pieces[0] == "" {
				continue
			}
			parts = append(parts, strings.Join(pieces, ": "))
		}
		return "const { " + strings.Join(parts, ", ") + " } = __modules[" + quoted(resolveModule(module, groups[2])) + "];"
	})
	text = importAll.ReplaceAllStringFunc(text, func(match string) string {
		groups := importAll.FindStringSubmatch(match)
		return "const " + groups[1] + " = __modules[" + quoted(resolveModule(module, groups[2])) + "];"
	})
	text = importBare.ReplaceAllString(text, "")
	text = exportDeclaration.ReplaceAllStringFunc(text, func(match string) string {
		groups := exportDeclaration.FindStringSubmatch(match)
		names = append(names, groups[2])
		return groups[1] + " " + groups[2]
	})
	text = exportList.ReplaceAllStringFunc(text, func(match string) string {
		for _, item := range strings.Split(exportList.FindStringSubmatch(match)[1], ",") {
			pieces := aliasSeparator.Split(strings.TrimSpace(item), -1)
			if pieces[0] == "" {
				continue
			}
			names = append(names, exportedName(pieces))
		}
		return ""
	})
	if moduleLeftover.MatchString(text) {
		return "", domainerrors.New(domainerrors.StudioExportFailed, module+": a module form the exporter does not join")
	}
	return "__modules[" + quoted(module) + "] = (() => {\n" + text + "\nreturn { " + strings.Join(names, ", ") + " };\n})();\n", nil
}

// exportedName is the entry of the returned object: "local" or "exported: local".
func exportedName(pieces []string) string {
	if len(pieces) == 2 {
		return pieces[1] + ": " + pieces[0]
	}
	return pieces[0]
}

func quoted(text string) string {
	encoded, _ := json.Marshal(text)
	return string(encoded)
}

func hashOf(text string) string {
	sum := sha256.Sum256([]byte(text))
	return "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
}
