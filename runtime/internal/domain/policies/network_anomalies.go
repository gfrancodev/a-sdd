package policies

import (
	"net/url"
	"regexp"
	"sort"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	resourceTypeDocument = "document"
	redirectStatusFloor  = 300
	redirectStatusCeil   = 399
)

// severityRank orders anomalies from the most to the least severe.
var severityRank = map[string]int{"critical": 0, "high": 1, "medium": 2, "low": 3, "informational": 4}

// NetworkAnomalyDetector applies the anomaly rules to a sanitized capture. Every rule is
// deterministic: the same capture and rules always give the same anomalies.
type NetworkAnomalyDetector struct{}

// requestContext is what a per request condition may need beyond the request itself.
type requestContext struct {
	origin   string
	patterns map[string]*regexp.Regexp
}

type requestCondition func(match entities.RequestMatch, request entities.NetworkRequest, context requestContext) bool

// requestConditions hold one test per field of a match. A field that is not set always holds.
var requestConditions = []requestCondition{
	matchMethod, matchStatusMinimum, matchStatusMaximum, matchFailed, matchDuration, matchWait,
	matchSize, matchResourceType, matchURL, matchHeadersAbsent, matchHeadersPresent, matchBody, matchCrossOrigin,
}

type captureRule func(rule entities.AnomalyRule, capture entities.NetworkCapture, context requestContext) [][]string

// captureRules are the conditions over the whole capture, by kind.
var captureRules = map[string]captureRule{
	entities.AnomalyKindMatch:         perRequest,
	entities.AnomalyKindRepeat:        repeatedRequests,
	entities.AnomalyKindRedirectChain: redirectChains,
	entities.AnomalyKindOverlap:       overlappingRequests,
}

// Detect returns the anomalies of the capture, the most severe first.
func (NetworkAnomalyDetector) Detect(capture entities.NetworkCapture, rules []entities.AnomalyRule) []entities.NetworkAnomaly {
	context := requestContext{origin: PageOrigin(capture), patterns: compilePatterns(rules)}
	anomalies := []entities.NetworkAnomaly{}
	for _, rule := range rules {
		evaluate, known := captureRules[rule.Kind]
		if !known {
			continue
		}
		for _, group := range evaluate(rule, capture, context) {
			anomalies = append(anomalies, entities.NetworkAnomaly{Rule: rule.ID, Category: rule.Category, Severity: rule.Severity, Description: rule.Description, Requests: group})
		}
	}
	sort.SliceStable(anomalies, func(left int, right int) bool {
		return severityRank[anomalies[left].Severity] < severityRank[anomalies[right].Severity]
	})
	return anomalies
}

// CompilePattern reports whether a pattern of a rule is a valid RE2 expression.
func CompilePattern(pattern string) error {
	_, err := regexp.Compile(pattern)
	return err
}

func compilePatterns(rules []entities.AnomalyRule) map[string]*regexp.Regexp {
	patterns := map[string]*regexp.Regexp{}
	for _, rule := range rules {
		for _, pattern := range []string{rule.Match.URLPattern, rule.Match.ResponseBodyPattern} {
			compiled, err := regexp.Compile(pattern)
			if pattern != "" && err == nil {
				patterns[pattern] = compiled
			}
		}
	}
	return patterns
}

// PageOrigin is the origin of the first document of the capture, or of its first request.
func PageOrigin(capture entities.NetworkCapture) string {
	for _, request := range capture.Requests {
		if request.ResourceType == resourceTypeDocument {
			return OriginOf(request.URL)
		}
	}
	if len(capture.Requests) == 0 {
		return ""
	}
	return OriginOf(capture.Requests[0].URL)
}

// OriginOf returns scheme and host of an address, or an empty text when it has none.
func OriginOf(address string) string {
	parsed, err := url.Parse(address)
	if err != nil || parsed.Host == "" {
		return ""
	}
	return strings.ToLower(parsed.Scheme + "://" + parsed.Host)
}

