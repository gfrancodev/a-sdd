package entities

// NetworkHeader is one header or one name and value pair of a request or a response.
type NetworkHeader struct {
	Name  string
	Value string
}

// NetworkTimings are the phases of a request in milliseconds. A phase that does not apply is -1.
type NetworkTimings struct {
	Blocked float64
	DNS     float64
	Connect float64
	SSL     float64
	Send    float64
	Wait    float64
	Receive float64
}

// NetworkBody is the body of a request or a response after sanitization.
type NetworkBody struct {
	MimeType  string
	Text      string
	Encoding  string
	Size      int64
	Params    []NetworkHeader
	Truncated bool
}

// NetworkRequest is one exchange of a capture: what was sent, what came back and when.
type NetworkRequest struct {
	ID              string
	Index           int
	Page            string
	StartedAt       string
	StartOffset     float64
	Duration        float64
	Method          string
	URL             string
	HTTPVersion     string
	RequestHeaders  []NetworkHeader
	RequestCookies  []NetworkHeader
	Query           []NetworkHeader
	RequestBody     NetworkBody
	RequestSize     int64
	Status          int
	StatusText      string
	ResponseHeaders []NetworkHeader
	ResponseCookies []NetworkHeader
	ResponseBody    NetworkBody
	ResponseSize    int64
	RedirectURL     string
	ResourceType    string
	ServerAddress   string
	Connection      string
	Failure         string
	Timings         NetworkTimings
}

// NetworkPage is one page a capture recorded.
type NetworkPage struct {
	ID        string
	Title     string
	StartedAt string
}

// NetworkCapture is a sanitized HTTP Archive and what the runtime knows about it.
type NetworkCapture struct {
	ID         string
	Label      string
	Demand     string
	Source     string
	ImportedAt string
	Creator    string
	Version    string
	Redactions int
	Pages      []NetworkPage
	Requests   []NetworkRequest
}

// NetworkCaptureRecord is what the store keeps beside a capture to list it without reading it.
type NetworkCaptureRecord struct {
	ID         string
	Label      string
	Demand     string
	Source     string
	ImportedAt string
	Requests   int
	Errors     int
	Redactions int
	Duration   float64
	Path       string
}

// RequestMatch is the condition of an anomaly rule over one request. A nil or empty field does
// not filter; every field that is set must hold.
type RequestMatch struct {
	Methods                []string
	StatusMinimum          *int
	StatusMaximum          *int
	Failed                 *bool
	MinimumDuration        *float64
	MinimumWait            *float64
	MinimumSize            *int64
	ResourceTypes          []string
	URLPattern             string
	ResponseHeadersAbsent  []string
	ResponseHeadersPresent []string
	ResponseBodyPattern    string
	CrossOrigin            *bool
}

// AnomalyRule is one rule of protocol/debugging/har-anomalies.xml.
type AnomalyRule struct {
	ID          string
	Category    string
	Severity    string
	Description string
	Kind        string
	Match       RequestMatch
	Minimum     int
	Methods     []string
}

// Anomaly kinds: a condition over each request, or one over the whole capture.
const (
	AnomalyKindMatch         = "match"
	AnomalyKindRepeat        = "repeat"
	AnomalyKindRedirectChain = "redirect-chain"
	AnomalyKindOverlap       = "overlap"
)

// NetworkAnomaly is a rule that matched, with the requests it points to.
type NetworkAnomaly struct {
	Rule        string
	Category    string
	Severity    string
	Description string
	Requests    []string
}

// NetworkQuery selects requests of a capture. Zero values do not filter.
type NetworkQuery struct {
	Method          string
	StatusMinimum   int
	StatusMaximum   int
	URLContains     string
	MinimumDuration float64
	ResourceType    string
	FailedOnly      bool
	Limit           int
}

// NetworkSummary is the overview of a capture.
type NetworkSummary struct {
	Capture       NetworkCaptureRecord
	Pages         int
	Requests      int
	Failed        int
	ClientErrors  int
	ServerErrors  int
	Duration      float64
	TransferBytes int64
	ByType        map[string]int
	ByHost        map[string]int
	Slowest       []NetworkRequest
	Anomalies     []NetworkAnomaly
	Correlations  []NetworkCorrelation
}

// NetworkCorrelation is an identifier a request carries that other evidence can be matched by.
type NetworkCorrelation struct {
	Request string
	Header  string
	Value   string
}

// NetworkEndpointChange is how one method and path behaved in two captures.
type NetworkEndpointChange struct {
	Endpoint       string
	BeforeCount    int
	AfterCount     int
	BeforeStatuses []int
	AfterStatuses  []int
	BeforeDuration float64
	AfterDuration  float64
}

// NetworkComparison compares a capture taken before a change with one taken after it.
type NetworkComparison struct {
	Before          NetworkSummary
	After           NetworkSummary
	RequestsChange  float64
	DurationChange  float64
	TransferChange  float64
	ErrorsBefore    int
	ErrorsAfter     int
	Endpoints       []NetworkEndpointChange
	AnomaliesFixed  []string
	AnomaliesNew    []string
	AnomaliesStayed []string
}
