package responses

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	waterfallWidth   = 40
	waterfallMark    = "#"
	waterfallSpace   = "."
	reportSampleSize = 5
	replayPattern    = "**/*"
)

// NetworkCaptureResponse is the record of one stored capture.
type NetworkCaptureResponse struct {
	ID         string  `json:"id"`
	Label      string  `json:"label,omitempty"`
	Demand     string  `json:"demand,omitempty"`
	Source     string  `json:"source"`
	ImportedAt string  `json:"imported_at"`
	Requests   int     `json:"requests"`
	Errors     int     `json:"errors"`
	Redactions int     `json:"redactions"`
	Duration   float64 `json:"duration_ms"`
	Path       string  `json:"path"`
}

func captureResponse(record entities.NetworkCaptureRecord) NetworkCaptureResponse {
	return NetworkCaptureResponse{ID: record.ID, Label: record.Label, Demand: record.Demand, Source: record.Source, ImportedAt: record.ImportedAt, Requests: record.Requests, Errors: record.Errors, Redactions: record.Redactions, Duration: record.Duration, Path: record.Path}
}

func (r NetworkCaptureResponse) line() string {
	return strings.TrimSpace(fmt.Sprintf("%-8s %s %5d requests %4d errors %5d redacted %8.0f ms %s %s", r.ID, r.ImportedAt, r.Requests, r.Errors, r.Redactions, r.Duration, r.Source, r.Label))
}

// NetworkImportResponse is the capture just imported and the captures that expired.
type NetworkImportResponse struct {
	Capture NetworkCaptureResponse `json:"capture"`
	Expired []string               `json:"expired"`
}

// Lines renders the import.
func (r NetworkImportResponse) Lines() []string {
	lines := []string{"imported " + r.Capture.line(), "stored sanitized at " + r.Capture.Path}
	if len(r.Expired) > 0 {
		lines = append(lines, "expired by retention: "+strings.Join(r.Expired, " "))
	}
	return lines
}

// NetworkImportMapper builds the output of an import.
type NetworkImportMapper struct{}

// ToResponse maps the record and the expired identifiers.
func (NetworkImportMapper) ToResponse(record entities.NetworkCaptureRecord, expired []string) NetworkImportResponse {
	return NetworkImportResponse{Capture: captureResponse(record), Expired: append([]string{}, expired...)}
}

// NetworkCaptureListResponse lists the stored captures.
type NetworkCaptureListResponse struct {
	Captures []NetworkCaptureResponse `json:"captures"`
}

// Lines renders one capture per line.
func (r NetworkCaptureListResponse) Lines() []string {
	lines := []string{fmt.Sprintf("captures: %d", len(r.Captures))}
	for _, capture := range r.Captures {
		lines = append(lines, capture.line())
	}
	return lines
}

// NetworkCaptureListMapper builds the list of captures.
type NetworkCaptureListMapper struct{}

// ToResponse maps the records.
func (NetworkCaptureListMapper) ToResponse(records []entities.NetworkCaptureRecord) NetworkCaptureListResponse {
	response := NetworkCaptureListResponse{Captures: make([]NetworkCaptureResponse, 0, len(records))}
	for _, record := range records {
		response.Captures = append(response.Captures, captureResponse(record))
	}
	return response
}

// NetworkRequestResponse is one request in a list.
type NetworkRequestResponse struct {
	ID           string  `json:"id"`
	Method       string  `json:"method"`
	URL          string  `json:"url"`
	Status       int     `json:"status"`
	ResourceType string  `json:"resource_type"`
	Start        float64 `json:"start_ms"`
	Duration     float64 `json:"duration_ms"`
	Wait         float64 `json:"wait_ms"`
	Size         int64   `json:"size_bytes"`
	Failure      string  `json:"failure,omitempty"`
}

func requestResponse(request entities.NetworkRequest) NetworkRequestResponse {
	size := request.ResponseSize
	if size <= 0 {
		size = request.ResponseBody.Size
	}
	return NetworkRequestResponse{ID: request.ID, Method: request.Method, URL: request.URL, Status: request.Status, ResourceType: request.ResourceType, Start: request.StartOffset, Duration: request.Duration, Wait: request.Timings.Wait, Size: size, Failure: request.Failure}
}

