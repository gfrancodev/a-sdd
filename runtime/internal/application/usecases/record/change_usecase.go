package record

import (
	"context"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/application/services"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/factories"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	changeControlPolicy    = "policy.change-control"
	approvalPolicy         = "agents.specification-approval"
	approvalByOwner        = "owner"
	specificationState     = "specification"
	verificationState      = "verification"
	reopenTransition       = "reopen-specification"
	attestationPrefix      = "change-"
	changeTypesHint        = "the type is one of: "
	changeNeedsDescription = "a change needs --description with what changes and --reason with why"
	approvedStatus         = "approved"
)

// changeAuthority resolves who decides the changes of a demand: the built in table of the
// change control policy, its parameters and the authority that approved the master specification.
type changeAuthority struct {
	protocol   interfaces.ProtocolRepository
	governance *services.GovernanceService
}

// approver returns the authority that approves the master specification of the demand and
// the parameters of the change control policy.
func (a changeAuthority) approver(ctx context.Context, demand string) (string, map[string]string, error) {
	governance, err := a.governance.Effective(ctx, demand)
	if err != nil {
		return "", nil, err
	}
	protocolPolicies, err := a.protocol.Policies(ctx)
	if err != nil {
		return "", nil, err
	}
	parameters := map[string]string{}
	for _, policy := range protocolPolicies {
		if policy.ID == changeControlPolicy {
			parameters = policy.Parameters
		}
	}
	approvers := map[bool]string{true: services.ActorUser, false: services.ActorAgent}
	return approvers[governance.Is(approvalPolicy, approvalByOwner)], parameters, nil
}

// AddChangeInput states a change to an approved specification or to its plan.
type AddChangeInput struct {
	Demand       string
	Type         string
	Description  string
	Reason       string
	Impact       string
	Requirements []string
	Tasks        []string
}

// ChangeOutcome is a change request after a command, with what the command did to the demand.
type ChangeOutcome struct {
	Demand     string
	Change     entities.ChangeRecord
	Path       string
	Evidence   string
	Reopened   bool
	Transition []services.TransitionOutcome
}

// Refused reports whether a gate stopped the demand from returning to the specification phase.
func (o ChangeOutcome) Refused() bool {
	return len(o.Transition) > 0 && !o.Transition[len(o.Transition)-1].Moved
}

// AddChangeUseCase records a change request in the change control register of a demand,
// with its reason, its impact on requirements and tasks and the authority that decides it.
type AddChangeUseCase struct {
	flow      *services.DemandFlowService
	tasks     *services.TaskStateService
	evidence  *services.EvidenceService
	clock     interfaces.Clock
	changes   interfaces.ChangeRegisterRepository
	authority changeAuthority
	control   policies.ChangeControl
	factory   factories.ChangeFactory
}

// NewAddChangeUseCase creates the use case.
func NewAddChangeUseCase(flow *services.DemandFlowService, tasks *services.TaskStateService, evidence *services.EvidenceService, protocol interfaces.ProtocolRepository, governance *services.GovernanceService, clock interfaces.Clock, changes interfaces.ChangeRegisterRepository) *AddChangeUseCase {
	return &AddChangeUseCase{flow: flow, tasks: tasks, evidence: evidence, clock: clock, changes: changes, authority: changeAuthority{protocol: protocol, governance: governance}}
}

// Execute records the change request as proposed.
func (u *AddChangeUseCase) Execute(ctx context.Context, input AddChangeInput) (ChangeOutcome, error) {
	demand, err := u.check(ctx, input)
	if err != nil {
		return ChangeOutcome{}, err
	}
	proposal, err := u.redact(ctx, input)
	if err != nil {
		return ChangeOutcome{}, err
	}
	register, change, err := u.propose(ctx, demand, proposal)
	if err != nil {
		return ChangeOutcome{}, err
	}
	location, err := u.changes.Save(ctx, register)
	return ChangeOutcome{Demand: demand, Change: change, Path: location}, err
}

func (u *AddChangeUseCase) check(ctx context.Context, input AddChangeInput) (string, error) {
	id, err := u.flow.Active(ctx, input.Demand)
	if err != nil {
		return "", err
	}
	if !u.control.Known(input.Type) {
		return "", domainerrors.New(domainerrors.ArgumentInvalid, changeTypesHint+strings.Join(u.control.Types(), " "))
	}
	if strings.TrimSpace(input.Description) == "" || strings.TrimSpace(input.Reason) == "" {
		return "", domainerrors.New(domainerrors.ArgumentInvalid, changeNeedsDescription)
	}
	graph, _, err := u.tasks.Snapshot(ctx, id)
	if err != nil {
		return "", err
	}
	for _, task := range input.Tasks {
		if _, planned := graph.Task(task); !planned {
			return "", domainerrors.New(domainerrors.TaskNotFound, task)
		}
	}
	return id, nil
}

