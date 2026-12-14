package policies

import (
	"sort"
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
)

const (
	ChangePlan                    = "plan-change"
	ChangeSpecificationCorrection = "specification-correction"
	ChangeScope                   = "scope-change"
	ChangeDecision                = "decision-change"
	ChangeRisk                    = "risk-change"

	ChangeProposed = "proposed"
	ChangeApproved = "approved"
	ChangeRejected = "rejected"
	ChangeApplied  = "applied"

	ChangeAuthorityAgent    = "agent"
	ChangeAuthorityApprover = "approver"
	ChangeAuthorityOwner    = "user"

	// ChangeAuthorityParameter prefixes the parameters of the change control policy that
	// state who decides each kind of change, such as authority.plan-change.
	ChangeAuthorityParameter = "authority."
)

// changeDeciders states who decides each kind of change. The agent decides what serves an
// approved requirement. Everything that changes the contract returns to the authority that
// approved the master specification.
var changeDeciders = map[string]string{
	ChangePlan:                    ChangeAuthorityAgent,
	ChangeSpecificationCorrection: ChangeAuthorityAgent,
	ChangeScope:                   ChangeAuthorityApprover,
	ChangeDecision:                ChangeAuthorityApprover,
	ChangeRisk:                    ChangeAuthorityApprover,
}

// changeAuthorityRanks orders the authorities. A higher authority decides what a lower one may decide.
var changeAuthorityRanks = map[string]int{"runtime": 0, "agent": 1, "maintainer": 2, "user": 3, "owner": 3, "organization": 4}

// changeMoves states the status a change request must have to reach another one.
var changeMoves = map[string]string{ChangeApproved: ChangeProposed, ChangeRejected: ChangeProposed, ChangeApplied: ChangeApproved}

// ChangeControl holds the rules of the change control policy that do not need judgment:
// who decides each kind of change and which status a change may reach.
type ChangeControl struct{}

// Types returns the kinds of change the policy names, in a stable order.
func (ChangeControl) Types() []string {
	types := []string{}
	for changeType := range changeDeciders {
		types = append(types, changeType)
	}
	sort.Strings(types)
	return types
}

// Known reports whether the policy names the kind of change.
func (ChangeControl) Known(changeType string) bool {
	_, known := changeDeciders[changeType]
	return known
}

// RequiredAuthority returns who decides a kind of change. The approver is the authority that
// approved the master specification. Parameters of the policy override the built in table.
func (c ChangeControl) RequiredAuthority(changeType string, approver string, parameters map[string]string) string {
	decider := c.decider(changeType, parameters)
	if decider == ChangeAuthorityApprover {
		return approver
	}
	return decider
}

// decider returns who the policy names for a kind of change, before the approver is resolved.
func (ChangeControl) decider(changeType string, parameters map[string]string) string {
	if declared := strings.TrimSpace(parameters[ChangeAuthorityParameter+changeType]); declared != "" {
		return declared
	}
	return changeDeciders[changeType]
}

// Authorizes reports whether the stated authority may decide what the required one decides.
func (ChangeControl) Authorizes(required string, stated string) bool {
	requiredRank, requiredKnown := changeAuthorityRanks[required]
	statedRank, statedKnown := changeAuthorityRanks[stated]
	return requiredKnown && statedKnown && statedRank >= requiredRank
}

// ReopensSpecification reports whether approving the change sends an approved master
// specification back to be written and approved again. Every change the policy does not
// leave to the agent changes the contract, whoever approves the specification.
func (c ChangeControl) ReopensSpecification(change entities.ChangeRecord, parameters map[string]string) bool {
	return c.decider(change.Type, parameters) != ChangeAuthorityAgent
}

// Resolve returns the change request in its new status. It refuses a status the change
// cannot reach from where it is and an authority below the one that decides the change.
func (c ChangeControl) Resolve(change entities.ChangeRecord, status string, authority string, resolution string) (entities.ChangeRecord, error) {
	required, reachable := changeMoves[status]
	if !reachable {
		return entities.ChangeRecord{}, domainerrors.New(domainerrors.ArgumentInvalid, "a change request becomes approved, rejected or applied, not "+status)
	}
	if change.Status != required {
		return entities.ChangeRecord{}, domainerrors.New(domainerrors.ChangeStateInvalid, change.ID+" is "+change.Status+"; only a "+required+" change becomes "+status)
	}
	if status != ChangeApplied && !c.Authorizes(change.Authority, authority) {
		return entities.ChangeRecord{}, domainerrors.New(domainerrors.AuthorityRequired, change.ID+" is decided by "+change.Authority+"; ask that authority and record the decision with --authority "+change.Authority)
	}
	change.Status = status
	if stated := strings.TrimSpace(resolution); stated != "" {
		change.Resolution = stated
	}
	return change, nil
}