func requestResponses(requests []entities.NetworkRequest) []NetworkRequestResponse {
	converted := make([]NetworkRequestResponse, 0, len(requests))
	for _, request := range requests {
		converted = append(converted, requestResponse(request))
	}
	return converted
}

func (r NetworkRequestResponse) line() string {
	status := strconv.Itoa(r.Status)
	if r.Failure != "" {
		status = "failed"
	}
	return fmt.Sprintf("%-8s %-6s %-7s %-10s %8.1f ms %s", r.ID, status, r.Method, r.ResourceType, r.Duration, r.URL)
}

// NetworkAnomalyResponse is one anomaly with the requests that show it.
type NetworkAnomalyResponse struct {
	Rule        string   `json:"rule"`
	Category    string   `json:"category"`
	Severity    string   `json:"severity"`
	Description string   `json:"description"`
	Requests    []string `json:"requests"`
}

func anomalyResponses(anomalies []entities.NetworkAnomaly) []NetworkAnomalyResponse {
	converted := make([]NetworkAnomalyResponse, 0, len(anomalies))
	for _, anomaly := range anomalies {
		converted = append(converted, NetworkAnomalyResponse{Rule: anomaly.Rule, Category: anomaly.Category, Severity: anomaly.Severity, Description: anomaly.Description, Requests: append([]string{}, anomaly.Requests...)})
	}
	return converted
}

func (r NetworkAnomalyResponse) line() string {
	return fmt.Sprintf("%-8s %-34s %3d requests: %s", r.Severity, r.Rule, len(r.Requests), strings.Join(sample(r.Requests), " "))
}

// NetworkCorrelationResponse is an identifier other evidence can be matched by.
type NetworkCorrelationResponse struct {
	Request string `json:"request"`
	Header  string `json:"header"`
	Value   string `json:"value"`
}

// NetworkCountResponse is a count by type or by host.
type NetworkCountResponse struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// NetworkSummaryResponse is the overview of a capture.
type NetworkSummaryResponse struct {
	Capture       NetworkCaptureResponse       `json:"capture"`
	Pages         int                          `json:"pages"`
	Requests      int                          `json:"requests"`
	Failed        int                          `json:"failed"`
	ClientErrors  int                          `json:"client_errors"`
	ServerErrors  int                          `json:"server_errors"`
	Duration      float64                      `json:"duration_ms"`
	TransferBytes int64                        `json:"transfer_bytes"`
	ByType        []NetworkCountResponse       `json:"by_type"`
	ByHost        []NetworkCountResponse       `json:"by_host"`
	Slowest       []NetworkRequestResponse     `json:"slowest"`
	Anomalies     []NetworkAnomalyResponse     `json:"anomalies"`
	Correlations  []NetworkCorrelationResponse `json:"correlations"`
}

// Lines renders the overview.
func (r NetworkSummaryResponse) Lines() []string {
	lines := []string{
		r.Capture.line(),
		fmt.Sprintf("requests %d, failed %d, client errors %d, server errors %d, %.0f ms, %d bytes", r.Requests, r.Failed, r.ClientErrors, r.ServerErrors, r.Duration, r.TransferBytes),
		"by type: " + counts(r.ByType), "by host: " + counts(r.ByHost), "slowest:",
	}
	for _, request := range r.Slowest {
		lines = append(lines, "  "+request.line())
	}
	lines = append(lines, fmt.Sprintf("anomalies: %d", len(r.Anomalies)))
	for _, anomaly := range r.Anomalies {
		lines = append(lines, "  "+anomaly.line())
	}
	lines = append(lines, fmt.Sprintf("correlation identifiers: %d", len(r.Correlations)))
	for _, correlation := range r.Correlations {
		lines = append(lines, fmt.Sprintf("  %s %s=%s", correlation.Request, correlation.Header, correlation.Value))
	}
	return lines
}