// IsFailed tells whether a request never got a response.
func IsFailed(request entities.NetworkRequest) bool {
	return request.Status == 0 || request.Failure != ""
}

func perRequest(rule entities.AnomalyRule, capture entities.NetworkCapture, context requestContext) [][]string {
	matched := []string{}
	for _, request := range capture.Requests {
		if requestMatches(rule.Match, request, context) {
			matched = append(matched, request.ID)
		}
	}
	if len(matched) == 0 {
		return nil
	}
	return [][]string{matched}
}

func requestMatches(match entities.RequestMatch, request entities.NetworkRequest, context requestContext) bool {
	for _, condition := range requestConditions {
		if !condition(match, request, context) {
			return false
		}
	}
	return true
}

func matchMethod(match entities.RequestMatch, request entities.NetworkRequest, _ requestContext) bool {
	return len(match.Methods) == 0 || containsFold(match.Methods, request.Method)
}

func matchStatusMinimum(match entities.RequestMatch, request entities.NetworkRequest, _ requestContext) bool {
	return match.StatusMinimum == nil || (request.Status >= *match.StatusMinimum && !IsFailed(request))
}

func matchStatusMaximum(match entities.RequestMatch, request entities.NetworkRequest, _ requestContext) bool {
	return match.StatusMaximum == nil || (request.Status <= *match.StatusMaximum && !IsFailed(request))
}

func matchFailed(match entities.RequestMatch, request entities.NetworkRequest, _ requestContext) bool {
	return match.Failed == nil || IsFailed(request) == *match.Failed
}

func matchDuration(match entities.RequestMatch, request entities.NetworkRequest, _ requestContext) bool {
	return match.MinimumDuration == nil || request.Duration >= *match.MinimumDuration
}

func matchWait(match entities.RequestMatch, request entities.NetworkRequest, _ requestContext) bool {
	return match.MinimumWait == nil || request.Timings.Wait >= *match.MinimumWait
}

func matchSize(match entities.RequestMatch, request entities.NetworkRequest, _ requestContext) bool {
	return match.MinimumSize == nil || ResponseBytes(request) >= *match.MinimumSize
}

func matchResourceType(match entities.RequestMatch, request entities.NetworkRequest, _ requestContext) bool {
	return len(match.ResourceTypes) == 0 || containsFold(match.ResourceTypes, request.ResourceType)
}

func matchURL(match entities.RequestMatch, request entities.NetworkRequest, context requestContext) bool {
	return match.URLPattern == "" || patternMatches(context, match.URLPattern, request.URL)
}

func matchHeadersAbsent(match entities.RequestMatch, request entities.NetworkRequest, _ requestContext) bool {
	for _, name := range match.ResponseHeadersAbsent {
		if hasHeader(request.ResponseHeaders, name) {
			return false
		}
	}
	return true
}

func matchHeadersPresent(match entities.RequestMatch, request entities.NetworkRequest, _ requestContext) bool {
	for _, name := range match.ResponseHeadersPresent {
		if !hasHeader(request.ResponseHeaders, name) {
			return false
		}
	}
	return true
}

func matchBody(match entities.RequestMatch, request entities.NetworkRequest, context requestContext) bool {
	return match.ResponseBodyPattern == "" || patternMatches(context, match.ResponseBodyPattern, request.ResponseBody.Text)
}

func matchCrossOrigin(match entities.RequestMatch, request entities.NetworkRequest, context requestContext) bool {
	crossOrigin := context.origin != "" && OriginOf(request.URL) != context.origin
	return match.CrossOrigin == nil || crossOrigin == *match.CrossOrigin
}

func patternMatches(context requestContext, pattern string, text string) bool {
	compiled, known := context.patterns[pattern]
	return known && compiled.MatchString(text)
}

