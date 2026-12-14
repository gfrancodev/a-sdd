// Package utilities holds stateless transformation helpers.
package utilities

import (
	"regexp"
	"strings"
)

// Glob translates glob patterns into regular expressions.
// A single asterisk matches inside one path segment, two asterisks cross segments
// and a brace group lists alternatives.
type Glob struct{}

var globReplacer = strings.NewReplacer(
	`\*\*/`, `(?:.*/)?`,
	`\*\*`, `.*`,
	`\*`, `[^/]*`,
	`\?`, `[^/]`,
)

var braceGroup = regexp.MustCompile(`\{([^{}]*)\}`)

// Expand returns one pattern per alternative of the brace groups.
func (g Glob) Expand(pattern string) []string {
	location := braceGroup.FindStringSubmatchIndex(pattern)
	if location == nil {
		return []string{pattern}
	}
	expanded := []string{}
	for _, alternative := range strings.Split(pattern[location[2]:location[3]], ",") {
		expanded = append(expanded, g.Expand(pattern[:location[0]]+alternative+pattern[location[1]:])...)
	}
	return expanded
}

// Compile returns the regular expression equivalent to a pattern without brace groups.
func (Glob) Compile(pattern string) (*regexp.Regexp, error) {
	return regexp.Compile("(?s)^" + globReplacer.Replace(regexp.QuoteMeta(pattern)) + "$")
}

// Matches reports whether a path matches a pattern, brace groups included.
func (g Glob) Matches(pattern string, path string) bool {
	for _, alternative := range g.Expand(pattern) {
		matcher, err := g.Compile(alternative)
		if err == nil && matcher.MatchString(path) {
			return true
		}
	}
	return false
}

// StaticPrefix returns the leading directory of a pattern that has no wildcard.
func (Glob) StaticPrefix(pattern string) string {
	segments := strings.Split(pattern, "/")
	prefix := []string{}
	for _, segment := range segments[:len(segments)-1] {
		if strings.ContainsAny(segment, "*?") {
			break
		}
		prefix = append(prefix, segment)
	}
	if len(prefix) == 0 {
		return "."
	}
	return strings.Join(prefix, "/")
}
