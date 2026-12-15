// Package discovery holds the use cases that recognize what already exists on the machine,
// in the harness and in the project, and what follows from it: init, doctor and drift.
package discovery

import (
	"bytes"
	"context"
	"encoding/json"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	versionTimeout       = 5 * time.Second
	contentLimit         = entities.DiscoveryContentLimit
	globEvidenceLimit    = 3
	valueEvidenceLimit   = 120
	versionEvidenceLimit = 64
	cacheSeparator       = "\x1f"
	homeDisplayPrefix    = "~/"
	homeDisplayMarker    = "~"
	pointerSeparator     = "/"
	pointerSlashEscape   = "~1"
	pointerTildeEscape   = "~0"
	jsonObjectOpening    = '{'
	jsonListOpening      = '['
	jsonTextOpening      = '"'
	truncationMark       = "..."

	evidenceOnSearchPath = "found on the search path"
	evidenceFileExists   = "the file exists"
	evidenceDirectory    = "the directory exists"
	evidenceGlob         = "matches the pattern "
	evidenceText         = "its content matches the pattern "
	evidencePointerSet   = " is set"
	evidencePointerValue = " = "
	evidenceVariable     = "the environment variable "
	evidenceVariableSet  = " is set"
	evidenceVersion      = "version "
	evidenceReportedBy   = " reported by "
)

// versionEnvironment keeps a version command from downloading or updating anything: a
// toolchain pinned by the project, a package manager shim or an update notice.
var versionEnvironment = []string{
	"GOTOOLCHAIN=local",
	"COREPACK_ENABLE_NETWORK=0",
	"COREPACK_ENABLE_DOWNLOAD_PROMPT=0",
	"RUSTUP_AUTO_INSTALL=0",
	"UV_PYTHON_DOWNLOADS=never",
	"UV_OFFLINE=1",
	"PIP_DISABLE_PIP_VERSION_CHECK=1",
	"NPM_CONFIG_UPDATE_NOTIFIER=false",
	"NO_UPDATE_NOTIFIER=1",
	"DOTNET_CLI_TELEMETRY_OPTOUT=1",
	"DOTNET_NOLOGO=1",
	"DOTNET_SKIP_FIRST_TIME_EXPERIENCE=1",
	"HOMEBREW_NO_AUTO_UPDATE=1",
}

// detectorHit is what one matcher observed.
type detectorHit struct {
	held    bool
	sources []entities.DiscoverySource
}

// detectorContent is the cached start of one file.
type detectorContent struct {
	content []byte
	read    bool
}

// DetectorEngine evaluates declarative detectors. It reads files through the inspector of
// the scope of each detector, looks for executables on the search path and runs a version
// command only when a matching detector declares one. It keeps a cache per process and is
// not safe for concurrent use.
type DetectorEngine struct {
	runner      interfaces.ProcessRunner
	environment interfaces.DiscoveryEnvironment
	inspectors  map[entities.DiscoveryScope]interfaces.DiscoveryInspector
	directory   string
	probing     bool
	expressions map[string]*regexp.Regexp
	contents    map[string]detectorContent
	versions    map[string]string
	located     map[string]bool
}

// NewDetectorEngine creates the engine. The directory is where version commands run, away
// from the project, so that nothing the project pins is fetched.
func NewDetectorEngine(runner interfaces.ProcessRunner, environment interfaces.DiscoveryEnvironment, inspectors map[entities.DiscoveryScope]interfaces.DiscoveryInspector, directory string) *DetectorEngine {
	return &DetectorEngine{runner: runner, environment: environment, inspectors: inspectors, directory: directory, probing: true, expressions: map[string]*regexp.Regexp{}, contents: map[string]detectorContent{}, versions: map[string]string{}, located: map[string]bool{}}
}

// WithoutVersions returns the engine with version commands turned off: an executable on the
// search path still matches, and no process is started.
func (e *DetectorEngine) WithoutVersions() *DetectorEngine {
	e.probing = false
	return e
}

// Evaluate returns the detectors that match, in the order they were given, with the
// evidence of every matcher that held. Text read from the machine passes the firewall.
func (e *DetectorEngine) Evaluate(ctx context.Context, detectors []entities.DiscoveryDetector, firewall policies.SecretFirewall) []entities.DiscoveryMatch {
	matches := []entities.DiscoveryMatch{}
	for _, detector := range detectors {
		if ctx.Err() != nil {
			return matches
		}
		match, matched := e.evaluate(ctx, detector, firewall)
		if matched {
			matches = append(matches, match)
		}
	}
	return matches
}