// NetworkSummaryMapper builds the overview of a capture.
type NetworkSummaryMapper struct{}

// ToResponse maps the summary.
func (NetworkSummaryMapper) ToResponse(summary entities.NetworkSummary) NetworkSummaryResponse {
	response := NetworkSummaryResponse{
		Capture: captureResponse(summary.Capture), Pages: summary.Pages, Requests: summary.Requests, Failed: summary.Failed,
		ClientErrors: summary.ClientErrors, ServerErrors: summary.ServerErrors, Duration: summary.Duration, TransferBytes: summary.TransferBytes,
		ByType: countResponses(summary.ByType), ByHost: countResponses(summary.ByHost), Slowest: requestResponses(summary.Slowest),
		Anomalies: anomalyResponses(summary.Anomalies), Correlations: make([]NetworkCorrelationResponse, 0, len(summary.Correlations)),
	}
	for _, correlation := range summary.Correlations {
		response.Correlations = append(response.Correlations, NetworkCorrelationResponse{Request: correlation.Request, Header: correlation.Header, Value: correlation.Value})
	}
	return response
}

// NetworkAnomaliesResponse lists the anomalies of a capture.
type NetworkAnomaliesResponse struct {
	Capture   string                   `json:"capture"`
	Anomalies []NetworkAnomalyResponse `json:"anomalies"`
}

// Lines renders one anomaly per line, most severe first.
func (r NetworkAnomaliesResponse) Lines() []string {
	lines := []string{fmt.Sprintf("%s anomalies: %d", r.Capture, len(r.Anomalies))}
	for _, anomaly := range r.Anomalies {
		lines = append(lines, anomaly.line(), "  "+anomaly.Description)
	}
	return lines
}

// NetworkAnomaliesMapper builds the list of anomalies.
type NetworkAnomaliesMapper struct{}

// ToResponse maps the anomalies of the summary.
func (NetworkAnomaliesMapper) ToResponse(summary entities.NetworkSummary) NetworkAnomaliesResponse {
	return NetworkAnomaliesResponse{Capture: summary.Capture.ID, Anomalies: anomalyResponses(summary.Anomalies)}
}

// NetworkSelectionResponse is the requests a query selected.
type NetworkSelectionResponse struct {
	Capture  string                   `json:"capture"`
	Origin   string                   `json:"origin,omitempty"`
	Requests []NetworkRequestResponse `json:"requests"`
}

// Lines renders one request per line.
func (r NetworkSelectionResponse) Lines() []string {
	lines := []string{fmt.Sprintf("%s requests: %d", r.Capture, len(r.Requests))}
	for _, request := range r.Requests {
		lines = append(lines, request.line())
	}
	return lines
}

// NetworkSelectionMapper builds the output of a query.
type NetworkSelectionMapper struct{}

// ToResponse maps the selection.
func (NetworkSelectionMapper) ToResponse(record entities.NetworkCaptureRecord, origin string, requests []entities.NetworkRequest) NetworkSelectionResponse {
	return NetworkSelectionResponse{Capture: record.ID, Origin: origin, Requests: requestResponses(requests)}
}

// NetworkPairResponse is a header, cookie, query parameter or form field.
type NetworkPairResponse struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// NetworkBodyResponse is a sanitized body.
type NetworkBodyResponse struct {
	MimeType  string                `json:"mime_type,omitempty"`
	Size      int64                 `json:"size_bytes"`
	Text      string                `json:"text,omitempty"`
	Params    []NetworkPairResponse `json:"params,omitempty"`
	Truncated bool                  `json:"truncated"`
}

// NetworkTimingsResponse is the time of each phase, in milliseconds; -1 means not measured.
type NetworkTimingsResponse struct {
	Blocked float64 `json:"blocked"`
	DNS     float64 `json:"dns"`
	Connect float64 `json:"connect"`
	SSL     float64 `json:"ssl"`
	Send    float64 `json:"send"`
	Wait    float64 `json:"wait"`
	Receive float64 `json:"receive"`
}

