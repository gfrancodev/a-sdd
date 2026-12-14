package discovery

import (
	"context"
	"sort"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/factories"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// RecordFindingInput is a fact an agent saw that no detector can see.
type RecordFindingInput struct {
	Subject    string
	Value      string
	Confidence string
	Strategy   string
	Evidence   []string
	Paths      []string
}

// RecordFindingResult is the finding as it was recorded.
type RecordFindingResult struct {
	Finding  entities.DiscoveryFinding
	Replaced bool
	Recorded int
}

// RecordFindingUseCase records a finding of the project on the word of an agent. The
// finding is inferred, carries its evidence through the secret firewall and never replaces
// a finding a person confirmed.
type RecordFindingUseCase struct {
	project  interfaces.ProjectRepository
	records  interfaces.DiscoveryRecords
	evidence *services.EvidenceService
	clock    interfaces.Clock
	factory  factories.DiscoveryFactory
}

// NewRecordFindingUseCase creates the use case.
func NewRecordFindingUseCase(project interfaces.ProjectRepository, records interfaces.DiscoveryRecords, evidence *services.EvidenceService, clock interfaces.Clock) *RecordFindingUseCase {
	return &RecordFindingUseCase{project: project, records: records, evidence: evidence, clock: clock}
}

// Execute records the finding.
func (u *RecordFindingUseCase) Execute(ctx context.Context, input RecordFindingInput) (RecordFindingResult, error) {
	finding, err := u.build(ctx, input)
	if err != nil {
		return RecordFindingResult{}, err
	}
	record, replaced, err := u.place(ctx, finding)
	if err != nil {
		return RecordFindingResult{}, err
	}
	return u.save(ctx, record, finding, replaced)
}

func (u *RecordFindingUseCase) build(ctx context.Context, input RecordFindingInput) (entities.DiscoveryFinding, error) {
	if !u.project.Initialized(ctx) {
		return entities.DiscoveryFinding{}, domainerrors.New(domainerrors.ProjectNotInitialized, initializeFirst)
	}
	firewall, err := u.evidence.Firewall(ctx)
	if err != nil {
		return entities.DiscoveryFinding{}, err
	}
	finding, err := u.factory.NewRecordedFinding(factories.DiscoveryRecordedFinding{Subject: input.Subject, Value: input.Value, Confidence: input.Confidence, Strategy: input.Strategy, Evidence: input.Evidence, Paths: input.Paths})
	if err != nil {
		return entities.DiscoveryFinding{}, err
	}
	finding.Description = firewall.Redact(finding.Description)
	for index := range finding.Sources {
		finding.Sources[index].Text = firewall.Redact(finding.Sources[index].Text)
	}
	return finding, nil
}

func (u *RecordFindingUseCase) place(ctx context.Context, finding entities.DiscoveryFinding) (entities.DiscoveryRecord, bool, error) {
	record, _, err := u.records.Record(ctx, entities.DiscoveryScopeProject, RecordedFindingsName)
	if err != nil {
		return entities.DiscoveryRecord{}, false, err
	}
	kept, replaced := []entities.DiscoveryFinding{}, false
	for _, existing := range record.Findings {
		if existing.ID != finding.ID {
			kept = append(kept, existing)
			continue
		}
		if existing.Status == entities.DiscoveryStatusConfirmed {
			return entities.DiscoveryRecord{}, false, domainerrors.New(domainerrors.DiscoveryFindingConfirmed, finding.ID+" is confirmed as: "+existing.Description)
		}
		replaced = true
	}
	record.Scope, record.Findings = entities.DiscoveryScopeProject, append(kept, finding)
	sort.SliceStable(record.Findings, func(left int, right int) bool { return record.Findings[left].ID < record.Findings[right].ID })
	return record, replaced, nil
}

func (u *RecordFindingUseCase) save(ctx context.Context, record entities.DiscoveryRecord, finding entities.DiscoveryFinding, replaced bool) (RecordFindingResult, error) {
	record.GeneratedAt = u.clock.Now().Format(services.TimeFormat)
	if err := u.records.SaveRecord(ctx, RecordedFindingsName, record); err != nil {
		return RecordFindingResult{}, err
	}
	return RecordFindingResult{Finding: finding, Replaced: replaced, Recorded: len(record.Findings)}, nil
}
