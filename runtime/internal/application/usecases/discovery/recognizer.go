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
	collectionMachineEnvironment = "machine.environment"
	collectionProjectDiscovery   = "project.discovery"
	collectionProjectCapability  = "project.capabilities"

	// RecordedFindingsName is the document that holds what agents recorded. Detectors never rewrite it.
	RecordedFindingsName = "recorded"

	issueSeparator = "; "
	issueLimit     = 3
)

// Recognition is what one run of the detectors found, wrote and derived.
type Recognition struct {
	Scopes       []entities.DiscoveryScope
	Records      []entities.DiscoveryRecord
	Evaluated    int
	Matched      int
	Fingerprint  string
	Watched      int
	Derived      bool
	Capabilities entities.DiscoveryCapabilityDerivation
	Governance   entities.DiscoveryGovernanceDerivation
}

// Record returns the record of one scope of this run.
func (r Recognition) Record(scope entities.DiscoveryScope) (entities.DiscoveryRecord, bool) {
	for _, record := range r.Records {
		if record.Scope == scope {
			return record, true
		}
	}
	return entities.DiscoveryRecord{}, false
}

// Recognizer runs the detectors of the scopes it is given, records the findings and, for
// the project, derives the capability register and the repository governance layer. What a
// person declared or confirmed is read and never replaced.
type Recognizer struct {
	catalog      interfaces.DiscoveryCatalog
	records      interfaces.DiscoveryRecords
	engine       *DetectorEngine
	fingerprints *FingerprintReader
	protocol     interfaces.ProtocolRepository
	project      interfaces.ProjectRepository
	store        interfaces.StateStore
	resolver     interfaces.CollectionDocuments
	governance   *services.GovernanceService
	evidence     *services.EvidenceService
	clock        interfaces.Clock
}

// RecognizerDependencies are the ports and kernel services the recognizer builds on.
type RecognizerDependencies struct {
	Catalog      interfaces.DiscoveryCatalog
	Records      interfaces.DiscoveryRecords
	Engine       *DetectorEngine
	Fingerprints *FingerprintReader
	Protocol     interfaces.ProtocolRepository
	Project      interfaces.ProjectRepository
	Store        interfaces.StateStore
	Resolver     interfaces.CollectionDocuments
	Governance   *services.GovernanceService
	Evidence     *services.EvidenceService
	Clock        interfaces.Clock
}

// NewRecognizer creates the recognizer.
func NewRecognizer(dependencies RecognizerDependencies) *Recognizer {
	return &Recognizer{catalog: dependencies.Catalog, records: dependencies.Records, engine: dependencies.Engine, fingerprints: dependencies.Fingerprints, protocol: dependencies.Protocol, project: dependencies.Project, store: dependencies.Store, resolver: dependencies.Resolver, governance: dependencies.Governance, evidence: dependencies.Evidence, clock: dependencies.Clock}
}

// Recognize evaluates the detectors of every scope, writes one record per scope and checks
// that what it wrote is valid.
func (r *Recognizer) Recognize(ctx context.Context, scopes []entities.DiscoveryScope) (Recognition, error) {
	detectors, err := r.catalog.Detectors(ctx)
	if err != nil {
		return Recognition{}, err
	}
	parameters, err := r.catalog.Reconciliation(ctx)
	if err != nil {
		return Recognition{}, err
	}
	firewall, err := r.evidence.Firewall(ctx)
	if err != nil {
		return Recognition{}, err
	}
	recognition := Recognition{Scopes: scopes, Records: []entities.DiscoveryRecord{}}
	for _, scope := range scopes {
		selected := r.scoped(detectors, scope)
		matches := r.engine.Evaluate(ctx, selected, firewall)
		recognition.Evaluated, recognition.Matched = recognition.Evaluated+len(selected), recognition.Matched+len(matches)
		record := entities.DiscoveryRecord{Scope: scope, GeneratedAt: r.clock.Now().Format(services.TimeFormat), Findings: policies.DiscoveryFindingReconciler{}.Reconcile(matches, parameters)}
		if scope == entities.DiscoveryScopeProject {
			record, recognition, err = r.derive(ctx, matches, parameters, record, recognition)
		}
		if err != nil {
			return Recognition{}, err
		}
		if err := r.records.SaveRecord(ctx, string(scope), record); err != nil {
			return Recognition{}, err
		}
		recognition.Records = append(recognition.Records, record)
	}
	return recognition, r.verify(ctx, scopes)
}

func (r *Recognizer) scoped(detectors []entities.DiscoveryDetector, scope entities.DiscoveryScope) []entities.DiscoveryDetector {
	selected := []entities.DiscoveryDetector{}
	for _, detector := range detectors {
		if detector.Scope == scope {
			selected = append(selected, detector)
		}
	}
	return selected
}