// NetworkRequestDetailResponse is one request with everything the capture kept of it.
type NetworkRequestDetailResponse struct {
	Request         NetworkRequestResponse `json:"request"`
	Page            string                 `json:"page,omitempty"`
	StartedAt       string                 `json:"started_at"`
	HTTPVersion     string                 `json:"http_version"`
	StatusText      string                 `json:"status_text"`
	RedirectURL     string                 `json:"redirect_url,omitempty"`
	ServerAddress   string                 `json:"server_address,omitempty"`
	RequestHeaders  []NetworkPairResponse  `json:"request_headers"`
	RequestCookies  []NetworkPairResponse  `json:"request_cookies"`
	Query           []NetworkPairResponse  `json:"query"`
	RequestBody     NetworkBodyResponse    `json:"request_body"`
	ResponseHeaders []NetworkPairResponse  `json:"response_headers"`
	ResponseCookies []NetworkPairResponse  `json:"response_cookies"`
	ResponseBody    NetworkBodyResponse    `json:"response_body"`
	Timings         NetworkTimingsResponse `json:"timings"`
}

// Lines renders the request as a block of headers and bodies.
func (r NetworkRequestDetailResponse) Lines() []string {
	lines := []string{r.Request.line(), fmt.Sprintf("started %s, %s %d %s", r.StartedAt, r.HTTPVersion, r.Request.Status, r.StatusText)}
	lines = append(lines, section("request headers", r.RequestHeaders)...)
	lines = append(lines, section("query", r.Query)...)
	lines = append(lines, bodyLines("request body", r.RequestBody)...)
	lines = append(lines, section("response headers", r.ResponseHeaders)...)
	lines = append(lines, bodyLines("response body", r.ResponseBody)...)
	timings := r.Timings
	return append(lines, fmt.Sprintf("timings: blocked %.1f dns %.1f connect %.1f ssl %.1f send %.1f wait %.1f receive %.1f", timings.Blocked, timings.DNS, timings.Connect, timings.SSL, timings.Send, timings.Wait, timings.Receive))
}

// NetworkRequestDetailMapper builds the detail of one request.
type NetworkRequestDetailMapper struct{}

// ToResponse maps the request.
func (NetworkRequestDetailMapper) ToResponse(request entities.NetworkRequest) NetworkRequestDetailResponse {
	timings := request.Timings
	return NetworkRequestDetailResponse{
		Request: requestResponse(request), Page: request.Page, StartedAt: request.StartedAt, HTTPVersion: request.HTTPVersion,
		StatusText: request.StatusText, RedirectURL: request.RedirectURL, ServerAddress: request.ServerAddress,
		RequestHeaders: pairResponses(request.RequestHeaders), RequestCookies: pairResponses(request.RequestCookies), Query: pairResponses(request.Query),
		RequestBody: bodyResponse(request.RequestBody), ResponseHeaders: pairResponses(request.ResponseHeaders),
		ResponseCookies: pairResponses(request.ResponseCookies), ResponseBody: bodyResponse(request.ResponseBody),
		Timings: NetworkTimingsResponse{Blocked: timings.Blocked, DNS: timings.DNS, Connect: timings.Connect, SSL: timings.SSL, Send: timings.Send, Wait: timings.Wait, Receive: timings.Receive},
	}
}

// NetworkWaterfallEntryResponse is one bar of the waterfall.
type NetworkWaterfallEntryResponse struct {
	Request NetworkRequestResponse `json:"request"`
	Offset  int                    `json:"offset"`
	Width   int                    `json:"width"`
}

// NetworkWaterfallResponse is the timeline of a capture.
type NetworkWaterfallResponse struct {
	Capture  string                          `json:"capture"`
	Duration float64                         `json:"duration_ms"`
	Entries  []NetworkWaterfallEntryResponse `json:"entries"`
}

