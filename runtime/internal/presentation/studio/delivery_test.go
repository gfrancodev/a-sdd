package studio

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

const deliveryPage = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>A-SDD Studio</title>
  <link rel="modulepreload" href="core/app.js">
  <script type="module" src="core/app.js"></script>
</head>
<body><main id="main"></main></body>
</html>
`

func newDeliveryStudio(t *testing.T, answers map[string]answer, app string) *Server {
	t.Helper()
	executor := &recorder{answers: answers}
	assets := fstest.MapFS{
		"index.html":         {Data: []byte(deliveryPage)},
		"core/app.js":        {Data: []byte(app)},
		"core/api.js":        {Data: []byte("export const answer = 42;\n")},
		"styles/tokens.css":  {Data: []byte(":root { --space: 4px; }\n")},
		"mock/data/api.json": {Data: []byte(`{"mock":true}`)},
	}
	server, err := NewServer(Options{Assets: assets, Execute: executor.execute, Project: "/project", Version: "test", PollInterval: 20 * time.Millisecond})
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	t.Cleanup(func() { _ = server.listener.Close() })
	return server
}

func unzipped(t *testing.T, body []byte) string {
	t.Helper()
	reader, err := gzip.NewReader(bytes.NewReader(body))
	if err != nil {
		t.Fatalf("the body is not gzip: %v", err)
	}
	plain, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("the body cannot be read: %v", err)
	}
	return string(plain)
}

func TestTheEntryDocumentLoadsOneJoinedScript(t *testing.T) {
	server := newDeliveryStudio(t, nil, "import { answer } from './api.js';\nexport const shown = answer;\n")
	page := request(server, http.MethodGet, "/", "", nil)
	text := page.Body.String()
	if page.Code != http.StatusOK || strings.Contains(text, `type="module"`) || strings.Contains(text, "modulepreload") {
		t.Fatalf("the entry document still loads the module graph: %d %s", page.Code, text)
	}
	if !strings.Contains(text, `<script src="`+bundleDocument+`" defer></script>`) {
		t.Fatalf("the entry document does not load the joined script: %s", text)
	}
	view := request(server, http.MethodGet, "/demands/DEMAND-001", "", nil)
	if view.Body.String() != text {
		t.Fatal("a view of the interface gets the same entry document")
	}
	script := request(server, http.MethodGet, "/"+bundleDocument, "", nil)
	joined := script.Body.String()
	if script.Code != http.StatusOK || !strings.HasPrefix(script.Header().Get("Content-Type"), "text/javascript") {
		t.Fatalf("the joined script is not served as JavaScript: %d %s", script.Code, script.Header().Get("Content-Type"))
	}
	if strings.Index(joined, "answer = 42") > strings.Index(joined, "shown = answer") || strings.Contains(joined, "import {") {
		t.Fatalf("the modules are not joined in dependency order: %s", joined)
	}
	module := request(server, http.MethodGet, "/core/api.js", "", nil)
	if module.Code != http.StatusOK || module.Body.String() != "export const answer = 42;\n" {
		t.Fatalf("a module is still served as it is, got %d %q", module.Code, module.Body.String())
	}
}

func TestAnInterfaceThatCannotBeJoinedIsServedAsItIs(t *testing.T) {
	server := newDeliveryStudio(t, nil, "import { missing } from './absent.js';\n")
	page := request(server, http.MethodGet, "/", "", nil)
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), `<script type="module" src="core/app.js"></script>`) {
		t.Fatalf("the entry document must fall back to the module graph, got %d %s", page.Code, page.Body.String())
	}
	script := request(server, http.MethodGet, "/"+bundleDocument, "", nil)
	if script.Code == http.StatusOK {
		t.Fatal("no joined script exists when the modules cannot be joined")
	}
}

func TestTheInterfaceAndLargeAnswersAreCompressed(t *testing.T) {
	large := `{"elements":"` + strings.Repeat("glossary ", 400) + `"}`
	server := newDeliveryStudio(t, map[string]answer{
		"--json studio glossary": {output: large},
		"--json status":          {output: `{"project":{"name":"fixture"}}`},
	}, "export const shown = 1;\n")
	accepting := map[string]string{"Accept-Encoding": "gzip, br"}
	glossary := request(server, http.MethodGet, "/api/v1/glossary", "", accepting)
	if glossary.Header().Get("Content-Encoding") != encodingGzip || unzipped(t, glossary.Body.Bytes()) != large {
		t.Fatalf("a large answer is compressed and keeps its content, got %q", glossary.Header().Get("Content-Encoding"))
	}
	if glossary.Header().Get("Content-Security-Policy") == "" || !strings.HasPrefix(glossary.Header().Get("Content-Type"), "application/json") {
		t.Fatal("a compressed answer keeps its security and content headers")
	}
	small := request(server, http.MethodGet, "/api/v1/status", "", accepting)
	if small.Header().Get("Content-Encoding") != "" || small.Body.String() != `{"project":{"name":"fixture"}}` {
		t.Fatalf("a small answer is sent as it is, got %q %q", small.Header().Get("Content-Encoding"), small.Body.String())
	}
	plain := request(server, http.MethodGet, "/api/v1/glossary", "", nil)
	if plain.Header().Get("Content-Encoding") != "" || plain.Body.String() != large {
		t.Fatal("a browser that does not accept gzip gets the plain answer")
	}
	style := request(server, http.MethodGet, "/styles/tokens.css", "", accepting)
	if style.Header().Get("Content-Encoding") != encodingGzip || unzipped(t, style.Body.Bytes()) != ":root { --space: 4px; }\n" {
		t.Fatalf("a style sheet is compressed, got %q", style.Header().Get("Content-Encoding"))
	}
	mock := request(server, http.MethodGet, "/mock/data/api.json", "", accepting)
	if mock.Code == http.StatusOK {
		t.Fatal("a development file is never served, compressed or not")
	}
}
