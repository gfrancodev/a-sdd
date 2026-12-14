// Package network reads and stores HTTP Archive captures.
package network

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

const (
	archiveVersion      = "1.2"
	requestIDFormat     = "REQ-%03d"
	creatorSeparator    = "/"
	sanitizedComment    = "Sanitized by asdd: credentials, sessions, signatures and personal data are redacted."
	truncatedComment    = "Truncated by asdd after sanitization."
	notApplicable       = -1
	millisecondsPerUnit = 1000
)

// mimeTypes infer the type of a resource when the archive does not record it, first match wins.
var mimeTypes = []struct {
	fragment string
	kind     string
}{
	{"javascript", "script"}, {"ecmascript", "script"}, {"css", "stylesheet"}, {"font", "font"},
	{"woff", "font"}, {"image/", "image"}, {"html", "document"}, {"json", "fetch"}, {"xml", "fetch"},
	{"event-stream", "fetch"}, {"text/plain", "fetch"},
}

type archiveDocument struct {
	Log archiveLog `json:"log"`
}

type archiveLog struct {
	Version string         `json:"version"`
	Creator archiveCreator `json:"creator"`
	Pages   []archivePage  `json:"pages,omitempty"`
	Entries []archiveEntry `json:"entries"`
	Comment string         `json:"comment,omitempty"`
}

type archiveCreator struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type archivePage struct {
	StartedDateTime string             `json:"startedDateTime"`
	ID              string             `json:"id"`
	Title           string             `json:"title"`
	PageTimings     archivePageTimings `json:"pageTimings"`
}

type archivePageTimings struct {
	OnContentLoad *float64 `json:"onContentLoad,omitempty"`
	OnLoad        *float64 `json:"onLoad,omitempty"`
}

type archiveEntry struct {
	PageReference   string          `json:"pageref,omitempty"`
	StartedDateTime string          `json:"startedDateTime"`
	Time            float64         `json:"time"`
	Request         archiveRequest  `json:"request"`
	Response        archiveResponse `json:"response"`
	Cache           archiveCache    `json:"cache"`
	Timings         archiveTimings  `json:"timings"`
	ServerIPAddress string          `json:"serverIPAddress,omitempty"`
	Connection      string          `json:"connection,omitempty"`
	ResourceType    string          `json:"_resourceType,omitempty"`
}

type archiveCache struct{}

type archivePair struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type archivePostData struct {
	MimeType string        `json:"mimeType"`
	Text     string        `json:"text,omitempty"`
	Params   []archivePair `json:"params,omitempty"`
	Comment  string        `json:"comment,omitempty"`
}

type archiveRequest struct {
	Method      string           `json:"method"`
	URL         string           `json:"url"`
	HTTPVersion string           `json:"httpVersion"`
	Cookies     []archivePair    `json:"cookies"`
	Headers     []archivePair    `json:"headers"`
	QueryString []archivePair    `json:"queryString"`
	PostData    *archivePostData `json:"postData,omitempty"`
	HeadersSize int64            `json:"headersSize"`
	BodySize    int64            `json:"bodySize"`
}

type archiveContent struct {
	Size     int64  `json:"size"`
	MimeType string `json:"mimeType"`
	Text     string `json:"text,omitempty"`
	Encoding string `json:"encoding,omitempty"`
	Comment  string `json:"comment,omitempty"`
}

type archiveResponse struct {
	Status      int            `json:"status"`
	StatusText  string         `json:"statusText"`
	HTTPVersion string         `json:"httpVersion"`
	Cookies     []archivePair  `json:"cookies"`
	Headers     []archivePair  `json:"headers"`
	Content     archiveContent `json:"content"`
	RedirectURL string         `json:"redirectURL"`
	HeadersSize int64          `json:"headersSize"`
	BodySize    int64          `json:"bodySize"`
	Error       string         `json:"_error,omitempty"`
	FailureText string         `json:"_failureText,omitempty"`
}

type archiveTimings struct {
	Blocked float64 `json:"blocked"`
	DNS     float64 `json:"dns"`
	Connect float64 `json:"connect"`
	Send    float64 `json:"send"`
	Wait    float64 `json:"wait"`
	Receive float64 `json:"receive"`
	SSL     float64 `json:"ssl"`
}

// ArchiveCodec reads and writes HTTP Archive 1.2 with encoding/json.
type ArchiveCodec struct{}

