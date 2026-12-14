package policies

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	// NetworkRedaction replaces every value the sanitizer removes.
	NetworkRedaction = "[REDACTED]"
	// NetworkBodyLimit is the largest body kept after sanitization, in bytes.
	NetworkBodyLimit = 64 * 1024
	encodingBase64   = "base64"
	querySeparator   = "&"
	pairSeparator    = "="
)

// sensitiveName matches header, cookie, query, form and JSON names whose value is a credential,
// a session or a signature, whatever the value looks like.
var sensitiveName = regexp.MustCompile(`(?i)(^|[-_.])(authorization|cookie|set-cookie|token|access[-_]?token|refresh[-_]?token|id[-_]?token|secret|client[-_]?secret|password|passwd|pwd|pass|api[-_]?key|apikey|key|session|session[-_]?id|sessionid|sid|signature|sig|credential|credentials|auth|csrf|xsrf|otp|code|code[-_]?verifier|x-amz-signature|x-amz-credential|x-amz-security-token|private[-_]?key)($|[-_.])`)

// sensitiveJSONMember finds a JSON member whose name is sensitive and whose value is a string.
var sensitiveJSONMember = regexp.MustCompile(`("(?i:[A-Za-z0-9_.-]*(?:authorization|cookie|token|secret|password|passwd|pwd|api[-_]?key|apikey|session|signature|credential|csrf|xsrf|otp|private[-_]?key)[A-Za-z0-9_.-]*)"\s*:\s*)"(?:[^"\\]|\\.)*"`)