// Lines renders the waterfall as bars scaled to the duration of the capture.
func (r NetworkWaterfallResponse) Lines() []string {
	lines := []string{fmt.Sprintf("%s waterfall over %.0f ms, %d requests", r.Capture, r.Duration, len(r.Entries))}
	for _, entry := range r.Entries {
		bar := strings.Repeat(waterfallSpace, entry.Offset) + strings.Repeat(waterfallMark, entry.Width) + strings.Repeat(waterfallSpace, max(0, waterfallWidth-entry.Offset-entry.Width))
		lines = append(lines, fmt.Sprintf("%-8s |%s| %8.1f ms %-6s %s", entry.Request.ID, bar, entry.Request.Duration, entry.Request.Method, entry.Request.URL))
	}
	return lines
}

// NetworkWaterfallMapper builds the waterfall of a capture.
type NetworkWaterfallMapper struct{}

// ToResponse maps the requests into bars of a fixed width.
func (NetworkWaterfallMapper) ToResponse(record entities.NetworkCaptureRecord, capture entities.NetworkCapture, duration float64) NetworkWaterfallResponse {
	response := NetworkWaterfallResponse{Capture: record.ID, Duration: duration, Entries: make([]NetworkWaterfallEntryResponse, 0, len(capture.Requests))}
	scale := float64(waterfallWidth) / max(duration, 1)
	for _, request := range capture.Requests {
		offset := min(waterfallWidth-1, int(request.StartOffset*scale))
		width := min(waterfallWidth-offset, max(1, int(request.Duration*scale)))
		response.Entries = append(response.Entries, NetworkWaterfallEntryResponse{Request: requestResponse(request), Offset: offset, Width: width})
	}
	return response
}

// NetworkEndpointResponse is how one endpoint changed between two captures.
type NetworkEndpointResponse struct {
	Endpoint       string  `json:"endpoint"`
	BeforeCount    int     `json:"before_count"`
	AfterCount     int     `json:"after_count"`
	BeforeStatuses []int   `json:"before_statuses"`
	AfterStatuses  []int   `json:"after_statuses"`
	BeforeDuration float64 `json:"before_average_ms"`
	AfterDuration  float64 `json:"after_average_ms"`
}

// NetworkComparisonResponse tells how a capture after a change differs from one before it.
type NetworkComparisonResponse struct {
	Before          NetworkCaptureResponse    `json:"before"`
	After           NetworkCaptureResponse    `json:"after"`
	RequestsChange  float64                   `json:"requests_change_percent"`
	DurationChange  float64                   `json:"duration_change_percent"`
	TransferChange  float64                   `json:"transfer_change_percent"`
	ErrorsBefore    int                       `json:"errors_before"`
	ErrorsAfter     int                       `json:"errors_after"`
	AnomaliesFixed  []string                  `json:"anomalies_fixed"`
	AnomaliesNew    []string                  `json:"anomalies_new"`
	AnomaliesStayed []string                  `json:"anomalies_stayed"`
	Endpoints       []NetworkEndpointResponse `json:"endpoints"`
}

// Lines renders the comparison, the changed endpoints only.
func (r NetworkComparisonResponse) Lines() []string {
	lines := []string{
		fmt.Sprintf("%s -> %s", r.Before.ID, r.After.ID),
		fmt.Sprintf("requests %+.1f%%, duration %+.1f%%, transfer %+.1f%%, errors %d -> %d", r.RequestsChange, r.DurationChange, r.TransferChange, r.ErrorsBefore, r.ErrorsAfter),
		"anomalies fixed: " + listOrNone(r.AnomaliesFixed), "anomalies new: " + listOrNone(r.AnomaliesNew), "anomalies stayed: " + listOrNone(r.AnomaliesStayed),
	}
	for _, endpoint := range r.Endpoints {
		if endpoint.BeforeCount == endpoint.AfterCount && fmt.Sprint(endpoint.BeforeStatuses) == fmt.Sprint(endpoint.AfterStatuses) {
			continue
		}
		lines = append(lines, fmt.Sprintf("  %s: %d %v -> %d %v", endpoint.Endpoint, endpoint.BeforeCount, endpoint.BeforeStatuses, endpoint.AfterCount, endpoint.AfterStatuses))
	}
	return lines
}

