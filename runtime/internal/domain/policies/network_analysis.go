package policies

import (
	"math"
	"net/url"
	"sort"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	slowestShown      = 5
	queryDefaultLimit = 50
	queryMaximumLimit = 500
	clientErrorFloor  = 400
	serverErrorFloor  = 500
	serverErrorCeil   = 599
	percentage        = 100
	unknownHost       = "unknown"
)

// correlationHeaders are the headers that carry an identifier other evidence can be matched by.
var correlationHeaders = []string{"x-request-id", "x-correlation-id", "traceparent", "x-trace-id", "x-amzn-trace-id", "x-b3-traceid", "request-id", "cf-ray"}

// NetworkAnalysis summarizes, queries and compares sanitized captures.
type NetworkAnalysis struct{}

// Summarize gives the overview of a capture with the anomalies already detected on it.
func (NetworkAnalysis) Summarize(record entities.NetworkCaptureRecord, capture entities.NetworkCapture, anomalies []entities.NetworkAnomaly) entities.NetworkSummary {
	summary := entities.NetworkSummary{Capture: record, Pages: len(capture.Pages), Requests: len(capture.Requests), ByType: map[string]int{}, ByHost: map[string]int{}, Anomalies: anomalies}
	for _, request := range capture.Requests {
		countRequest(&summary, request)
	}
	summary.Duration = CaptureDuration(capture)
	summary.Slowest = slowest(capture.Requests)
	summary.Correlations = correlations(capture.Requests)
	return summary
}

func countRequest(summary *entities.NetworkSummary, request entities.NetworkRequest) {
	summary.ByType[request.ResourceType]++
	summary.ByHost[hostOf(request.URL)]++
	summary.TransferBytes += ResponseBytes(request)
	summary.Failed += boolCount(IsFailed(request))
	summary.ClientErrors += boolCount(!IsFailed(request) && request.Status >= clientErrorFloor && request.Status < serverErrorFloor)
	summary.ServerErrors += boolCount(!IsFailed(request) && request.Status >= serverErrorFloor && request.Status <= serverErrorCeil)
}

// ErrorCount is the number of requests that failed or answered with an error status.
func ErrorCount(capture entities.NetworkCapture) int {
	errors := 0
	for _, request := range capture.Requests {
		errors += boolCount(IsFailed(request) || request.Status >= clientErrorFloor)
	}
	return errors
}

// CaptureDuration is the time from the start of the first request to the end of the last one.
func CaptureDuration(capture entities.NetworkCapture) float64 {
	if len(capture.Requests) == 0 {
		return 0
	}
	start, end := math.MaxFloat64, 0.0
	for _, request := range capture.Requests {
		start = math.Min(start, request.StartOffset)
		end = math.Max(end, request.StartOffset+request.Duration)
	}
	return end - start
}

func slowest(requests []entities.NetworkRequest) []entities.NetworkRequest {
	ordered := append([]entities.NetworkRequest{}, requests...)
	sort.SliceStable(ordered, func(left int, right int) bool { return ordered[left].Duration > ordered[right].Duration })
	return ordered[:min(slowestShown, len(ordered))]
}

func correlations(requests []entities.NetworkRequest) []entities.NetworkCorrelation {
	found := []entities.NetworkCorrelation{}
	for _, request := range requests {
		for _, header := range append(append([]entities.NetworkHeader{}, request.RequestHeaders...), request.ResponseHeaders...) {
			if containsFold(correlationHeaders, header.Name) && header.Value != "" {
				found = append(found, entities.NetworkCorrelation{Request: request.ID, Header: strings.ToLower(header.Name), Value: header.Value})
			}
		}
	}
	return found
}

// Query returns the requests that pass every filter set, in capture order, up to the limit.
func (NetworkAnalysis) Query(capture entities.NetworkCapture, query entities.NetworkQuery) []entities.NetworkRequest {
	limit := boundedLimit(query.Limit)
	selected := []entities.NetworkRequest{}
	for _, request := range capture.Requests {
		if len(selected) == limit {
			break
		}
		if requestSelected(query, request) {
			selected = append(selected, request)
		}
	}
	return selected
}

type queryFilter func(query entities.NetworkQuery, request entities.NetworkRequest) bool

var queryFilters = []queryFilter{
	func(query entities.NetworkQuery, request entities.NetworkRequest) bool {
		return query.Method == "" || strings.EqualFold(query.Method, request.Method)
	},
	func(query entities.NetworkQuery, request entities.NetworkRequest) bool {
		return query.StatusMinimum == 0 || request.Status >= query.StatusMinimum
	},
	func(query entities.NetworkQuery, request entities.NetworkRequest) bool {
		return query.StatusMaximum == 0 || request.Status <= query.StatusMaximum
	},
	func(query entities.NetworkQuery, request entities.NetworkRequest) bool {
		return query.URLContains == "" || strings.Contains(request.URL, query.URLContains)
	},
	func(query entities.NetworkQuery, request entities.NetworkRequest) bool {
		return request.Duration >= query.MinimumDuration
	},
	func(query entities.NetworkQuery, request entities.NetworkRequest) bool {
		return query.ResourceType == "" || strings.EqualFold(query.ResourceType, request.ResourceType)
	},
	func(query entities.NetworkQuery, request entities.NetworkRequest) bool {
		return !query.FailedOnly || IsFailed(request)
	},
}

