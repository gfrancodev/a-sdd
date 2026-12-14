package network

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/resources"
	"github.com/gfrancodev/a-sdd/runtime/internal/infrastructure/xmlstore"
)

const (
	pageOrigin   = "https://app.example.test"
	apiOrigin    = "https://api.example.test"
	captureEpoch = "2026-12-14T10:00:00.000Z"
)

// plantedSecrets are built at run time so no scanner mistakes the fixture for a real credential.
type plantedSecrets struct {
	bearer, session, apiKey, webToken, email, queryToken, signature, password, clientSecret, addressPassword, providerToken, customSession string
}

func planted() plantedSecrets {
	return plantedSecrets{
		bearer:          "fixture" + "Bearer0000NOTREAL",
		session:         "FIXTURE" + "SESSION0000",
		apiKey:          "FIXTURE" + "APIKEY0000",
		webToken:        "ey" + "JhbGciOiJIUzI1NiJ9." + "ey" + "JzdWIiOiJmaXh0dXJlMDAwMCJ9.c2lnbmF0dXJlZml4dHVyZQ",
		email:           "fixture.person" + "@" + "example.test",
		queryToken:      "FIXTURE" + "QUERYTOKEN0000",
		signature:       "FIXTURE" + "SIGNATURE0000",
		password:        "FIXTURE" + "PASSWORD0000",
		clientSecret:    "FIXTURE" + "CLIENTSECRET0000",
		addressPassword: "FIXTURE" + "URLPASS0000",
		providerToken:   "gh" + "p_" + strings.Repeat("F", 36),
		customSession:   "FIXTURE" + "CUSTOMSESSION0000",
	}
}

func (p plantedSecrets) all() []string {
	return []string{p.bearer, p.session, p.apiKey, p.webToken, p.email, p.queryToken, p.signature, p.password, p.clientSecret, p.addressPassword, p.providerToken, p.customSession}
}

func entryAt(offset int, method string, address string, status int, resourceType string, duration float64) archiveEntry {
	started, _ := time.Parse(time.RFC3339Nano, captureEpoch)
	return archiveEntry{
		PageReference: "page_1", StartedDateTime: started.Add(time.Duration(offset) * time.Millisecond).Format(time.RFC3339Nano), Time: duration,
		Request:      archiveRequest{Method: method, URL: address, HTTPVersion: "HTTP/2", Headers: []archivePair{}, Cookies: []archivePair{}, QueryString: []archivePair{}, HeadersSize: -1, BodySize: 0},
		Response:     archiveResponse{Status: status, StatusText: "", HTTPVersion: "HTTP/2", Headers: []archivePair{{Name: "cache-control", Value: "no-store"}}, Cookies: []archivePair{}, Content: archiveContent{MimeType: "application/json", Size: 64}, HeadersSize: -1, BodySize: 64},
		Timings:      archiveTimings{Blocked: -1, DNS: -1, Connect: -1, SSL: -1, Send: 1, Wait: duration / 2, Receive: duration / 2},
		ResourceType: resourceType,
	}
}