func (e *DetectorEngine) evaluate(ctx context.Context, detector entities.DiscoveryDetector, firewall policies.SecretFirewall) (entities.DiscoveryMatch, bool) {
	observers := map[string]func(context.Context, entities.DiscoveryScope, entities.DiscoveryMatcher, policies.SecretFirewall) detectorHit{
		entities.DiscoveryMatcherExecutable:  e.executable,
		entities.DiscoveryMatcherFile:        e.file,
		entities.DiscoveryMatcherDirectory:   e.directoryExists,
		entities.DiscoveryMatcherGlob:        e.globMatches,
		entities.DiscoveryMatcherJSONValue:   e.jsonValue,
		entities.DiscoveryMatcherTextMatch:   e.textMatch,
		entities.DiscoveryMatcherEnvironment: e.variable,
	}
	held, sources, probes := 0, []entities.DiscoverySource{}, []entities.DiscoveryMatcher{}
	for _, matcher := range detector.Matchers {
		observe, known := observers[matcher.Kind]
		if !known {
			continue
		}
		hit := observe(ctx, detector.Scope, matcher, firewall)
		if !hit.held {
			continue
		}
		held++
		sources = append(sources, hit.sources...)
		if matcher.ProbesVersion() {
			probes = append(probes, matcher)
		}
	}
	modes := map[string]bool{
		entities.DiscoveryModeAll: held > 0 && held == len(detector.Matchers),
		entities.DiscoveryModeAny: held > 0,
	}
	if !modes[detector.Mode] {
		return entities.DiscoveryMatch{}, false
	}
	match := entities.DiscoveryMatch{Detector: detector, Sources: sources}
	for _, probe := range probes {
		version := e.version(ctx, probe, firewall)
		if version == "" {
			continue
		}
		match.Version = version
		match.Sources = append(match.Sources, entities.DiscoverySource{Executable: probe.Name, Text: evidenceVersion + version + evidenceReportedBy + probe.Name + " " + probe.VersionArgument})
		break
	}
	return match, true
}

func (e *DetectorEngine) executable(_ context.Context, _ entities.DiscoveryScope, matcher entities.DiscoveryMatcher, _ policies.SecretFirewall) detectorHit {
	available, known := e.located[matcher.Name]
	if !known {
		available = e.runner.Available(matcher.Name)
		e.located[matcher.Name] = available
	}
	return detectorHit{held: available, sources: []entities.DiscoverySource{{Executable: matcher.Name, Text: evidenceOnSearchPath}}}
}

func (e *DetectorEngine) file(ctx context.Context, scope entities.DiscoveryScope, matcher entities.DiscoveryMatcher, _ policies.SecretFirewall) detectorHit {
	inspector, known := e.inspectors[scope]
	return detectorHit{held: known && inspector.File(ctx, matcher.Path), sources: []entities.DiscoverySource{{Path: e.display(scope, matcher.Path), Text: evidenceFileExists}}}
}

func (e *DetectorEngine) directoryExists(ctx context.Context, scope entities.DiscoveryScope, matcher entities.DiscoveryMatcher, _ policies.SecretFirewall) detectorHit {
	inspector, known := e.inspectors[scope]
	return detectorHit{held: known && inspector.Directory(ctx, matcher.Path), sources: []entities.DiscoverySource{{Path: e.display(scope, matcher.Path), Text: evidenceDirectory}}}
}

func (e *DetectorEngine) globMatches(ctx context.Context, scope entities.DiscoveryScope, matcher entities.DiscoveryMatcher, _ policies.SecretFirewall) detectorHit {
	inspector, known := e.inspectors[scope]
	if !known {
		return detectorHit{}
	}
	hit := detectorHit{}
	for _, found := range inspector.Matches(ctx, matcher.Pattern, globEvidenceLimit) {
		hit.held = true
		hit.sources = append(hit.sources, entities.DiscoverySource{Path: e.display(scope, found), Text: evidenceGlob + matcher.Pattern})
	}
	return hit
}

func (e *DetectorEngine) jsonValue(ctx context.Context, scope entities.DiscoveryScope, matcher entities.DiscoveryMatcher, firewall policies.SecretFirewall) detectorHit {
	content, read := e.content(ctx, scope, matcher.Path)
	if !read {
		return detectorHit{}
	}
	value, found := e.pointerValue(content, matcher.Pointer)
	if !found {
		return detectorHit{}
	}
	source := entities.DiscoverySource{Path: e.display(scope, matcher.Path), Text: matcher.Pointer + evidencePointerSet}
	if matcher.Pattern == "" && matcher.NotPattern == "" {
		return detectorHit{held: true, sources: []entities.DiscoverySource{source}}
	}
	text, isText := e.text(value)
	if !isText || !e.accepts(matcher.Pattern, text, true) || e.accepts(matcher.NotPattern, text, false) {
		return detectorHit{}
	}
	source.Text = matcher.Pointer + evidencePointerValue + e.shorten(firewall.Redact(text), valueEvidenceLimit)
	return detectorHit{held: true, sources: []entities.DiscoverySource{source}}
}

func (e *DetectorEngine) textMatch(ctx context.Context, scope entities.DiscoveryScope, matcher entities.DiscoveryMatcher, _ policies.SecretFirewall) detectorHit {
	content, read := e.content(ctx, scope, matcher.Path)
	expression, compiled := e.expression(matcher.Pattern)
	if !read || !compiled || !expression.Match(content) {
		return detectorHit{}
	}
	return detectorHit{held: true, sources: []entities.DiscoverySource{{Path: e.display(scope, matcher.Path), Text: evidenceText + matcher.Pattern}}}
}

