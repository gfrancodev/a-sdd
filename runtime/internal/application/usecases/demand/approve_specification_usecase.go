package demand

import (
	"context"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const (
	approvalSubject       = "master-specification-approval"
	approvalPolicy        = "agents.specification-approval"
	approvalByOwner       = "owner"
	demandSpecification   = "specification"
	masterSpecificationOK = "master-spec.valid"
)

// ApproveSpecificationInput states who approves the master specification.
type ApproveSpecificationInput struct {
	Demand    string
	Authority string
	Note      string
}

// ApproveSpecificationUseCase records the approval of the master specification. When
// governance reserves the approval to the owner, only the user can give it.
type ApproveSpecificationUseCase struct {
	project    interfaces.ProjectRepository
	flow       *services.DemandFlowService
	governance *services.GovernanceService
	gates      *services.GateService
	evidence   *services.EvidenceService
	revisions  interfaces.RevisionProvider
}

// NewApproveSpecificationUseCase creates the use case.
func NewApproveSpecificationUseCase(project interfaces.ProjectRepository, flow *services.DemandFlowService, governance *services.GovernanceService, gates *services.GateService, evidence *services.EvidenceService, revisions interfaces.RevisionProvider) *ApproveSpecificationUseCase {
	return &ApproveSpecificationUseCase{project: project, flow: flow, governance: governance, gates: gates, evidence: evidence, revisions: revisions}
}

// Execute approves the master specification.
func (u *ApproveSpecificationUseCase) Execute(ctx context.Context, input ApproveSpecificationInput) (entities.Evidence, error) {
	position, err := u.locate(ctx, input)
	if err != nil {
		return entities.Evidence{}, err
	}
	if err := u.checkAuthority(ctx, position, input); err != nil {
		return entities.Evidence{}, err
	}
	if err := u.checkSpecification(ctx, position); err != nil {
		return entities.Evidence{}, err
	}
	return u.approve(ctx, position, input)
}

func (u *ApproveSpecificationUseCase) locate(ctx context.Context, input ApproveSpecificationInput) (services.DemandPosition, error) {
	id, err := u.flow.Active(ctx, input.Demand)
	if err != nil {
		return services.DemandPosition{}, err
	}
	position, err := u.flow.Position(ctx, id)
	if err != nil {
		return services.DemandPosition{}, err
	}
	if position.State != demandSpecification {
		return services.DemandPosition{}, domainerrors.New(domainerrors.DemandStateInvalid, "the demand is in "+position.State+"; the master specification is approved in the specification phase")
	}
	return position, nil
}

func (u *ApproveSpecificationUseCase) checkAuthority(ctx context.Context, position services.DemandPosition, input ApproveSpecificationInput) error {
	governance, err := u.governance.Effective(ctx, position.Demand.ID)
	if err != nil {
		return err
	}
	if governance.Is(approvalPolicy, approvalByOwner) && input.Authority != services.ActorUser {
		return domainerrors.New(domainerrors.AuthorityRequired, "governance reserves the approval of the master specification to the owner; ask the owner and record it with --authority user")
	}
	return nil
}

func (u *ApproveSpecificationUseCase) checkSpecification(ctx context.Context, position services.DemandPosition) error {
	result, err := u.gates.Evaluate(ctx, masterSpecificationOK, position.Scope())
	if err != nil {
		return err
	}
	if !result.Passed() {
		return domainerrors.New(domainerrors.GateFailed, masterSpecificationOK+": "+result.Failures()[0].Message)
	}
	return nil
}

func (u *ApproveSpecificationUseCase) approve(ctx context.Context, position services.DemandPosition, input ApproveSpecificationInput) (entities.Evidence, error) {
	revision, err := u.revisions.Current(ctx)
	if err != nil {
		return entities.Evidence{}, err
	}
	if err := u.project.ApproveMasterSpecification(ctx, position.Demand.ID); err != nil {
		return entities.Evidence{}, err
	}
	return u.evidence.Attest(ctx, position.Scope(), approvalSubject, input.Authority, entities.OutcomePassed, input.Note, revision)
}