func (u *AddChangeUseCase) redact(ctx context.Context, input AddChangeInput) (entities.ChangeProposal, error) {
	firewall, err := u.evidence.Firewall(ctx)
	if err != nil {
		return entities.ChangeProposal{}, err
	}
	return entities.ChangeProposal{Type: input.Type, Description: firewall.Redact(input.Description), Reason: firewall.Redact(input.Reason), Impact: firewall.Redact(input.Impact), Requirements: input.Requirements, Tasks: input.Tasks}, nil
}

func (u *AddChangeUseCase) propose(ctx context.Context, demand string, proposal entities.ChangeProposal) (entities.ChangeRegister, entities.ChangeRecord, error) {
	approver, parameters, err := u.authority.approver(ctx, demand)
	if err != nil {
		return entities.ChangeRegister{}, entities.ChangeRecord{}, err
	}
	register, err := u.changes.Register(ctx, demand)
	if err != nil {
		return entities.ChangeRegister{}, entities.ChangeRecord{}, err
	}
	change := u.factory.Propose(register, proposal, u.control.RequiredAuthority(proposal.Type, approver, parameters), u.clock.Now().Format(services.TimeFormat))
	register.Changes = append(register.Changes, change)
	return register, change, nil
}

// ListChangesInput selects the demand and, optionally, one status.
type ListChangesInput struct {
	Demand string
	Status string
}

// ListChangesUseCase reads the change control register of a demand.
type ListChangesUseCase struct {
	flow    *services.DemandFlowService
	changes interfaces.ChangeRegisterRepository
}

// NewListChangesUseCase creates the use case.
func NewListChangesUseCase(flow *services.DemandFlowService, changes interfaces.ChangeRegisterRepository) *ListChangesUseCase {
	return &ListChangesUseCase{flow: flow, changes: changes}
}

// Execute returns the change requests, all of them or the ones in one status.
func (u *ListChangesUseCase) Execute(ctx context.Context, input ListChangesInput) (entities.ChangeRegister, error) {
	id, err := u.flow.Active(ctx, input.Demand)
	if err != nil {
		return entities.ChangeRegister{}, err
	}
	register, err := u.changes.Register(ctx, id)
	if err != nil {
		return entities.ChangeRegister{}, err
	}
	return u.filter(register, input), nil
}

func (u *ListChangesUseCase) filter(register entities.ChangeRegister, input ListChangesInput) entities.ChangeRegister {
	selected := []entities.ChangeRecord{}
	for _, change := range register.Changes {
		if input.Status == "" || change.Status == input.Status {
			selected = append(selected, change)
		}
	}
	register.Changes = selected
	return register
}

// ResolveChangeInput decides a change request.
type ResolveChangeInput struct {
	Demand     string
	Change     string
	Status     string
	Authority  string
	Resolution string
}

// changeDecision is a change request located in its register with what approving it implies.
type changeDecision struct {
	demand   string
	state    string
	register entities.ChangeRegister
	change   entities.ChangeRecord
	reopens  bool
}

// ResolveChangeUseCase approves, rejects or marks as applied a change request. The decision
// needs the authority the change names. Approving a change of the contract sends an approved
// master specification back to be written and approved again.
type ResolveChangeUseCase struct {
	flow           *services.DemandFlowService
	project        interfaces.ProjectRepository
	evidence       *services.EvidenceService
	transitions    *services.TransitionService
	revisions      interfaces.RevisionProvider
	changes        interfaces.ChangeRegisterRepository
	specifications interfaces.SpecificationRepository
	authority      changeAuthority
	control        policies.ChangeControl
}

// NewResolveChangeUseCase creates the use case.
func NewResolveChangeUseCase(flow *services.DemandFlowService, project interfaces.ProjectRepository, evidence *services.EvidenceService, transitions *services.TransitionService, protocol interfaces.ProtocolRepository, governance *services.GovernanceService, revisions interfaces.RevisionProvider, changes interfaces.ChangeRegisterRepository, specifications interfaces.SpecificationRepository) *ResolveChangeUseCase {
	return &ResolveChangeUseCase{flow: flow, project: project, evidence: evidence, transitions: transitions, revisions: revisions, changes: changes, specifications: specifications, authority: changeAuthority{protocol: protocol, governance: governance}}
}

