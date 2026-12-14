package discovery

import (
	"context"
	"sort"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	fingerprintDrifted = "false"
	payloadChanged     = "changed"
	payloadPolicies    = "policies"
	payloadSeparator   = " "
)

// DetectDriftUseCase compares the recorded fingerprint of the project with the files as
// they are now. It lists the watched files that changed, the detectors that read them and
// the policies whose detected value depends on them, and announces a new drift once.
type DetectDriftUseCase struct {
	project      interfaces.ProjectRepository
	records      interfaces.DiscoveryRecords
	catalog      interfaces.DiscoveryCatalog
	store        interfaces.StateStore
	governance   *services.GovernanceService
	fingerprints *FingerprintReader
	lifecycle    *ProjectLifecycle
	fingerprint  policies.DiscoveryFingerprint
}

// NewDetectDriftUseCase creates the use case.
func NewDetectDriftUseCase(project interfaces.ProjectRepository, records interfaces.DiscoveryRecords, catalog interfaces.DiscoveryCatalog, store interfaces.StateStore, governance *services.GovernanceService, fingerprints *FingerprintReader, lifecycle *ProjectLifecycle) *DetectDriftUseCase {
	return &DetectDriftUseCase{project: project, records: records, catalog: catalog, store: store, governance: governance, fingerprints: fingerprints, lifecycle: lifecycle}
}

// Execute measures the drift.
func (u *DetectDriftUseCase) Execute(ctx context.Context) (entities.DiscoveryDrift, error) {
	drift, err := u.measure(ctx)
	if err != nil {
		return entities.DiscoveryDrift{}, err
	}
	drift, err = u.attribute(ctx, drift)
	if err != nil {
		return entities.DiscoveryDrift{}, err
	}
	return u.announce(ctx, drift)
}

func (u *DetectDriftUseCase) measure(ctx context.Context) (entities.DiscoveryDrift, error) {
	drift := entities.DiscoveryDrift{Changes: []entities.DiscoveryFingerprintChange{}, Detectors: []string{}, Findings: []string{}, Policies: []entities.DiscoveryDriftedPolicy{}}
	if !u.project.Initialized(ctx) {
		return drift, domainerrors.New(domainerrors.ProjectNotInitialized, initializeFirst)
	}
	recorded, found, err := u.records.Fingerprints(ctx)
	if err != nil || !found {
		return drift, err
	}
	current, err := u.fingerprints.Current(ctx)
	if err != nil {
		return drift, err
	}
	drift.Recorded, drift.Stored, drift.Current = true, u.fingerprint.Digest(recorded.Files), u.fingerprint.Digest(current.Files)
	drift.Changes = u.fingerprint.Changes(recorded.Files, current.Files)
	drift.Drifted = len(drift.Changes) > 0
	return drift, nil
}

func (u *DetectDriftUseCase) attribute(ctx context.Context, drift entities.DiscoveryDrift) (entities.DiscoveryDrift, error) {
	if !drift.Drifted {
		return drift, nil
	}
	detectors, err := u.catalog.Detectors(ctx)
	if err != nil {
		return drift, err
	}
	layer, _, err := u.project.GovernanceLayer(ctx, entities.LayerRepository, "")
	if err != nil {
		return drift, err
	}
	effective, err := u.governance.Effective(ctx, "")
	if err != nil {
		return drift, err
	}
	readers, findings := map[string][]string{}, map[string]bool{}
	for _, detector := range u.fingerprint.Affected(u.projectDetectors(detectors), drift.Changes) {
		drift.Detectors = append(drift.Detectors, detector.ID)
		for _, finding := range detector.Findings {
			findings[finding.ID] = true
		}
		for _, policy := range detector.Policies {
			readers[policy.ID] = append(readers[policy.ID], detector.ID)
		}
	}
	for _, assignment := range layer.Assignments {
		for _, origin := range policies.DiscoveryOriginDetectors(assignment.Origin) {
			if contains(drift.Detectors, origin) && !contains(readers[assignment.ID], origin) {
				readers[assignment.ID] = append(readers[assignment.ID], origin)
			}
		}
	}
	drift.Findings = sortedKeys(findings)
	for policy, affected := range readers {
		compiled, defined := effective.Policies[policy]
		if defined {
			drift.Policies = append(drift.Policies, entities.DiscoveryDriftedPolicy{Policy: policy, Value: compiled.Value, Status: string(compiled.Status), Detectors: affected})
		}
	}
	sort.Slice(drift.Policies, func(left int, right int) bool { return drift.Policies[left].Policy < drift.Policies[right].Policy })
	return drift, nil
}

func (u *DetectDriftUseCase) announce(ctx context.Context, drift entities.DiscoveryDrift) (entities.DiscoveryDrift, error) {
	if !drift.Recorded {
		return drift, nil
	}
	flag, _, err := u.store.Setting(ctx, services.SettingFingerprintCurrent)
	if err != nil {
		return drift, err
	}
	target := drift.Current
	if drift.Drifted {
		target = fingerprintDrifted
	}
	if flag != target {
		err = u.store.SetSetting(ctx, services.SettingFingerprintCurrent, target)
	}
	if err == nil && drift.Drifted && flag != fingerprintDrifted {
		_, err = u.lifecycle.Drift(ctx, u.payload(drift))
		drift.Announced = err == nil
	}
	if err != nil {
		return drift, err
	}
	drift.State, err = u.lifecycle.Project(ctx)
	return drift, err
}

func (u *DetectDriftUseCase) payload(drift entities.DiscoveryDrift) map[string]string {
	changed, affected := []string{}, []string{}
	for _, change := range drift.Changes {
		changed = append(changed, change.Path)
	}
	for _, policy := range drift.Policies {
		affected = append(affected, policy.Policy)
	}
	return map[string]string{payloadChanged: strings.Join(changed, payloadSeparator), payloadPolicies: strings.Join(affected, payloadSeparator)}
}

func (u *DetectDriftUseCase) projectDetectors(detectors []entities.DiscoveryDetector) []entities.DiscoveryDetector {
	selected := []entities.DiscoveryDetector{}
	for _, detector := range detectors {
		if detector.Scope == entities.DiscoveryScopeProject {
			selected = append(selected, detector)
		}
	}
	return selected
}

func sortedKeys(values map[string]bool) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
