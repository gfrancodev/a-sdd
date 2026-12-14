package studio

import (
	"bytes"
	"compress/gzip"
	"io/fs"
	"net/http"
	"path"
	"regexp"
	"strings"
	"sync"
)

const (
	bundleDocument    = "studio.bundle.js"
	bundleScript      = `  <script src="` + bundleDocument + `" defer></script>` + "\n</head>"
	contentHTML       = "text/html; charset=utf-8"
	contentJavaScript = "text/javascript; charset=utf-8"
	encodingGzip      = "gzip"
)

var modulePreloads = regexp.MustCompile(`\s*<link rel="modulepreload"[^>]*>`)

// compressible are the kinds of file worth compressing; fonts and images already are.
var compressible = map[string]string{
	".css": "text/css; charset=utf-8", ".js": contentJavaScript, ".json": "application/json",
	".svg": "image/svg+xml", ".html": contentHTML,
}

// servedFile is one response body kept in memory, plain and compressed.
type servedFile struct {
	content string
	plain   []byte
	zipped  []byte
}

// delivery holds the interface as the server sends it: the entry document loads one joined
// script instead of the module graph, which over a slow network is one request instead of a
// chain of them. When the modules cannot be joined the entry document is sent as it is and the
// browser loads the modules itself, so a joining failure never breaks the interface.
type delivery struct {
	assets fs.FS
	once   sync.Once
	page   *servedFile
	script *servedFile
	files  sync.Map
}

func (d *delivery) prepare() {
	d.once.Do(func() {
		page, err := fs.ReadFile(d.assets, indexDocument)
		if err != nil {
			return
		}
		script, err := joinModules(d.assets, []string{"'use strict';", "const __modules = {};"})
		if err != nil {
			return
		}
		text := modulePreloads.ReplaceAllString(string(page), "")
		text = preloadComment.ReplaceAllString(text, "")
		text = moduleScripts.ReplaceAllString(text, "")
		text = strings.Replace(text, "</head>", bundleScript, 1)
		d.page = newServedFile(contentHTML, []byte(text))
		d.script = newServedFile(contentJavaScript, []byte(script))
	})
}

// entry returns the entry document and the joined script, or nil when they could not be built.
func (d *delivery) entry() (*servedFile, *servedFile) {
	d.prepare()
	return d.page, d.script
}

// text returns a compressible file of the interface, read once.
func (d *delivery) text(name string) (*servedFile, bool) {
	content, known := compressible[path.Ext(name)]
	if !known {
		return nil, false
	}
	if cached, found := d.files.Load(name); found {
		return cached.(*servedFile), true
	}
	body, err := fs.ReadFile(d.assets, name)
	if err != nil {
		return nil, false
	}
	file := newServedFile(content, body)
	d.files.Store(name, file)
	return file, true
}

func newServedFile(content string, plain []byte) *servedFile {
	var buffer bytes.Buffer
	writer, _ := gzip.NewWriterLevel(&buffer, gzip.BestCompression)
	_, _ = writer.Write(plain)
	_ = writer.Close()
	return &servedFile{content: content, plain: plain, zipped: buffer.Bytes()}
}

// send writes the file, compressed when the browser accepts it.
func (f *servedFile) send(writer http.ResponseWriter, request *http.Request) {
	header := writer.Header()
	header.Set("Content-Type", f.content)
	header.Set("Cache-Control", "no-cache")
	header.Set("Vary", "Accept-Encoding")
	header.Set("X-Content-Type-Options", "nosniff")
	if !strings.Contains(request.Header.Get("Accept-Encoding"), encodingGzip) {
		_, _ = writer.Write(f.plain)
		return
	}
	header.Set("Content-Encoding", encodingGzip)
	_, _ = writer.Write(f.zipped)
}

// compressedMinimum is the smallest body worth compressing.
const compressedMinimum = 1024

// bufferedWriter keeps a response in memory so it can be compressed once it is complete.
type bufferedWriter struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (b *bufferedWriter) Header() http.Header            { return b.header }
func (b *bufferedWriter) Write(data []byte) (int, error) { return b.body.Write(data) }
func (b *bufferedWriter) WriteHeader(status int)         { b.status = status }

// compressed answers a command route with gzip when the browser accepts it and the body is large
// enough: the glossary and the questionnaires are hundreds of kilobytes of JSON. The event stream
// is never wrapped, because it must reach the browser as it is written. The session token is
// served by its own route, which is not wrapped either.
func compressed(next http.HandlerFunc) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		if !strings.Contains(request.Header.Get("Accept-Encoding"), encodingGzip) {
			next(writer, request)
			return
		}
		buffered := &bufferedWriter{header: writer.Header(), status: http.StatusOK}
		next(buffered, request)
		writer.Header().Add("Vary", "Accept-Encoding")
		if buffered.body.Len() < compressedMinimum {
			writer.WriteHeader(buffered.status)
			_, _ = writer.Write(buffered.body.Bytes())
			return
		}
		var zipped bytes.Buffer
		compressor, _ := gzip.NewWriterLevel(&zipped, gzip.BestSpeed)
		_, _ = compressor.Write(buffered.body.Bytes())
		_ = compressor.Close()
		writer.Header().Del("Content-Length")
		writer.Header().Set("Content-Encoding", encodingGzip)
		writer.WriteHeader(buffered.status)
		_, _ = writer.Write(zipped.Bytes())
	}
}