// NetworkComparisonMapper builds the comparison of two captures.
type NetworkComparisonMapper struct{}

// ToResponse maps the comparison.
func (NetworkComparisonMapper) ToResponse(comparison entities.NetworkComparison) NetworkComparisonResponse {
	response := NetworkComparisonResponse{
		Before: captureResponse(comparison.Before.Capture), After: captureResponse(comparison.After.Capture),
		RequestsChange: comparison.RequestsChange, DurationChange: comparison.DurationChange, TransferChange: comparison.TransferChange,
		ErrorsBefore: comparison.ErrorsBefore, ErrorsAfter: comparison.ErrorsAfter,
		AnomaliesFixed: append([]string{}, comparison.AnomaliesFixed...), AnomaliesNew: append([]string{}, comparison.AnomaliesNew...),
		AnomaliesStayed: append([]string{}, comparison.AnomaliesStayed...), Endpoints: make([]NetworkEndpointResponse, 0, len(comparison.Endpoints)),
	}
	for _, endpoint := range comparison.Endpoints {
		response.Endpoints = append(response.Endpoints, NetworkEndpointResponse{Endpoint: endpoint.Endpoint, BeforeCount: endpoint.BeforeCount, AfterCount: endpoint.AfterCount, BeforeStatuses: nonNilInts(endpoint.BeforeStatuses), AfterStatuses: nonNilInts(endpoint.AfterStatuses), BeforeDuration: endpoint.BeforeDuration, AfterDuration: endpoint.AfterDuration})
	}
	return response
}

// NetworkReportResponse is a Markdown report of a capture, safe to attach to a pull request.
type NetworkReportResponse struct {
	Capture  string `json:"capture"`
	Markdown string `json:"markdown"`
}

// Lines renders the report.
func (r NetworkReportResponse) Lines() []string {
	return strings.Split(r.Markdown, "\n")
}

// NetworkReportMapper builds the report of a capture.
type NetworkReportMapper struct{}

// ToResponse writes the report from the summary.
func (NetworkReportMapper) ToResponse(summary entities.NetworkSummary) NetworkReportResponse {
	builder := &strings.Builder{}
	record := summary.Capture
	fmt.Fprintf(builder, "# Network report %s\n\n", record.ID)
	fmt.Fprintf(builder, "Source `%s`, imported %s, %d values redacted on import.\n\n", record.Source, record.ImportedAt, record.Redactions)
	fmt.Fprintf(builder, "| Requests | Failed | 4xx | 5xx | Duration | Transfer |\n|---|---|---|---|---|---|\n| %d | %d | %d | %d | %.0f ms | %d bytes |\n\n", summary.Requests, summary.Failed, summary.ClientErrors, summary.ServerErrors, summary.Duration, summary.TransferBytes)
	fmt.Fprintf(builder, "## Anomalies (%d)\n\n", len(summary.Anomalies))
	for _, anomaly := range summary.Anomalies {
		fmt.Fprintf(builder, "- **%s** `%s` on %s: %s\n", anomaly.Severity, anomaly.Rule, strings.Join(sample(anomaly.Requests), ", "), anomaly.Description)
	}
	builder.WriteString("\n## Slowest requests\n\n| Request | Method | Status | Duration | Address |\n|---|---|---|---|---|\n")
	for _, request := range summary.Slowest {
		fmt.Fprintf(builder, "| %s | %s | %d | %.1f ms | `%s` |\n", request.ID, request.Method, request.Status, request.Duration, request.URL)
	}
	return NetworkReportResponse{Capture: record.ID, Markdown: strings.TrimRight(builder.String(), "\n")}
}

// NetworkReplayResponse is a Playwright fixture that serves a capture instead of the network.
type NetworkReplayResponse struct {
	Capture string `json:"capture"`
	Path    string `json:"path"`
	Pattern string `json:"pattern"`
	Snippet string `json:"snippet"`
}

