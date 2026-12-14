package policies

import "strings"

// Typography forbids characters that the repository conventions do not accept in any text.
type Typography struct{}

var forbiddenCharacters = map[rune]string{
	'\u2014': "em dash",
	'\u2013': "en dash",
	'\u2026': "ellipsis character",
}

// Violation describes one forbidden character.
type Violation struct {
	Line int
	Name string
}

// Violations returns the forbidden characters found in a text, one per line and kind.
func (Typography) Violations(text string) []Violation {
	violations := []Violation{}
	for index, line := range strings.Split(text, "\n") {
		seen := map[string]bool{}
		for _, character := range line {
			name, forbidden := forbiddenCharacters[character]
			if !forbidden || seen[name] {
				continue
			}
			seen[name] = true
			violations = append(violations, Violation{Line: index + 1, Name: name})
		}
	}
	return violations
}