func requestSelected(query entities.NetworkQuery, request entities.NetworkRequest) bool {
	for _, filter := range queryFilters {
		if !filter(query, request) {
			return false
		}
	}
	return true
}

func boundedLimit(limit int) int {
	if limit <= 0 {
		return queryDefaultLimit
	}
	return min(limit, queryMaximumLimit)
}

// Compare tells how a capture taken after a change differs from one taken before it.
func (NetworkAnalysis) Compare(before entities.NetworkSummary, beforeCapture entities.NetworkCapture, after entities.NetworkSummary, afterCapture entities.NetworkCapture) entities.NetworkComparison {
	fixed, introduced, stayed := anomalyDifference(before.Anomalies, after.Anomalies)
	return entities.NetworkComparison{
		Before: before, After: after,
		RequestsChange: change(float64(before.Requests), float64(after.Requests)),
		DurationChange: change(before.Duration, after.Duration),
		TransferChange: change(float64(before.TransferBytes), float64(after.TransferBytes)),
		ErrorsBefore:   ErrorCount(beforeCapture), ErrorsAfter: ErrorCount(afterCapture),
		Endpoints:      endpointChanges(beforeCapture, afterCapture),
		AnomaliesFixed: fixed, AnomaliesNew: introduced, AnomaliesStayed: stayed,
	}
}

func change(before float64, after float64) float64 {
	if before == 0 {
		return 0
	}
	return math.Round((after-before)/before*percentage*10) / 10
}

func anomalyDifference(before []entities.NetworkAnomaly, after []entities.NetworkAnomaly) ([]string, []string, []string) {
	beforeRules, afterRules := ruleSet(before), ruleSet(after)
	fixed, introduced, stayed := []string{}, []string{}, []string{}
	for _, rule := range sortedKeys(beforeRules) {
		fixed, stayed = classify(afterRules[rule], rule, fixed, stayed)
	}
	for _, rule := range sortedKeys(afterRules) {
		if !beforeRules[rule] {
			introduced = append(introduced, rule)
		}
	}
	return fixed, introduced, stayed
}

func classify(present bool, rule string, fixed []string, stayed []string) ([]string, []string) {
	if present {
		return fixed, append(stayed, rule)
	}
	return append(fixed, rule), stayed
}

func ruleSet(anomalies []entities.NetworkAnomaly) map[string]bool {
	rules := map[string]bool{}
	for _, anomaly := range anomalies {
		rules[anomaly.Rule] = true
	}
	return rules
}

func sortedKeys(values map[string]bool) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

type endpointObservation struct {
	count    int
	statuses []int
	duration float64
}

func endpointChanges(before entities.NetworkCapture, after entities.NetworkCapture) []entities.NetworkEndpointChange {
	beforeEndpoints, afterEndpoints := observeEndpoints(before), observeEndpoints(after)
	keys := map[string]bool{}
	for key := range beforeEndpoints {
		keys[key] = true
	}
	for key := range afterEndpoints {
		keys[key] = true
	}
	changes := []entities.NetworkEndpointChange{}
	for _, key := range sortedKeys(keys) {
		previous, current := beforeEndpoints[key], afterEndpoints[key]
		changes = append(changes, entities.NetworkEndpointChange{
			Endpoint: key, BeforeCount: previous.count, AfterCount: current.count,
			BeforeStatuses: previous.statuses, AfterStatuses: current.statuses,
			BeforeDuration: average(previous), AfterDuration: average(current),
		})
	}
	return changes
}

func observeEndpoints(capture entities.NetworkCapture) map[string]endpointObservation {
	observed := map[string]endpointObservation{}
	for _, request := range capture.Requests {
		key := EndpointOf(request)
		current := observed[key]
		current.count++
		current.statuses = appendDistinct(current.statuses, request.Status)
		current.duration += request.Duration
		observed[key] = current
	}
	return observed
}

// EndpointOf names a request by its method, host and path, without query or fragment.
func EndpointOf(request entities.NetworkRequest) string {
	parsed, err := url.Parse(request.URL)
	if err != nil {
		return strings.ToUpper(request.Method) + " " + request.URL
	}
	return strings.ToUpper(request.Method) + " " + parsed.Host + parsed.Path
}

func average(observation endpointObservation) float64 {
	if observation.count == 0 {
		return 0
	}
	return math.Round(observation.duration/float64(observation.count)*10) / 10
}

func appendDistinct(values []int, value int) []int {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}

func hostOf(address string) string {
	parsed, err := url.Parse(address)
	if err != nil || parsed.Host == "" {
		return unknownHost
	}
	return parsed.Host
}

func boolCount(value bool) int {
	if value {
		return 1
	}
	return 0
}