// Execute decides the change request.
func (u *ResolveChangeUseCase) Execute(ctx context.Context, input ResolveChangeInput) (ChangeOutcome, error) {
	decision, err := u.locate(ctx, input)
	if err != nil {
		return ChangeOutcome{}, err
	}
	decision, err = u.resolve(ctx, decision, input)
	if err != nil {
		return ChangeOutcome{}, err
	}
	outcome, err := u.record(ctx, decision, input)
	if err != nil {
		return ChangeOutcome{}, err
	}
	return u.reopen(ctx, decision, outcome)
}

func (u *ResolveChangeUseCase) locate(ctx context.Context, input ResolveChangeInput) (changeDecision, error) {
	id, err := u.flow.Active(ctx, input.Demand)
	if err != nil {
		return changeDecision{}, err
	}
	position, err := u.flow.Position(ctx, id)
	if err != nil {
		return changeDecision{}, err
	}
	register, err := u.changes.Register(ctx, id)
	if err != nil {
		return changeDecision{}, err
	}
	change, recorded := register.Change(input.Change)
	if !recorded {
		return changeDecision{}, domainerrors.New(domainerrors.ChangeNotFound, input.Change)
	}
	return changeDecision{demand: id, state: position.State, register: register, change: change}, nil
}

func (u *ResolveChangeUseCase) resolve(ctx context.Context, decision changeDecision, input ResolveChangeInput) (changeDecision, error) {
	firewall, err := u.evidence.Firewall(ctx)
	if err != nil {
		return changeDecision{}, err
	}
	resolved, err := u.control.Resolve(decision.change, input.Status, input.Authority, firewall.Redact(input.Resolution))
	if err != nil {
		return changeDecision{}, err
	}
	_, parameters, err := u.authority.approver(ctx, decision.demand)
	if err != nil {
		return changeDecision{}, err
	}
	outline, specified, err := u.project.Specification(ctx, decision.demand)
	if err != nil {
		return changeDecision{}, err
	}
	decision.change, decision.register = resolved, decision.register.Replace(resolved)
	decision.reopens = resolved.Status == policies.ChangeApproved && specified && outline.Status == approvedStatus && u.control.ReopensSpecification(resolved, parameters)
	return decision, nil
}

// record writes the register and, for an approval or a rejection, the attestation of who decided.
func (u *ResolveChangeUseCase) record(ctx context.Context, decision changeDecision, input ResolveChangeInput) (ChangeOutcome, error) {
	location, err := u.changes.Save(ctx, decision.register)
	if err != nil {
		return ChangeOutcome{}, err
	}
	outcome := ChangeOutcome{Demand: decision.demand, Change: decision.change, Path: location}
	if decision.change.Status == policies.ChangeApplied {
		return outcome, nil
	}
	revision, err := u.revisions.Current(ctx)
	if err != nil {
		return ChangeOutcome{}, err
	}
	attestation, err := u.evidence.Attest(ctx, entities.ScopeContext{DemandID: decision.demand}, attestationPrefix+decision.change.Status, input.Authority, entities.OutcomePassed, decision.change.ID+" "+decision.change.Status+". "+decision.change.Resolution, revision)
	outcome.Evidence = attestation.ID
	return outcome, err
}

// reopen returns the demand to the specification phase through the demand state machine
// when it already left it, and marks the master specification as a draft again.
func (u *ResolveChangeUseCase) reopen(ctx context.Context, decision changeDecision, outcome ChangeOutcome) (ChangeOutcome, error) {
	if !decision.reopens {
		return outcome, nil
	}
	left := map[string]bool{services.DemandExecution: true, verificationState: true}
	if left[decision.state] {
		moved, err := u.transitions.Move(ctx, services.TransitionRequest{Entity: services.EntityDemand, ID: decision.demand, Target: specificationState, Transition: reopenTransition, Scope: entities.ScopeContext{DemandID: decision.demand}, Actor: services.ActorAgent})
		if err != nil {
			return ChangeOutcome{}, err
		}
		outcome.Transition = []services.TransitionOutcome{moved}
	}
	if outcome.Refused() {
		return outcome, nil
	}
	outcome.Reopened = true
	return outcome, u.specifications.ReopenMaster(ctx, decision.demand)
}