// fixtureArchive holds every kind of secret the sanitizer removes and a request for every rule.
func fixtureArchive(secrets plantedSecrets) []byte {
	document := entryAt(0, "GET", "https://user:"+secrets.addressPassword+"@app.example.test/?utm=campaign", 200, "document", 120)
	document.Request.Headers = []archivePair{
		{Name: "Authorization", Value: "Bearer " + secrets.bearer}, {Name: "Cookie", Value: "sid=" + secrets.session},
		{Name: "X-Api-Key", Value: secrets.apiKey}, {Name: "X-Session-Id", Value: secrets.customSession}, {Name: "Accept", Value: "text/html"},
	}
	document.Request.Cookies = []archivePair{{Name: "sid", Value: secrets.session}}
	document.Response.Headers = []archivePair{{Name: "Set-Cookie", Value: "sid=" + secrets.session + "; HttpOnly"}, {Name: "X-Request-Id", Value: "req-fixture-1"}}
	document.Response.Content = archiveContent{MimeType: "text/html", Size: 90, Text: "<p>Contact " + secrets.email + " token " + secrets.providerToken + "</p>"}

	serverError := entryAt(100, "GET", apiOrigin+"/users?access_token="+secrets.queryToken+"&page=2&X-Amz-Signature="+secrets.signature, 500, "fetch", 80)
	serverError.Request.QueryString = []archivePair{{Name: "access_token", Value: secrets.queryToken}, {Name: "page", Value: "2"}, {Name: "X-Amz-Signature", Value: secrets.signature}}
	serverError.Response.Headers = []archivePair{{Name: "access-control-allow-origin", Value: pageOrigin}, {Name: "traceparent", Value: "00-fixturetrace-01"}}
	serverError.Response.Content.Text = `{"error":"boom","session":"` + secrets.webToken + `"}`

	login := entryAt(200, "POST", apiOrigin+"/login", 200, "fetch", 1500)
	login.Timings.Wait = 900
	login.Request.PostData = &archivePostData{MimeType: "application/json", Text: `{"user":"fixture","password":"` + secrets.password + `"}`}

	form := entryAt(250, "POST", pageOrigin+"/oauth/token", 200, "fetch", 40)
	form.Request.PostData = &archivePostData{MimeType: "application/x-www-form-urlencoded", Text: "grant_type=client_credentials&client_secret=" + secrets.clientSecret, Params: []archivePair{{Name: "client_secret", Value: secrets.clientSecret}}}

	notFound := entryAt(300, "GET", pageOrigin+"/missing", 404, "fetch", 20)
	unauthorized := entryAt(310, "GET", pageOrigin+"/private", 401, "fetch", 20)
	forbidden := entryAt(320, "GET", pageOrigin+"/admin", 403, "fetch", 20)
	preflight := entryAt(330, "OPTIONS", apiOrigin+"/items", 405, "preflight", 10)
	failed := entryAt(340, "GET", pageOrigin+"/offline", 0, "fetch", 5)
	failed.Response.Error = "net::ERR_CONNECTION_REFUSED"
	large := entryAt(350, "GET", pageOrigin+"/export", 200, "fetch", 200)
	large.Response.BodySize = 2 * 1024 * 1024
	script := entryAt(360, "GET", pageOrigin+"/app.js", 200, "script", 30)
	script.Response.Headers = []archivePair{}
	style := entryAt(370, "GET", pageOrigin+"/app.css", 404, "stylesheet", 30)
	graph := entryAt(380, "POST", pageOrigin+"/graphql", 200, "fetch", 30)
	graph.Response.Content.Text = `{"data":null,"errors":[{"message":"denied"}]}`
	image := entryAt(390, "GET", pageOrigin+"/logo.png", 200, "image", 30)
	image.Response.Content = archiveContent{MimeType: "image/png", Size: 12, Text: "iVBORw0KGgoAAAANSUhEUg==", Encoding: "base64"}

	entries := []archiveEntry{document, serverError, login, form, notFound, unauthorized, forbidden, preflight, failed, large, script, style, graph, image}
	for repeat := 0; repeat < 3; repeat++ {
		entries = append(entries, entryAt(400+repeat*10, "GET", pageOrigin+"/poll", 200, "fetch", 5))
	}
	redirects := []string{"/r1", "/r2", "/r3", "/final"}
	for position, location := range redirects {
		hop := entryAt(500+position*10, "GET", pageOrigin+location, 302, "document", 5)
		if position == len(redirects)-1 {
			hop.Response.Status = 200
		}
		if position < len(redirects)-1 {
			hop.Response.RedirectURL = redirects[position+1]
		}
		entries = append(entries, hop)
	}
	entries = append(entries, entryAt(600, "POST", pageOrigin+"/orders", 201, "fetch", 300), entryAt(650, "POST", pageOrigin+"/orders", 201, "fetch", 300))

	content, _ := json.Marshal(archiveDocument{Log: archiveLog{Version: "1.2", Creator: archiveCreator{Name: "fixture", Version: "1"}, Pages: []archivePage{{StartedDateTime: captureEpoch, ID: "page_1", Title: "Fixture " + secrets.email}}, Entries: entries}})
	return content
}

