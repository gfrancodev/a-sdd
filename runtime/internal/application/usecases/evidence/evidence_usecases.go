// Package evidence holds the use cases that read and record evidence.
package evidence

import (
	"context"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

// ListEvidenceInput filters the evidence of a demand.
type ListEvidenceInput struct {
	Demand string
	Task   string
}

// ListEvidenceUseCase lists the evidence of a demand, newest first.
type ListEvidenceUseCase struct {
	flow  *services.DemandFlowService
	store interfaces.StateStore
}

// NewListEvidenceUseCase creates the use case.
func NewListEvidenceUseCase(flow *services.DemandFlowService, store interfaces.StateStore) *ListEvidenceUseCase {
	return &ListEvidenceUseCase{flow: flow, store: store}
}

// Execute lists the evidence.
func (u *ListEvidenceUseCase) Execute(ctx context.Context, input ListEvidenceInput) ([]entities.Evidence, error) {
	demand, err := u.flow.Active(ctx, input.Demand)
	if err != nil {
		return nil, err
	}
	return u.store.Evidence(ctx, entities.EvidenceQuery{Demand: demand, Task: input.Task})
}

// EvidenceDetail is one evidence with the output it stored.
type EvidenceDetail struct {
	Evidence entities.Evidence
	Output   string
}

// ShowEvidenceInput names the evidence to read.
type ShowEvidenceInput struct {
	Demand string
	ID     string
}

// ShowEvidenceUseCase reads one evidence and its stored output.
type ShowEvidenceUseCase struct {
	flow  *services.DemandFlowService
	store interfaces.StateStore
	state interfaces.WorkspaceStore
}

// NewShowEvidenceUseCase creates the use case.
func NewShowEvidenceUseCase(flow *services.DemandFlowService, store interfaces.StateStore, state interfaces.WorkspaceStore) *ShowEvidenceUseCase {
	return &ShowEvidenceUseCase{flow: flow, store: store, state: state}
}

// Execute reads the evidence.
func (u *ShowEvidenceUseCase) Execute(ctx context.Context, input ShowEvidenceInput) (EvidenceDetail, error) {
	record, err := u.find(ctx, input)
	if err != nil {
		return EvidenceDetail{}, err
	}
	return u.readOutput(ctx, record)
}

func (u *ShowEvidenceUseCase) find(ctx context.Context, input ShowEvidenceInput) (entities.Evidence, error) {
	demand, err := u.flow.Active(ctx, input.Demand)
	if err != nil {
		return entities.Evidence{}, err
	}
	records, err := u.store.Evidence(ctx, entities.EvidenceQuery{Demand: demand})
	if err != nil {
		return entities.Evidence{}, err
	}
	for _, record := range records {
		if record.ID == input.ID {
			return record, nil
		}
	}
	return entities.Evidence{}, domainerrors.New(domainerrors.ResourceNotFound, "evidence "+input.ID)
}

func (u *ShowEvidenceUseCase) readOutput(ctx context.Context, record entities.Evidence) (EvidenceDetail, error) {
	if record.Output == "" || !u.state.Exists(ctx, record.Output) {
		return EvidenceDetail{Evidence: record}, nil
	}
	content, err := u.state.Read(ctx, record.Output)
	return EvidenceDetail{Evidence: record, Output: string(content)}, err
}

// AttestInput is an observation about a criterion or another subject.
type AttestInput struct {
	Demand      string
	Task        string
	Subject     string
	Observation string
	Status      string
	Authority   string
}

// AttestUseCase records an attestation: what an agent or the user observed about a subject
// that no command can prove. It is bound to the current revision.
type AttestUseCase struct {
	flow      *services.DemandFlowService
	evidence  *services.EvidenceService
	revisions interfaces.RevisionProvider
}

// NewAttestUseCase creates the use case.
func NewAttestUseCase(flow *services.DemandFlowService, evidence *services.EvidenceService, revisions interfaces.RevisionProvider) *AttestUseCase {
	return &AttestUseCase{flow: flow, evidence: evidence, revisions: revisions}
}

// Execute records the attestation.
func (u *AttestUseCase) Execute(ctx context.Context, input AttestInput) (entities.Evidence, error) {
	scope, err := u.checkInput(ctx, input)
	if err != nil {
		return entities.Evidence{}, err
	}
	revision, err := u.revisions.Current(ctx)
	if err != nil {
		return entities.Evidence{}, err
	}
	return u.evidence.Attest(ctx, scope, input.Subject, input.Authority, input.Status, input.Observation, revision)
}

func (u *AttestUseCase) checkInput(ctx context.Context, input AttestInput) (entities.ScopeContext, error) {
	accepted := map[string]bool{entities.OutcomePassed: true, entities.OutcomeFailed: true}
	if strings.TrimSpace(input.Subject) == "" || strings.TrimSpace(input.Observation) == "" || !accepted[input.Status] {
		return entities.ScopeContext{}, domainerrors.New(domainerrors.ArgumentInvalid, "an attestation needs a subject, an observation and a status of passed or failed")
	}
	demand, err := u.flow.Active(ctx, input.Demand)
	return entities.ScopeContext{DemandID: demand, TaskID: input.Task}, err
}
