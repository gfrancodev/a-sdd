package policies

import (
	"strconv"
	"strings"
)

const discoveryVersionSeparator = "."

// DiscoveryVersion compares the dotted versions tools report.
type DiscoveryVersion struct{}

// Satisfies reports whether a version is at least the minimum. Missing segments count as
// zero and anything after the leading digits of a segment is ignored. An empty minimum is
// always satisfied; an empty version never satisfies a minimum.
func (v DiscoveryVersion) Satisfies(version string, minimum string) bool {
	if minimum == "" {
		return true
	}
	if version == "" {
		return false
	}
	actual, required := v.segments(version), v.segments(minimum)
	for index := range required {
		current := 0
		if index < len(actual) {
			current = actual[index]
		}
		if current != required[index] {
			return current > required[index]
		}
	}
	return true
}

func (DiscoveryVersion) segments(version string) []int {
	segments := []int{}
	for _, part := range strings.Split(strings.TrimSpace(version), discoveryVersionSeparator) {
		digits := 0
		for digits < len(part) && part[digits] >= '0' && part[digits] <= '9' {
			digits++
		}
		number, _ := strconv.Atoi(part[:digits])
		segments = append(segments, number)
	}
	return segments
}
