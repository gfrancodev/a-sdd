package studio

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

const exportPage = "<!DOCTYPE html>\n<html>\n<head>\n<meta charset=\"utf-8\">\n<title>A-SDD Studio</title>\n" +
	"<link rel=\"stylesheet\" href=\"styles/tokens.css\">\n<link rel=\"modulepreload\" href=\"core/app.js\">\n" +
	"<script type=\"module\" src=\"core/app.js\"></script>\n</head>\n<body><main></main></body>\n</html>\n"

func exportAssets(modules map[string]string) fstest.MapFS {
	assets := fstest.MapFS{
		"index.html":              {Data: []byte(exportPage)},
		"assets/icons/mark.svg":   {Data: []byte("<svg/>")},
		"assets/fonts/sans.woff2": {Data: []byte("font")},
		"styles/themes/dark.css":  {Data: []byte("body{color:white}")},
		"styles/tokens.css":       {Data: []byte(`@font-face{src:url("../assets/fonts/sans.woff2")}`)},
		"styles/reset.css":        {Data: []byte("*{margin:0}")},
		"styles/themes/light.css": {Data: []byte("body{color:black}")},
		"styles/layout.css":       {Data: []byte("")},
		"styles/components.css":   {Data: []byte("")},
		"styles/utilities.css":    {Data: []byte("")},
	}
	for name, text := range modules {
		assets[name] = &fstest.MapFile{Data: []byte(text)}
	}
	return assets
}

func newExporter(t *testing.T, modules map[string]string, answers map[string]answer) *Exporter {
	t.Helper()
	executor := &recorder{answers: answers}
	exporter, err := NewExporter(Options{Assets: exportAssets(modules), Execute: executor.execute, Project: "/project", Version: "test"})
	if err != nil {
		t.Fatalf("new exporter: %v", err)
	}
	t.Cleanup(func() { _ = exporter.Close() })
	return exporter
}

var snapshotBlock = regexp.MustCompile(`(?s)<script type="application/json" id="asdd-snapshot">(.*?)</script>`)

func TestExportJoinsTheModulesAndKeepsTheAnswersOfTheAPI(t *testing.T) {
	modules := map[string]string{
		"core/app.js":     "import { greet as hello } from './text.js';\nimport * as format from '../views/format.js';\nexport const started = hello(format.name);\n",
		"core/text.js":    "export function greet(name) { return 'hi ' + name; }\n",
		"views/format.js": "const name = 'studio';\nexport { name };\n",
	}
	answers := map[string]answer{
		"--json demand list":                      {output: `{"demands":[{"id":"DEMAND-001"},{"id":"DEMAND-002"}]}`},
		"--json studio documents --scope=project": {output: `{"documents":[{"path":".sdd/governance.xml"}]}`},
		"--json studio document --scope=project":  {output: `{"content":"<governance>a</script></governance>"}`},
		"--json audit":                            {exitCode: 1, errors: `{"error":{"identifier":"STUDIO_ROUTE_UNKNOWN","code":2406}}`},
	}
	report, err := newExporter(t, modules, answers).Export(context.Background(), "DEMAND-002")
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	page := string(report.Page)
	for _, expected := range []string{
		`__modules["core/text.js"] = (() => {`, `const { greet: hello } = __modules["core/text.js"];`,
		`const format = __modules["views/format.js"];`, `return { name };`, `return { started };`,
		"<title>A-SDD Studio report</title>", `http-equiv="Content-Security-Policy"`, "data:font/woff2;base64,",
	} {
		if !strings.Contains(page, expected) {
			t.Fatalf("the report misses %q", expected)
		}
	}
	if strings.Index(page, `__modules["core/text.js"]`) > strings.Index(page, `__modules["core/app.js"] =`) {
		t.Fatal("a module must come after the modules it imports")
	}
	for _, forbidden := range []string{`type="module"`, "modulepreload", `rel="stylesheet"`} {
		if strings.Contains(page, forbidden) {
			t.Fatalf("the report still loads %q from outside the file", forbidden)
		}
	}
	block := snapshotBlock.FindStringSubmatch(page)
	if block == nil || strings.Contains(block[1], "</") {
		t.Fatal("the snapshot block is missing or holds a closing tag")
	}
	snapshot := map[string]json.RawMessage{}
	if err := json.Unmarshal([]byte(block[1]), &snapshot); err != nil {
		t.Fatalf("the snapshot is not JSON: %v", err)
	}
	if _, kept := snapshot["/api/v1/demands/DEMAND-002/tasks"]; !kept {
		t.Fatal("the chosen demand was not kept")
	}
	if _, kept := snapshot["/api/v1/demands/DEMAND-001/tasks"]; kept {
		t.Fatal("a demand that was not chosen was kept")
	}
	if _, kept := snapshot["/api/v1/audit"]; kept {
		t.Fatal("an endpoint the runtime does not offer must be left out")
	}
	document := ""
	if err := json.Unmarshal(snapshot["/api/v1/documents/content?scope=project&path=.sdd/governance.xml"], &document); err != nil || !strings.Contains(document, "<governance>") {
		t.Fatalf("the document was not kept as text: %q (%v)", document, err)
	}
	if report.Endpoints != len(snapshot) {
		t.Fatalf("endpoints %d, snapshot %d", report.Endpoints, len(snapshot))
	}
}

func TestExportRefusesWhatItCannotJoin(t *testing.T) {
	cases := map[string]map[string]string{
		"import cycle": {"core/app.js": "import { b } from './b.js';\nexport const a = 1;\n", "core/b.js": "import { a } from './app.js';\nexport const b = 2;\n"},
		"a module form the exporter does not join": {"core/app.js": "export default function main() {}\n"},
	}
	for reason, modules := range cases {
		_, err := newExporter(t, modules, nil).Export(context.Background(), "")
		if domainerrors.From(err).Definition().Identifier != domainerrors.StudioExportFailed || !strings.Contains(err.Error(), reason) {
			t.Fatalf("%s: expected STUDIO_EXPORT_FAILED, got %v", reason, err)
		}
	}
}

func TestExportRefusesADemandThatDoesNotExist(t *testing.T) {
	answers := map[string]answer{"--json demand list": {output: `{"demands":[{"id":"DEMAND-001"}]}`}}
	_, err := newExporter(t, map[string]string{"core/app.js": "export const a = 1;\n"}, answers).Export(context.Background(), "DEMAND-404")
	if domainerrors.From(err).Definition().Identifier != domainerrors.DemandNotFound {
		t.Fatalf("expected DEMAND_NOT_FOUND, got %v", err)
	}
}
