package services

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	secretProtectionPolicy = "policy.secret-protection"
	redactionParameter     = "redaction.replacement"
	maximumSummaryLength   = 400
	outputNameSeparator    = "-"
	attestationMethod      = "attestation"
	outputSequence         = "evidence-output"
	outputNameFormat       = "%06d-%s"
)

// EvidenceService records what runs and attestations leave behind, after redaction.
type EvidenceService struct {
	protocol interfaces.ProtocolRepository
	project  interfaces.ProjectRepository
	store    interfaces.StateStore
	clock    interfaces.Clock
}

// RunRecord describes a capability run to record as evidence.
type RunRecord struct {
	Scope    entities.ScopeContext
	Event    string
	Hook     string
	Blocking bool
	Run      entities.CapabilityRun
	Revision entities.Revision
}

// NewEvidenceService creates the service.
func NewEvidenceService(protocol interfaces.ProtocolRepository, project interfaces.ProjectRepository, store interfaces.StateStore, clock interfaces.Clock) *EvidenceService {
	return &EvidenceService{protocol: protocol, project: project, store: store, clock: clock}
}

// Firewall returns the secret firewall built from the protection policy.
func (s *EvidenceService) Firewall(ctx context.Context) (policies.SecretFirewall, error) {
	protocolPolicies, err := s.protocol.Policies(ctx)
	if err != nil {
		return policies.SecretFirewall{}, err
	}
	patterns := []entities.SecretPattern{}
	replacement := ""
	for _, policy := range protocolPolicies {
		patterns = append(patterns, policy.Patterns...)
		if policy.ID == secretProtectionPolicy {
			replacement = policy.Parameters[redactionParameter]
		}
	}
	firewall, _ := policies.NewSecretFirewall(patterns, replacement)
	return firewall, nil
}

// RecordRun stores the evidence of a capability run. The output is redacted before it is written.
func (s *EvidenceService) RecordRun(ctx context.Context, record RunRecord) (entities.Evidence, error) {
	firewall, err := s.Firewall(ctx)
	if err != nil {
		return entities.Evidence{}, err
	}
	evidence := entities.Evidence{
		Demand: record.Scope.DemandID, Task: record.Scope.TaskID, Type: entities.EvidenceCommand, Status: record.Run.Status,
		Event: record.Event, Hook: record.Hook, Capability: record.Run.Capability, Command: record.Run.Provider.Command,
		ExitCode: record.Run.ExitCode, Attempt: 1, StartedAt: record.Run.StartedAt, DurationMS: record.Run.DurationMS,
		Revision: record.Revision.Tree, TreeState: record.Revision.TreeState(), Summary: summarize(firewall.Redact(record.Run.Summary)), Blocking: record.Blocking,
	}
	if record.Scope.DemandID != "" && record.Run.Output != "" {
		sequence, err := s.store.NextIdentifier(ctx, outputSequence)
		if err != nil {
			return entities.Evidence{}, err
		}
		name := fmt.Sprintf(outputNameFormat, sequence, strings.ReplaceAll(record.Run.Capability, ".", outputNameSeparator))
		location, digest, err := s.project.SaveEvidenceOutput(ctx, record.Scope.DemandID, name, []byte(firewall.Redact(record.Run.Output)))
		if err != nil {
			return entities.Evidence{}, err
		}
		evidence.Output, evidence.Digest = location, digest
	}
	return s.store.RecordEvidence(ctx, evidence)
}

// Attest stores an attestation about a subject.
func (s *EvidenceService) Attest(ctx context.Context, scope entities.ScopeContext, subject string, authority string, status string, observation string, revision entities.Revision) (entities.Evidence, error) {
	firewall, err := s.Firewall(ctx)
	if err != nil {
		return entities.Evidence{}, err
	}
	evidence := entities.Evidence{
		Demand: scope.DemandID, Task: scope.TaskID, Type: entities.EvidenceAttestation, Status: status, Subject: subject, Authority: authority,
		Attempt: 1, StartedAt: s.clock.Now().Format(TimeFormat), Revision: revision.Tree, TreeState: revision.TreeState(), Summary: summarize(firewall.Redact(observation)),
	}
	recorded, err := s.store.RecordEvidence(ctx, evidence)
	if err != nil {
		return entities.Evidence{}, err
	}
	return recorded, s.Publish(ctx, scope.DemandID)
}

// Publish writes the evidence register of a demand from the state store.
func (s *EvidenceService) Publish(ctx context.Context, demand string) error {
	if demand == "" {
		return nil
	}
	records, err := s.store.Evidence(ctx, entities.EvidenceQuery{Demand: demand})
	if err != nil {
		return err
	}
	return s.project.SaveEvidenceRegister(ctx, demand, records)
}

// Verification computes the status of every acceptance criterion of a task, or of the demand
// when the scope has no task, from the evidence recorded on the given revision.
func (s *EvidenceService) Verification(ctx context.Context, scope entities.ScopeContext, revision entities.Revision) (entities.VerificationRecord, error) {
	criteria, err := s.project.Criteria(ctx, scope.DemandID, scope.TaskID)
	if err != nil {
		return entities.VerificationRecord{}, err
	}
	record := entities.VerificationRecord{Demand: scope.DemandID, Task: scope.TaskID, Revision: revision.Tree}
	for _, criterion := range criteria {
		query := entities.EvidenceQuery{Demand: scope.DemandID, Revision: revision.Tree, Type: entities.EvidenceAttestation, Subject: criterion.ID}
		method := attestationMethod
		if criterion.Capability != "" {
			query = entities.EvidenceQuery{Demand: scope.DemandID, Revision: revision.Tree, Type: entities.EvidenceCommand, Capability: criterion.Capability}
			method = criterion.Capability
		}
		found, err := s.store.Evidence(ctx, query)
		if err != nil {
			return entities.VerificationRecord{}, err
		}
		result := entities.CriterionResult{Criterion: criterion, Status: entities.OutcomeNotVerified, Method: method, Notes: "no evidence on the current revision"}
		if len(found) > 0 {
			result.Status = found[0].Status
			result.Evidence = []string{found[0].ID}
			result.Notes = found[0].Summary
		}
		record.Criteria = append(record.Criteria, result)
	}
	return record, nil
}

func summarize(text string) string {
	collapsed := strings.Join(strings.Fields(text), " ")
	if len(collapsed) <= maximumSummaryLength {
		return collapsed
	}
	cut := collapsed[:maximumSummaryLength]
	for !utf8.ValidString(cut) {
		cut = cut[:len(cut)-1]
	}
	return cut
}