// NewArchiveCodec creates the codec.
func NewArchiveCodec() ArchiveCodec { return ArchiveCodec{} }

// Decode validates an archive and returns its pages and requests in the order they started.
func (ArchiveCodec) Decode(content []byte) (entities.NetworkCapture, error) {
	document := archiveDocument{}
	decoder := json.NewDecoder(bytes.NewReader(content))
	if err := decoder.Decode(&document); err != nil {
		return entities.NetworkCapture{}, domainerrors.Wrap(domainerrors.NetworkArchiveInvalid, err, "the archive is not JSON of the HAR format")
	}
	if document.Log.Version == "" || document.Log.Entries == nil {
		return entities.NetworkCapture{}, domainerrors.New(domainerrors.NetworkArchiveInvalid, "the archive has no log with a version and entries")
	}
	starts, origin, err := entryStarts(document.Log.Entries)
	if err != nil {
		return entities.NetworkCapture{}, err
	}
	capture := entities.NetworkCapture{Creator: document.Log.Creator.Name + creatorSeparator + document.Log.Creator.Version, Version: document.Log.Version}
	for _, page := range document.Log.Pages {
		capture.Pages = append(capture.Pages, entities.NetworkPage{ID: page.ID, Title: page.Title, StartedAt: page.StartedDateTime})
	}
	for position, entry := range document.Log.Entries {
		capture.Requests = append(capture.Requests, requestOf(entry, starts[position].Sub(origin)))
	}
	sort.SliceStable(capture.Requests, func(left int, right int) bool {
		return capture.Requests[left].StartOffset < capture.Requests[right].StartOffset
	})
	for position := range capture.Requests {
		capture.Requests[position].Index = position + 1
		capture.Requests[position].ID = fmt.Sprintf(requestIDFormat, position+1)
	}
	return capture, nil
}

func entryStarts(entries []archiveEntry) ([]time.Time, time.Time, error) {
	starts, origin := make([]time.Time, 0, len(entries)), time.Time{}
	for position, entry := range entries {
		started, err := time.Parse(time.RFC3339Nano, entry.StartedDateTime)
		if err != nil || entry.Request.Method == "" || entry.Request.URL == "" {
			return nil, origin, domainerrors.New(domainerrors.NetworkArchiveInvalid, fmt.Sprintf("entry %d has no start time, method or address", position+1))
		}
		starts = append(starts, started)
		if origin.IsZero() || started.Before(origin) {
			origin = started
		}
	}
	return starts, origin, nil
}

func requestOf(entry archiveEntry, offset time.Duration) entities.NetworkRequest {
	request := entities.NetworkRequest{
		Page: entry.PageReference, StartedAt: entry.StartedDateTime,
		StartOffset: roundTenth(float64(offset.Microseconds()) / millisecondsPerUnit), Duration: roundTenth(entry.Time),
		Method: strings.ToUpper(entry.Request.Method), URL: entry.Request.URL, HTTPVersion: entry.Request.HTTPVersion,
		RequestHeaders: pairsOf(entry.Request.Headers), RequestCookies: pairsOf(entry.Request.Cookies), Query: pairsOf(entry.Request.QueryString),
		RequestBody: postDataOf(entry.Request.PostData), RequestSize: entry.Request.BodySize,
		Status: entry.Response.Status, StatusText: entry.Response.StatusText,
		ResponseHeaders: pairsOf(entry.Response.Headers), ResponseCookies: pairsOf(entry.Response.Cookies),
		ResponseBody: entities.NetworkBody{MimeType: entry.Response.Content.MimeType, Text: entry.Response.Content.Text, Encoding: entry.Response.Content.Encoding, Size: entry.Response.Content.Size, Truncated: entry.Response.Content.Comment == truncatedComment},
		ResponseSize: entry.Response.BodySize, RedirectURL: entry.Response.RedirectURL,
		ServerAddress: entry.ServerIPAddress, Connection: entry.Connection,
		Failure: firstNonEmpty(entry.Response.Error, entry.Response.FailureText),
		Timings: entities.NetworkTimings{Blocked: entry.Timings.Blocked, DNS: entry.Timings.DNS, Connect: entry.Timings.Connect, SSL: entry.Timings.SSL, Send: entry.Timings.Send, Wait: entry.Timings.Wait, Receive: entry.Timings.Receive},
	}
	request.ResourceType = resourceTypeOf(entry.ResourceType, entry.Response.Content.MimeType)
	return request
}