func sanitizer(t *testing.T) policies.NetworkSanitizer {
	t.Helper()
	firewall, invalid := policies.NewSecretFirewall([]entities.SecretPattern{{ID: "github-token", Kind: "github-token", Expression: `\b(?:gh[pousr]_[A-Za-z0-9]{36,})\b`}}, policies.NetworkRedaction)
	if len(invalid) > 0 {
		t.Fatalf("pattern did not compile: %v", invalid)
	}
	return policies.NewNetworkSanitizer(firewall)
}

func sanitizedFixture(t *testing.T) (entities.NetworkCapture, int, []byte) {
	t.Helper()
	capture, err := NewArchiveCodec().Decode(fixtureArchive(planted()))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	sanitized, redactions := sanitizer(t).Sanitize(capture)
	stored, err := NewArchiveCodec().Encode(sanitized)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	return sanitized, redactions, stored
}

func TestSanitizedCaptureHoldsNoPlantedSecret(t *testing.T) {
	_, redactions, stored := sanitizedFixture(t)
	for _, secret := range planted().all() {
		if strings.Contains(string(stored), secret) {
			t.Errorf("the stored capture still holds %q", secret[:8])
		}
	}
	if redactions < len(planted().all()) {
		t.Errorf("redactions = %d, want at least one per planted secret", redactions)
	}
	for _, kept := range []string{"req-fixture-1", "00-fixturetrace-01", "page=2", "utm=campaign", "grant_type=client_credentials", "boom", "app.example.test/"} {
		if !strings.Contains(string(stored), kept) {
			t.Errorf("sanitization removed %q, which is not a secret", kept)
		}
	}
	if strings.Contains(string(stored), "iVBORw0KGgo") {
		t.Error("a binary body was kept")
	}
}

func TestStoredCaptureIsStillAnArchive(t *testing.T) {
	sanitized, _, stored := sanitizedFixture(t)
	again, err := NewArchiveCodec().Decode(stored)
	if err != nil {
		t.Fatalf("the stored capture does not decode: %v", err)
	}
	if len(again.Requests) != len(sanitized.Requests) || again.Requests[1].Status != sanitized.Requests[1].Status {
		t.Fatalf("round trip changed the capture: %d requests, want %d", len(again.Requests), len(sanitized.Requests))
	}
}

func TestEveryAnomalyRuleFiresOnTheFixture(t *testing.T) {
	capture, _, _ := sanitizedFixture(t)
	rules, err := xmlstore.NewAnomalyRuleRepository(resources.NewEmbeddedStore()).AnomalyRules(context.Background())
	if err != nil {
		t.Fatalf("rules: %v", err)
	}
	fired := map[string][]string{}
	for _, anomaly := range (policies.NetworkAnomalyDetector{}).Detect(capture, rules) {
		fired[anomaly.Rule] = append(fired[anomaly.Rule], anomaly.Requests...)
	}
	for _, rule := range rules {
		if len(fired[rule.ID]) == 0 {
			t.Errorf("rule %s did not fire", rule.ID)
		}
	}
	if len(fired["redirect.chain"]) != 4 || len(fired["concurrency.overlapping-writes"]) != 2 || len(fired["frontend.duplicate-request"]) != 3 {
		t.Errorf("capture rules found the wrong requests: %v", fired)
	}
}

