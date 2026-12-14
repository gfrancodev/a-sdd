package interfaces

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

// DiscoveryCatalog reads the declarative discovery sources of the plugin.
type DiscoveryCatalog interface {
	// Detectors returns every detector, numbered in document order.
	Detectors(ctx context.Context) ([]entities.DiscoveryDetector, error)
	// Requirements returns the tools the plugin needs from the machine.
	Requirements(ctx context.Context) ([]entities.DiscoveryRequirement, error)
	// FingerprintPatterns returns the watch list of files governance is derived from.
	FingerprintPatterns(ctx context.Context) ([]string, error)
	// Reconciliation returns the parameters that settle yields that disagree.
	Reconciliation(ctx context.Context) (entities.DiscoveryReconciliation, error)
}

// DiscoveryInspector observes the files of one scope without changing them.
// Reads are bounded: content is cut at a limit and a glob stops after a budget of entries.
type DiscoveryInspector interface {
	// File reports whether a path is an existing file.
	File(ctx context.Context, path string) bool
	// Directory reports whether a path is an existing directory.
	Directory(ctx context.Context, path string) bool
	// Matches returns the files that match a glob pattern, sorted, at most the limit.
	Matches(ctx context.Context, pattern string, limit int) []string
	// Content returns the first bytes of a file and whether it could be read.
	Content(ctx context.Context, path string, limit int) ([]byte, bool)
	// Digest returns the SHA-256 hash of a file and whether it could be read.
	Digest(ctx context.Context, path string) (string, bool)
}

// DiscoveryEnvironment tells whether a variable is set. It never returns a value.
type DiscoveryEnvironment interface {
	// Defined reports whether the variable exists and is not empty.
	Defined(name string) bool
}

// DiscoveryRecords persists what discovery found, in the project and in the machine store.
type DiscoveryRecords interface {
	// Record reads one discovery record by name inside the store of its scope.
	Record(ctx context.Context, scope entities.DiscoveryScope, name string) (entities.DiscoveryRecord, bool, error)
	// SaveRecord writes one discovery record by name inside the store of its scope.
	SaveRecord(ctx context.Context, name string, record entities.DiscoveryRecord) error
	// Fingerprints reads the recorded hashes of the watched files of the project.
	Fingerprints(ctx context.Context) (entities.DiscoveryFingerprintSet, bool, error)
	// SaveFingerprints writes the hashes of the watched files of the project.
	SaveFingerprints(ctx context.Context, fingerprints entities.DiscoveryFingerprintSet) error
	// SaveProjectState writes the state of the project into its record and changes nothing else.
	SaveProjectState(ctx context.Context, state string) error
	// CapabilitiesRecorded reports whether the project has a capability register.
	CapabilitiesRecorded(ctx context.Context) bool
	// SaveCapabilities writes the capability register of the project.
	SaveCapabilities(ctx context.Context, capabilities []entities.Capability) error
}