func postDataOf(data *archivePostData) entities.NetworkBody {
	if data == nil {
		return entities.NetworkBody{}
	}
	return entities.NetworkBody{MimeType: data.MimeType, Text: data.Text, Params: pairsOf(data.Params), Size: int64(len(data.Text)), Truncated: data.Comment == truncatedComment}
}

func resourceTypeOf(recorded string, mimeType string) string {
	if recorded != "" {
		return strings.ToLower(recorded)
	}
	lowered := strings.ToLower(mimeType)
	for _, candidate := range mimeTypes {
		if strings.Contains(lowered, candidate.fragment) {
			return candidate.kind
		}
	}
	return "other"
}

func pairsOf(pairs []archivePair) []entities.NetworkHeader {
	converted := make([]entities.NetworkHeader, 0, len(pairs))
	for _, pair := range pairs {
		converted = append(converted, entities.NetworkHeader{Name: pair.Name, Value: pair.Value})
	}
	return converted
}

// Encode writes the capture back as an archive, in the order of its requests.
func (ArchiveCodec) Encode(capture entities.NetworkCapture) ([]byte, error) {
	name, version, _ := strings.Cut(capture.Creator, creatorSeparator)
	document := archiveDocument{Log: archiveLog{Version: archiveVersion, Creator: archiveCreator{Name: name, Version: version}, Comment: sanitizedComment, Entries: []archiveEntry{}}}
	for _, page := range capture.Pages {
		document.Log.Pages = append(document.Log.Pages, archivePage{StartedDateTime: page.StartedAt, ID: page.ID, Title: page.Title})
	}
	for _, request := range capture.Requests {
		document.Log.Entries = append(document.Log.Entries, entryOf(request))
	}
	content, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return nil, domainerrors.Wrap(domainerrors.NetworkCaptureStoreFail, err, "the capture could not be encoded")
	}
	return content, nil
}

func entryOf(request entities.NetworkRequest) archiveEntry {
	return archiveEntry{
		PageReference: request.Page, StartedDateTime: request.StartedAt, Time: request.Duration,
		Request: archiveRequest{
			Method: request.Method, URL: request.URL, HTTPVersion: request.HTTPVersion,
			Cookies: archivePairs(request.RequestCookies), Headers: archivePairs(request.RequestHeaders), QueryString: archivePairs(request.Query),
			PostData: archivePostDataOf(request.RequestBody), HeadersSize: notApplicable, BodySize: request.RequestSize,
		},
		Response: archiveResponse{
			Status: request.Status, StatusText: request.StatusText, HTTPVersion: request.HTTPVersion,
			Cookies: archivePairs(request.ResponseCookies), Headers: archivePairs(request.ResponseHeaders),
			Content:     archiveContent{Size: request.ResponseBody.Size, MimeType: request.ResponseBody.MimeType, Text: request.ResponseBody.Text, Encoding: request.ResponseBody.Encoding, Comment: truncation(request.ResponseBody.Truncated)},
			RedirectURL: request.RedirectURL, HeadersSize: notApplicable, BodySize: request.ResponseSize, Error: request.Failure,
		},
		Timings:         archiveTimings{Blocked: request.Timings.Blocked, DNS: request.Timings.DNS, Connect: request.Timings.Connect, SSL: request.Timings.SSL, Send: request.Timings.Send, Wait: request.Timings.Wait, Receive: request.Timings.Receive},
		ServerIPAddress: request.ServerAddress, Connection: request.Connection, ResourceType: request.ResourceType,
	}
}

func archivePostDataOf(body entities.NetworkBody) *archivePostData {
	if body.MimeType == "" && body.Text == "" && len(body.Params) == 0 {
		return nil
	}
	return &archivePostData{MimeType: body.MimeType, Text: body.Text, Params: archivePairs(body.Params), Comment: truncation(body.Truncated)}
}

func archivePairs(pairs []entities.NetworkHeader) []archivePair {
	converted := make([]archivePair, 0, len(pairs))
	for _, pair := range pairs {
		converted = append(converted, archivePair{Name: pair.Name, Value: pair.Value})
	}
	return converted
}

func truncation(truncated bool) string {
	if truncated {
		return truncatedComment
	}
	return ""
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func roundTenth(value float64) float64 {
	return math.Round(value*10) / 10
}