// derive settles what follows from the project findings: capabilities, governance and the
// fingerprint of the files they were read from.
func (r *Recognizer) derive(ctx context.Context, matches []entities.DiscoveryMatch, parameters entities.DiscoveryReconciliation, record entities.DiscoveryRecord, recognition Recognition) (entities.DiscoveryRecord, Recognition, error) {
	capabilities, err := r.capabilities(ctx, matches)
	if err != nil {
		return record, recognition, err
	}
	governance, err := r.policies(ctx, matches, parameters)
	if err != nil {
		return record, recognition, err
	}
	fingerprints, err := r.fingerprints.Current(ctx)
	if err != nil {
		return record, recognition, err
	}
	if err := r.records.SaveFingerprints(ctx, fingerprints); err != nil {
		return record, recognition, err
	}
	record.Fingerprint = policies.DiscoveryFingerprint{}.Digest(fingerprints.Files)
	if err := r.store.SetSetting(ctx, services.SettingFingerprintCurrent, record.Fingerprint); err != nil {
		return record, recognition, err
	}
	record.Findings = r.merge(record.Findings, policies.DiscoveryGovernanceDeriver{}.Findings(governance.Outcomes))
	recognition.Derived, recognition.Capabilities, recognition.Governance = true, capabilities, governance
	recognition.Fingerprint, recognition.Watched = record.Fingerprint, len(fingerprints.Files)
	return record, recognition, nil
}

func (r *Recognizer) capabilities(ctx context.Context, matches []entities.DiscoveryMatch) (entities.DiscoveryCapabilityDerivation, error) {
	declared, err := r.protocol.Capabilities(ctx)
	if err != nil {
		return entities.DiscoveryCapabilityDerivation{}, err
	}
	recorded, err := r.project.Capabilities(ctx)
	if err != nil {
		return entities.DiscoveryCapabilityDerivation{}, err
	}
	derivation := policies.DiscoveryCapabilityDeriver{}.Derive(matches, declared, recorded)
	if !derivation.Changed && r.records.CapabilitiesRecorded(ctx) {
		return derivation, nil
	}
	return derivation, r.records.SaveCapabilities(ctx, derivation.Capabilities)
}

func (r *Recognizer) policies(ctx context.Context, matches []entities.DiscoveryMatch, parameters entities.DiscoveryReconciliation) (entities.DiscoveryGovernanceDerivation, error) {
	definitions, err := r.protocol.PolicyDefinitions(ctx)
	if err != nil {
		return entities.DiscoveryGovernanceDerivation{}, err
	}
	layer, _, err := r.project.GovernanceLayer(ctx, entities.LayerRepository, "")
	if err != nil {
		return entities.DiscoveryGovernanceDerivation{}, err
	}
	effective, err := r.governance.Effective(ctx, "")
	if err != nil {
		return entities.DiscoveryGovernanceDerivation{}, err
	}
	derivation := policies.DiscoveryGovernanceDeriver{}.Derive(policies.DiscoveryGovernanceInput{Matches: matches, Definitions: definitions, Layer: layer, Effective: effective, Parameters: parameters})
	if !derivation.Changed {
		return derivation, nil
	}
	if err := r.project.SaveGovernanceLayer(ctx, derivation.Layer, ""); err != nil {
		return entities.DiscoveryGovernanceDerivation{}, err
	}
	r.governance.Invalidate()
	compiled, err := r.governance.Effective(ctx, "")
	if err != nil {
		return entities.DiscoveryGovernanceDerivation{}, err
	}
	return derivation, r.project.SaveEffectiveGovernance(ctx, compiled, r.clock.Now().Format(services.TimeFormat))
}

func (r *Recognizer) merge(findings []entities.DiscoveryFinding, added []entities.DiscoveryFinding) []entities.DiscoveryFinding {
	replaced := map[string]bool{}
	for _, finding := range added {
		replaced[finding.ID] = true
	}
	merged := []entities.DiscoveryFinding{}
	for _, finding := range findings {
		if !replaced[finding.ID] {
			merged = append(merged, finding)
		}
	}
	merged = append(merged, added...)
	sort.SliceStable(merged, func(left int, right int) bool { return merged[left].ID < merged[right].ID })
	return merged
}

// verify checks the documents of the collections this run wrote against their schema.
func (r *Recognizer) verify(ctx context.Context, scopes []entities.DiscoveryScope) error {
	collections := map[entities.DiscoveryScope][]string{
		entities.DiscoveryScopeMachine: {collectionMachineEnvironment},
		entities.DiscoveryScopeHarness: {collectionMachineEnvironment},
		entities.DiscoveryScopeProject: {collectionProjectDiscovery, collectionProjectCapability},
	}
	checked := map[string]bool{}
	for _, scope := range scopes {
		for _, collection := range collections[scope] {
			if checked[collection] {
				continue
			}
			checked[collection] = true
			_, issues, err := r.resolver.Validate(ctx, collection, entities.ScopeContext{})
			if err != nil {
				return err
			}
			if blocking := blockingIssues(issues); len(blocking) > 0 {
				return domainerrors.New(domainerrors.DiscoveryFailed, collection+" is not valid: "+strings.Join(blocking, issueSeparator))
			}
		}
	}
	return nil
}

func blockingIssues(issues []entities.ValidationIssue) []string {
	blocking := []string{}
	for _, issue := range issues {
		if issue.Severity == entities.IssueBlocking && len(blocking) < issueLimit {
			blocking = append(blocking, issue.Path+": "+issue.Message)
		}
	}
	return blocking
}