// sensitiveValues are shapes of secrets and personal data found inside any text.
var sensitiveValues = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(?:bearer|basic|digest|token)\s+[A-Za-z0-9._~+/=-]{8,}`),
	regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]*`),
	regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`),
}

// NetworkSanitizer removes credentials, sessions, signatures and personal data from a capture.
// It runs on import, before the capture is stored or read by anything else.
type NetworkSanitizer struct {
	firewall SecretFirewall
}

// NewNetworkSanitizer creates a sanitizer that also applies the secret patterns of the protocol.
func NewNetworkSanitizer(firewall SecretFirewall) NetworkSanitizer {
	return NetworkSanitizer{firewall: firewall}
}

// redactionCounter counts what one sanitization removed.
type redactionCounter struct {
	count int
}

// Sanitize returns the capture without sensitive values and how many it removed.
func (s NetworkSanitizer) Sanitize(capture entities.NetworkCapture) (entities.NetworkCapture, int) {
	counter := &redactionCounter{}
	for position := range capture.Pages {
		capture.Pages[position].Title = s.text(counter, s.address(counter, capture.Pages[position].Title))
	}
	for position := range capture.Requests {
		capture.Requests[position] = s.request(counter, capture.Requests[position])
	}
	return capture, counter.count
}

func (s NetworkSanitizer) request(counter *redactionCounter, request entities.NetworkRequest) entities.NetworkRequest {
	request.URL = s.text(counter, s.address(counter, request.URL))
	request.RedirectURL = s.text(counter, s.address(counter, request.RedirectURL))
	request.RequestHeaders = s.pairs(counter, request.RequestHeaders)
	request.ResponseHeaders = s.pairs(counter, request.ResponseHeaders)
	request.Query = s.pairs(counter, request.Query)
	request.RequestCookies = s.cookies(counter, request.RequestCookies)
	request.ResponseCookies = s.cookies(counter, request.ResponseCookies)
	request.RequestBody = s.body(counter, request.RequestBody)
	request.ResponseBody = s.body(counter, request.ResponseBody)
	request.Failure = s.text(counter, request.Failure)
	return request
}

func (s NetworkSanitizer) pairs(counter *redactionCounter, pairs []entities.NetworkHeader) []entities.NetworkHeader {
	sanitized := make([]entities.NetworkHeader, 0, len(pairs))
	for _, pair := range pairs {
		sanitized = append(sanitized, entities.NetworkHeader{Name: pair.Name, Value: s.value(counter, pair.Name, pair.Value)})
	}
	return sanitized
}

func (s NetworkSanitizer) cookies(counter *redactionCounter, cookies []entities.NetworkHeader) []entities.NetworkHeader {
	sanitized := make([]entities.NetworkHeader, 0, len(cookies))
	for _, cookie := range cookies {
		counter.count += boolCount(cookie.Value != "")
		sanitized = append(sanitized, entities.NetworkHeader{Name: cookie.Name, Value: NetworkRedaction})
	}
	return sanitized
}

// value redacts the whole value of a sensitive name and the sensitive shapes of any other.
func (s NetworkSanitizer) value(counter *redactionCounter, name string, value string) string {
	if value != "" && sensitiveName.MatchString(name) {
		counter.count++
		return NetworkRedaction
	}
	return s.text(counter, value)
}

func (s NetworkSanitizer) body(counter *redactionCounter, body entities.NetworkBody) entities.NetworkBody {
	body.Params = s.pairs(counter, body.Params)
	if body.Encoding == encodingBase64 {
		body.Text, body.Encoding, body.Truncated = "", "", body.Text != ""
		return body
	}
	text := sensitiveJSONMember.ReplaceAllStringFunc(body.Text, func(member string) string {
		counter.count++
		return sensitiveJSONMember.ReplaceAllString(member, `$1"`+NetworkRedaction+`"`)
	})
	text = s.formFields(counter, text)
	text = s.text(counter, text)
	body.Text, body.Truncated = truncate(text)
	return body
}

// formFields redacts the sensitive fields of a body encoded as a query string.
func (s NetworkSanitizer) formFields(counter *redactionCounter, text string) string {
	if strings.ContainsAny(text, "{}<> \n") || !strings.Contains(text, pairSeparator) {
		return text
	}
	return s.query(counter, text)
}

// address drops the user information, which is a credential, and redacts the sensitive query values.
// The text patterns run after it, so an address with a password never reads as an e-mail.
func (s NetworkSanitizer) address(counter *redactionCounter, address string) string {
	parsed, err := url.Parse(address)
	if err != nil || parsed.Host == "" {
		return address
	}
	if parsed.User != nil {
		counter.count++
		parsed.User = nil
	}
	parsed.RawQuery = s.query(counter, parsed.RawQuery)
	return parsed.String()
}

// query redacts the values of sensitive names and keeps the order of the parameters.
func (s NetworkSanitizer) query(counter *redactionCounter, raw string) string {
	if raw == "" {
		return raw
	}
	parts := strings.Split(raw, querySeparator)
	for position, part := range parts {
		name, value, found := strings.Cut(part, pairSeparator)
		decoded, err := url.QueryUnescape(name)
		if err != nil {
			decoded = name
		}
		if found && value != "" && sensitiveName.MatchString(decoded) {
			counter.count++
			parts[position] = name + pairSeparator + url.QueryEscape(NetworkRedaction)
		}
	}
	return strings.Join(parts, querySeparator)
}

// Text redacts credentials and personal data from free text, such as the notes of a debug session.
func (s NetworkSanitizer) Text(text string) string {
	return s.text(&redactionCounter{}, text)
}

// text redacts the shapes of secrets and personal data inside any text.
func (s NetworkSanitizer) text(counter *redactionCounter, text string) string {
	for _, pattern := range sensitiveValues {
		text = pattern.ReplaceAllStringFunc(text, func(string) string {
			counter.count++
			return NetworkRedaction
		})
	}
	redacted := s.firewall.Redact(text)
	counter.count += boolCount(redacted != text)
	return redacted
}

func truncate(text string) (string, bool) {
	if len(text) <= NetworkBodyLimit {
		return text, false
	}
	cut := NetworkBodyLimit
	for cut > 0 && !utf8Boundary(text, cut) {
		cut--
	}
	return text[:cut], true
}

func utf8Boundary(text string, position int) bool {
	return text[position]&0xC0 != 0x80
}