func TestAnomalyRulesStayQuietOnAHealthyCapture(t *testing.T) {
	healthy := entryAt(0, "GET", pageOrigin+"/", 200, "document", 50)
	content, _ := json.Marshal(archiveDocument{Log: archiveLog{Version: "1.2", Entries: []archiveEntry{healthy}}})
	capture, err := NewArchiveCodec().Decode(content)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	rules, _ := xmlstore.NewAnomalyRuleRepository(resources.NewEmbeddedStore()).AnomalyRules(context.Background())
	if anomalies := (policies.NetworkAnomalyDetector{}).Detect(capture, rules); len(anomalies) != 0 {
		t.Fatalf("a healthy capture raised %v", anomalies)
	}
}

func TestDecodeRefusesWhatIsNotAnArchive(t *testing.T) {
	for _, content := range []string{"not json", `{"log":{}}`, `{"log":{"version":"1.2","entries":[{"startedDateTime":"yesterday","request":{"method":"GET","url":"/"}}]}}`} {
		if _, err := NewArchiveCodec().Decode([]byte(content)); err == nil {
			t.Errorf("%q decoded", content)
		}
	}
}

func TestRepositoryStoresListsComparesAndRemoves(t *testing.T) {
	ctx := context.Background()
	repository := NewCaptureRepository(resources.NewDirectoryWorkspace(t.TempDir()), NewArchiveCodec())
	before, _, _ := sanitizedFixture(t)
	after := before
	after.Requests = append([]entities.NetworkRequest{}, before.Requests[:1]...)
	for _, capture := range []entities.NetworkCapture{before, after} {
		id, err := repository.NextID(ctx)
		if err != nil {
			t.Fatalf("next id: %v", err)
		}
		if _, err := repository.Save(ctx, capture, entities.NetworkCaptureRecord{ID: id, Source: "fixture.har", ImportedAt: captureEpoch, Requests: len(capture.Requests)}); err != nil {
			t.Fatalf("save: %v", err)
		}
	}
	records, err := repository.Records(ctx)
	if err != nil || len(records) != 2 || records[0].ID != "HAR-001" || records[1].ID != "HAR-002" {
		t.Fatalf("records = %v, %v", records, err)
	}
	loadedBefore, recordBefore, _ := repository.Capture(ctx, "HAR-001")
	loadedAfter, recordAfter, _ := repository.Capture(ctx, "HAR-002")
	rules, _ := xmlstore.NewAnomalyRuleRepository(resources.NewEmbeddedStore()).AnomalyRules(ctx)
	analysis, detector := policies.NetworkAnalysis{}, policies.NetworkAnomalyDetector{}
	comparison := analysis.Compare(analysis.Summarize(recordBefore, loadedBefore, detector.Detect(loadedBefore, rules)), loadedBefore, analysis.Summarize(recordAfter, loadedAfter, detector.Detect(loadedAfter, rules)), loadedAfter)
	if len(comparison.AnomaliesFixed) == 0 || comparison.ErrorsAfter >= comparison.ErrorsBefore || comparison.RequestsChange >= 0 {
		t.Fatalf("comparison = fixed %v, errors %d -> %d, requests %+.1f%%", comparison.AnomaliesFixed, comparison.ErrorsBefore, comparison.ErrorsAfter, comparison.RequestsChange)
	}
	if err := repository.Remove(ctx, "HAR-001"); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if _, _, err := repository.Capture(ctx, "HAR-001"); err == nil {
		t.Fatal("a removed capture still reads")
	}
}

func TestSaveKeepsTheLocalDirectoryOutOfVersionControl(t *testing.T) {
	ctx := context.Background()
	store := resources.NewDirectoryWorkspace(t.TempDir())
	capture, _, _ := sanitizedFixture(t)
	if _, err := NewCaptureRepository(store, NewArchiveCodec()).Save(ctx, capture, entities.NetworkCaptureRecord{ID: "HAR-001"}); err != nil {
		t.Fatalf("save: %v", err)
	}
	ignore, err := store.Read(ctx, localIgnorePath)
	if err != nil || !strings.Contains(string(ignore), "\n*\n") {
		t.Fatalf("local/.gitignore = %q, %v", ignore, err)
	}
}
