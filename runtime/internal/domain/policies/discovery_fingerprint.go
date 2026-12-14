package policies

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/utilities"
)

const (
	discoveryDigestSeparator = "\x00"
	discoveryDigestLineFeed  = "\n"
)

// DiscoveryFingerprint compares the hashes of the files governance was derived from.
type DiscoveryFingerprint struct{}

// Digest returns one hash for the whole set. It depends on the paths and on their hashes,
// never on the order they were collected in.
func (DiscoveryFingerprint) Digest(files []entities.DiscoveryFileFingerprint) string {
	sorted := append([]entities.DiscoveryFileFingerprint{}, files...)
	sort.Slice(sorted, func(left int, right int) bool { return sorted[left].Path < sorted[right].Path })
	digest := sha256.New()
	for _, file := range sorted {
		digest.Write([]byte(file.Path + discoveryDigestSeparator + file.Digest + discoveryDigestLineFeed))
	}
	return hex.EncodeToString(digest.Sum(nil))
}

// Changes lists the files that changed, appeared or disappeared, sorted by path.
func (DiscoveryFingerprint) Changes(recorded []entities.DiscoveryFileFingerprint, current []entities.DiscoveryFileFingerprint) []entities.DiscoveryFingerprintChange {
	before, after := discoveryDigestIndex(recorded), discoveryDigestIndex(current)
	changes := []entities.DiscoveryFingerprintChange{}
	for path, digest := range after {
		previous, known := before[path]
		if !known {
			changes = append(changes, entities.DiscoveryFingerprintChange{Path: path, Kind: entities.DiscoveryChangeAdded})
			continue
		}
		if previous != digest {
			changes = append(changes, entities.DiscoveryFingerprintChange{Path: path, Kind: entities.DiscoveryChangeModified})
		}
	}
	for path := range before {
		if _, kept := after[path]; !kept {
			changes = append(changes, entities.DiscoveryFingerprintChange{Path: path, Kind: entities.DiscoveryChangeRemoved})
		}
	}
	sort.Slice(changes, func(left int, right int) bool { return changes[left].Path < changes[right].Path })
	return changes
}

// Affected returns the detectors that read one of the changed files, in document order.
func (DiscoveryFingerprint) Affected(detectors []entities.DiscoveryDetector, changes []entities.DiscoveryFingerprintChange) []entities.DiscoveryDetector {
	glob := utilities.Glob{}
	affected := []entities.DiscoveryDetector{}
	for _, detector := range detectors {
		if discoveryReadsChange(glob, detector, changes) {
			affected = append(affected, detector)
		}
	}
	sort.SliceStable(affected, func(left int, right int) bool { return affected[left].Order < affected[right].Order })
	return affected
}

func discoveryReadsChange(glob utilities.Glob, detector entities.DiscoveryDetector, changes []entities.DiscoveryFingerprintChange) bool {
	for _, location := range detector.Reads() {
		for _, change := range changes {
			if location == change.Path || glob.Matches(location, change.Path) {
				return true
			}
		}
	}
	return false
}

func discoveryDigestIndex(files []entities.DiscoveryFileFingerprint) map[string]string {
	index := map[string]string{}
	for _, file := range files {
		index[file.Path] = file.Digest
	}
	return index
}
