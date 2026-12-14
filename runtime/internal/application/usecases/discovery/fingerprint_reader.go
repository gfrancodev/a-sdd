package discovery

import (
	"context"
	"sort"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const fingerprintLimit = 500

// FingerprintReader hashes the files of the project that governance is derived from.
type FingerprintReader struct {
	catalog   interfaces.DiscoveryCatalog
	inspector interfaces.DiscoveryInspector
	clock     interfaces.Clock
}

// NewFingerprintReader creates the reader over the inspector of the project.
func NewFingerprintReader(catalog interfaces.DiscoveryCatalog, inspector interfaces.DiscoveryInspector, clock interfaces.Clock) *FingerprintReader {
	return &FingerprintReader{catalog: catalog, inspector: inspector, clock: clock}
}

// Current returns the hash of every watched file that exists now, sorted by path.
func (r *FingerprintReader) Current(ctx context.Context) (entities.DiscoveryFingerprintSet, error) {
	patterns, err := r.catalog.FingerprintPatterns(ctx)
	if err != nil {
		return entities.DiscoveryFingerprintSet{}, err
	}
	fingerprints := entities.DiscoveryFingerprintSet{GeneratedAt: r.clock.Now().Format(services.TimeFormat), Files: []entities.DiscoveryFileFingerprint{}}
	seen := map[string]bool{}
	for _, pattern := range patterns {
		for _, location := range r.inspector.Matches(ctx, pattern, fingerprintLimit) {
			digest, read := r.inspector.Digest(ctx, location)
			if seen[location] || !read {
				continue
			}
			seen[location] = true
			fingerprints.Files = append(fingerprints.Files, entities.DiscoveryFileFingerprint{Path: location, Digest: digest})
		}
	}
	sort.Slice(fingerprints.Files, func(left int, right int) bool { return fingerprints.Files[left].Path < fingerprints.Files[right].Path })
	return fingerprints, nil
}