// Lines renders the snippet.
func (r NetworkReplayResponse) Lines() []string {
	return strings.Split(r.Snippet, "\n")
}

// NetworkReplayMapper builds the replay snippet. The capture is served offline: a request it
// does not hold is aborted and the archive is never updated, so replay sends nothing out.
type NetworkReplayMapper struct{}

// ToResponse writes the snippet.
func (NetworkReplayMapper) ToResponse(record entities.NetworkCaptureRecord, pattern string) NetworkReplayResponse {
	if pattern == "" {
		pattern = replayPattern
	}
	path, _ := json.Marshal(record.Path)
	quoted, _ := json.Marshal(pattern)
	snippet := strings.Join([]string{
		"// Replays " + record.ID + " offline: unknown requests are aborted and the archive is not updated.",
		"await page.routeFromHAR(" + string(path) + ", { url: " + string(quoted) + ", notFound: 'abort', update: false });",
	}, "\n")
	return NetworkReplayResponse{Capture: record.ID, Path: record.Path, Pattern: pattern, Snippet: snippet}
}

// NetworkRemovedResponse confirms a removal.
type NetworkRemovedResponse struct {
	Removed string `json:"removed"`
}

// Lines renders the confirmation.
func (r NetworkRemovedResponse) Lines() []string { return []string{"removed " + r.Removed} }

// NetworkRemovedMapper builds the confirmation of a removal.
type NetworkRemovedMapper struct{}

// ToResponse maps the identifier.
func (NetworkRemovedMapper) ToResponse(id string) NetworkRemovedResponse {
	return NetworkRemovedResponse{Removed: id}
}

func countResponses(values map[string]int) []NetworkCountResponse {
	converted := make([]NetworkCountResponse, 0, len(values))
	for name, count := range values {
		converted = append(converted, NetworkCountResponse{Name: name, Count: count})
	}
	sort.Slice(converted, func(left int, right int) bool {
		if converted[left].Count != converted[right].Count {
			return converted[left].Count > converted[right].Count
		}
		return converted[left].Name < converted[right].Name
	})
	return converted
}

func counts(values []NetworkCountResponse) string {
	parts := make([]string, 0, len(values))
	for _, value := range values {
		parts = append(parts, fmt.Sprintf("%s %d", value.Name, value.Count))
	}
	return listOrNone(parts)
}

func pairResponses(pairs []entities.NetworkHeader) []NetworkPairResponse {
	converted := make([]NetworkPairResponse, 0, len(pairs))
	for _, pair := range pairs {
		converted = append(converted, NetworkPairResponse{Name: pair.Name, Value: pair.Value})
	}
	return converted
}

func bodyResponse(body entities.NetworkBody) NetworkBodyResponse {
	return NetworkBodyResponse{MimeType: body.MimeType, Size: body.Size, Text: body.Text, Params: pairResponses(body.Params), Truncated: body.Truncated}
}

func section(title string, pairs []NetworkPairResponse) []string {
	lines := []string{title + ":"}
	for _, pair := range pairs {
		lines = append(lines, "  "+pair.Name+": "+pair.Value)
	}
	return lines
}

func bodyLines(title string, body NetworkBodyResponse) []string {
	if body.Text == "" {
		return []string{fmt.Sprintf("%s: %s, %d bytes, not kept", title, body.MimeType, body.Size)}
	}
	suffix := ""
	if body.Truncated {
		suffix = " (truncated)"
	}
	return []string{fmt.Sprintf("%s: %s, %d bytes%s", title, body.MimeType, body.Size, suffix), body.Text}
}

func sample(identifiers []string) []string {
	if len(identifiers) <= reportSampleSize {
		return identifiers
	}
	return append(append([]string{}, identifiers[:reportSampleSize]...), fmt.Sprintf("and %d more", len(identifiers)-reportSampleSize))
}

func listOrNone(values []string) string {
	if len(values) == 0 {
		return "none"
	}
	return strings.Join(values, ", ")
}

func nonNilInts(values []int) []int {
	return append([]int{}, values...)
}