func (e *DetectorEngine) variable(_ context.Context, _ entities.DiscoveryScope, matcher entities.DiscoveryMatcher, _ policies.SecretFirewall) detectorHit {
	return detectorHit{held: e.environment.Defined(matcher.Name), sources: []entities.DiscoverySource{{Text: evidenceVariable + matcher.Name + evidenceVariableSet}}}
}

// accepts reports whether a text matches a pattern; an empty pattern answers with the given
// default, so that a missing pattern never rejects and a missing exclusion never excludes.
func (e *DetectorEngine) accepts(pattern string, text string, whenEmpty bool) bool {
	if pattern == "" {
		return whenEmpty
	}
	expression, compiled := e.expression(pattern)
	return compiled && expression.MatchString(text)
}

func (e *DetectorEngine) version(ctx context.Context, matcher entities.DiscoveryMatcher, firewall policies.SecretFirewall) string {
	if !e.probing {
		return ""
	}
	key := strings.Join([]string{matcher.Name, matcher.VersionArgument, matcher.VersionPattern}, cacheSeparator)
	if version, known := e.versions[key]; known {
		return version
	}
	e.versions[key] = e.probe(ctx, matcher, firewall)
	return e.versions[key]
}

func (e *DetectorEngine) probe(ctx context.Context, matcher entities.DiscoveryMatcher, firewall policies.SecretFirewall) string {
	expression, compiled := e.expression(matcher.VersionPattern)
	if !compiled {
		return ""
	}
	command := append([]string{matcher.Name}, strings.Fields(matcher.VersionArgument)...)
	result, err := e.runner.Run(ctx, interfaces.ProcessRequest{Command: command, Directory: e.directory, Environment: versionEnvironment, Timeout: versionTimeout})
	if err != nil {
		return ""
	}
	groups := expression.FindSubmatch(result.Output)
	if groups == nil {
		return ""
	}
	captured := groups[0]
	if len(groups) > 1 {
		captured = groups[1]
	}
	return e.shorten(firewall.Redact(strings.TrimSpace(string(captured))), versionEvidenceLimit)
}

func (e *DetectorEngine) content(ctx context.Context, scope entities.DiscoveryScope, location string) ([]byte, bool) {
	key := string(scope) + cacheSeparator + location
	if cached, known := e.contents[key]; known {
		return cached.content, cached.read
	}
	inspector, known := e.inspectors[scope]
	if !known {
		return nil, false
	}
	content, read := inspector.Content(ctx, location, contentLimit)
	e.contents[key] = detectorContent{content: content, read: read}
	return content, read
}

func (e *DetectorEngine) expression(pattern string) (*regexp.Regexp, bool) {
	if expression, known := e.expressions[pattern]; known {
		return expression, expression != nil
	}
	expression, err := regexp.Compile(pattern)
	if err != nil {
		expression = nil
	}
	e.expressions[pattern] = expression
	return expression, expression != nil
}

// pointerValue follows a JSON pointer of RFC 6901. A document that does not parse has no values.
func (e *DetectorEngine) pointerValue(content []byte, pointer string) (json.RawMessage, bool) {
	if !json.Valid(content) {
		return nil, false
	}
	current := json.RawMessage(content)
	if pointer == "" {
		return current, true
	}
	if !strings.HasPrefix(pointer, pointerSeparator) {
		return nil, false
	}
	for _, token := range strings.Split(pointer[1:], pointerSeparator) {
		token = strings.ReplaceAll(strings.ReplaceAll(token, pointerSlashEscape, pointerSeparator), pointerTildeEscape, homeDisplayMarker)
		next, found := e.member(current, token)
		if !found {
			return nil, false
		}
		current = next
	}
	return current, true
}

func (e *DetectorEngine) member(current json.RawMessage, token string) (json.RawMessage, bool) {
	trimmed := bytes.TrimSpace(current)
	if len(trimmed) == 0 {
		return nil, false
	}
	if trimmed[0] == jsonObjectOpening {
		object := map[string]json.RawMessage{}
		if json.Unmarshal(trimmed, &object) != nil {
			return nil, false
		}
		value, found := object[token]
		return value, found
	}
	if trimmed[0] != jsonListOpening {
		return nil, false
	}
	list := []json.RawMessage{}
	index, err := strconv.Atoi(token)
	if json.Unmarshal(trimmed, &list) != nil || err != nil || index < 0 || index >= len(list) {
		return nil, false
	}
	return list[index], true
}

func (e *DetectorEngine) text(value json.RawMessage) (string, bool) {
	trimmed := bytes.TrimSpace(value)
	if len(trimmed) == 0 || trimmed[0] != jsonTextOpening {
		return "", false
	}
	text := ""
	err := json.Unmarshal(trimmed, &text)
	return text, err == nil
}

// display tells where a path was seen: a path of the machine or harness scope that is not
// absolute lives under the home of the user.
func (e *DetectorEngine) display(scope entities.DiscoveryScope, location string) string {
	if scope == entities.DiscoveryScopeProject || path.IsAbs(location) || strings.HasPrefix(location, homeDisplayMarker) {
		return location
	}
	return homeDisplayPrefix + location
}

func (e *DetectorEngine) shorten(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit]) + truncationMark
}
