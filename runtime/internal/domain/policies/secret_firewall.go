package policies

import (
	"regexp"
	"sort"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	redactionKindToken = "{kind}"
	defaultReplacement = "[REDACTED:{kind}]"
)

// SecretFinding is one secret found in a text. The value is never kept.
type SecretFinding struct {
	Pattern string
	Kind    string
	Line    int
}

type compiledSecretPattern struct {
	id         string
	kind       string
	expression *regexp.Regexp
}

// SecretFirewall finds and redacts secrets.
type SecretFirewall struct {
	patterns    []compiledSecretPattern
	replacement string
}

// NewSecretFirewall compiles the secret patterns. Patterns that do not compile are returned.
func NewSecretFirewall(patterns []entities.SecretPattern, replacement string) (SecretFirewall, []string) {
	firewall := SecretFirewall{replacement: replacement}
	if firewall.replacement == "" {
		firewall.replacement = defaultReplacement
	}
	invalid := []string{}
	for _, pattern := range patterns {
		expression, err := regexp.Compile(pattern.Expression)
		if err != nil {
			invalid = append(invalid, pattern.ID)
			continue
		}
		firewall.patterns = append(firewall.patterns, compiledSecretPattern{id: pattern.ID, kind: pattern.Kind, expression: expression})
	}
	return firewall, invalid
}

// Redact replaces every secret in the text.
func (f SecretFirewall) Redact(text string) string {
	redacted := text
	for _, pattern := range f.patterns {
		redacted = pattern.expression.ReplaceAllString(redacted, strings.ReplaceAll(f.replacement, redactionKindToken, pattern.kind))
	}
	return redacted
}

// Scan returns where secrets appear in the text.
func (f SecretFirewall) Scan(text string) []SecretFinding {
	findings := []SecretFinding{}
	seen := map[SecretFinding]bool{}
	for _, pattern := range f.patterns {
		// The whole text is matched, as Redact does, so a secret that spans lines is found.
		for _, location := range pattern.expression.FindAllStringIndex(text, -1) {
			finding := SecretFinding{Pattern: pattern.id, Kind: pattern.kind, Line: strings.Count(text[:location[0]], "\n") + 1}
			if !seen[finding] {
				findings = append(findings, finding)
			}
			seen[finding] = true
		}
	}
	sort.SliceStable(findings, func(first int, second int) bool { return findings[first].Line < findings[second].Line })
	return findings
}