func repeatedRequests(rule entities.AnomalyRule, capture entities.NetworkCapture, _ requestContext) [][]string {
	groups, order := map[string][]string{}, []string{}
	for _, request := range capture.Requests {
		key := strings.ToUpper(request.Method) + " " + withoutFragment(request.URL)
		if _, seen := groups[key]; !seen {
			order = append(order, key)
		}
		groups[key] = append(groups[key], request.ID)
	}
	found := [][]string{}
	for _, key := range order {
		if len(groups[key]) >= rule.Minimum {
			found = append(found, groups[key])
		}
	}
	return found
}

func redirectChains(rule entities.AnomalyRule, capture entities.NetworkCapture, _ requestContext) [][]string {
	covered, found := map[string]bool{}, [][]string{}
	for position, request := range capture.Requests {
		if !isRedirect(request) || covered[request.ID] {
			continue
		}
		chain, loop := followChain(capture.Requests, position)
		for _, member := range chain {
			covered[member] = true
		}
		if len(chain)-1 >= rule.Minimum || loop {
			found = append(found, chain)
		}
	}
	return found
}

// followChain walks from a redirect to the request of each location, in capture order.
func followChain(requests []entities.NetworkRequest, start int) ([]string, bool) {
	chain, visited := []string{requests[start].ID}, map[string]bool{withoutFragment(requests[start].URL): true}
	current := start
	for isRedirect(requests[current]) {
		location := resolveLocation(requests[current])
		if visited[location] {
			return chain, true
		}
		next := nextRequestTo(requests, current, location)
		if next < 0 {
			return chain, false
		}
		visited[location] = true
		chain = append(chain, requests[next].ID)
		current = next
	}
	return chain, false
}

func nextRequestTo(requests []entities.NetworkRequest, after int, address string) int {
	for position := after + 1; position < len(requests); position++ {
		if withoutFragment(requests[position].URL) == address {
			return position
		}
	}
	return -1
}

func isRedirect(request entities.NetworkRequest) bool {
	return request.Status >= redirectStatusFloor && request.Status <= redirectStatusCeil && request.RedirectURL != ""
}

func resolveLocation(request entities.NetworkRequest) string {
	base, err := url.Parse(request.URL)
	if err != nil {
		return request.RedirectURL
	}
	location, err := base.Parse(request.RedirectURL)
	if err != nil {
		return request.RedirectURL
	}
	return withoutFragment(location.String())
}

func overlappingRequests(rule entities.AnomalyRule, capture entities.NetworkCapture, _ requestContext) [][]string {
	groups, order := map[string][]entities.NetworkRequest{}, []string{}
	for _, request := range capture.Requests {
		if !containsFold(rule.Methods, request.Method) {
			continue
		}
		key := strings.ToUpper(request.Method) + " " + withoutFragment(request.URL)
		if _, seen := groups[key]; !seen {
			order = append(order, key)
		}
		groups[key] = append(groups[key], request)
	}
	found := [][]string{}
	for _, key := range order {
		found = append(found, overlapsOf(groups[key])...)
	}
	return found
}

func overlapsOf(requests []entities.NetworkRequest) [][]string {
	sort.SliceStable(requests, func(left int, right int) bool { return requests[left].StartOffset < requests[right].StartOffset })
	found := [][]string{}
	for position := 1; position < len(requests); position++ {
		previous := requests[position-1]
		if requests[position].StartOffset < previous.StartOffset+previous.Duration {
			found = append(found, []string{previous.ID, requests[position].ID})
		}
	}
	return found
}

// ResponseBytes is the size of the response body, or of its content when the body size is unknown.
func ResponseBytes(request entities.NetworkRequest) int64 {
	if request.ResponseSize > 0 {
		return request.ResponseSize
	}
	return request.ResponseBody.Size
}

func hasHeader(headers []entities.NetworkHeader, name string) bool {
	for _, header := range headers {
		if strings.EqualFold(header.Name, name) {
			return true
		}
	}
	return false
}

func containsFold(values []string, wanted string) bool {
	for _, value := range values {
		if strings.EqualFold(value, wanted) {
			return true
		}
	}
	return false
}

func withoutFragment(address string) string {
	return strings.SplitN(address, "#", 2)[0]
}
