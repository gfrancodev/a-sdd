package policies_test

import (
	"testing"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

func TestChangeControlNamesTheAuthorityOfEachType(t *testing.T) {
	cases := []struct {
		name       string
		changeType string
		approver   string
		parameters map[string]string
		wanted     string
	}{
		{name: "a plan change is decided by the agent", changeType: policies.ChangePlan, approver: "user", wanted: "agent"},
		{name: "a correction is decided by the agent", changeType: policies.ChangeSpecificationCorrection, approver: "user", wanted: "agent"},
		{name: "a scope change goes to the owner who approves the specification", changeType: policies.ChangeScope, approver: "user", wanted: "user"},
		{name: "a decision change goes to the owner who approves the specification", changeType: policies.ChangeDecision, approver: "user", wanted: "user"},
		{name: "a risk change goes to the owner who approves the specification", changeType: policies.ChangeRisk, approver: "user", wanted: "user"},
		{name: "a scope change stays with the agent when the agent approves the specification", changeType: policies.ChangeScope, approver: "agent", wanted: "agent"},
		{name: "the policy can reserve a plan change to the owner", changeType: policies.ChangePlan, approver: "agent", parameters: map[string]string{"authority.plan-change": "user"}, wanted: "user"},
		{name: "the policy can point a type at the approver", changeType: policies.ChangePlan, approver: "user", parameters: map[string]string{"authority.plan-change": "approver"}, wanted: "user"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if authority := (policies.ChangeControl{}).RequiredAuthority(testCase.changeType, testCase.approver, testCase.parameters); authority != testCase.wanted {
				t.Fatalf("expected %s, got %s", testCase.wanted, authority)
			}
		})
	}
}

func TestChangeControlResolvesWithTheRightAuthority(t *testing.T) {
	cases := []struct {
		name      string
		change    entities.ChangeRecord
		status    string
		authority string
		refusal   domainerrors.Identifier
	}{
		{name: "the agent approves a change it decides", change: entities.ChangeRecord{ID: "CHG-001", Status: policies.ChangeProposed, Authority: "agent"}, status: policies.ChangeApproved, authority: "agent"},
		{name: "the owner approves a change the agent decides", change: entities.ChangeRecord{ID: "CHG-001", Status: policies.ChangeProposed, Authority: "agent"}, status: policies.ChangeApproved, authority: "user"},
		{name: "the agent cannot approve a change of the owner", change: entities.ChangeRecord{ID: "CHG-001", Status: policies.ChangeProposed, Authority: "user"}, status: policies.ChangeApproved, authority: "agent", refusal: domainerrors.AuthorityRequired},
		{name: "the runtime cannot approve a change of the agent", change: entities.ChangeRecord{ID: "CHG-001", Status: policies.ChangeProposed, Authority: "agent"}, status: policies.ChangeApproved, authority: "runtime", refusal: domainerrors.AuthorityRequired},
		{name: "an unknown authority approves nothing", change: entities.ChangeRecord{ID: "CHG-001", Status: policies.ChangeProposed, Authority: "agent"}, status: policies.ChangeApproved, authority: "somebody", refusal: domainerrors.AuthorityRequired},
		{name: "the agent cannot reject a change of the owner", change: entities.ChangeRecord{ID: "CHG-001", Status: policies.ChangeProposed, Authority: "user"}, status: policies.ChangeRejected, authority: "agent", refusal: domainerrors.AuthorityRequired},
		{name: "the owner rejects a change", change: entities.ChangeRecord{ID: "CHG-001", Status: policies.ChangeProposed, Authority: "user"}, status: policies.ChangeRejected, authority: "user"},
		{name: "an approved change cannot be approved again", change: entities.ChangeRecord{ID: "CHG-001", Status: policies.ChangeApproved, Authority: "agent"}, status: policies.ChangeApproved, authority: "user", refusal: domainerrors.ChangeStateInvalid},
		{name: "a rejected change cannot be approved", change: entities.ChangeRecord{ID: "CHG-001", Status: policies.ChangeRejected, Authority: "agent"}, status: policies.ChangeApproved, authority: "user", refusal: domainerrors.ChangeStateInvalid},
		{name: "a proposed change cannot be applied", change: entities.ChangeRecord{ID: "CHG-001", Status: policies.ChangeProposed, Authority: "agent"}, status: policies.ChangeApplied, authority: "user", refusal: domainerrors.ChangeStateInvalid},
		{name: "the agent applies a change the owner approved", change: entities.ChangeRecord{ID: "CHG-001", Status: policies.ChangeApproved, Authority: "user"}, status: policies.ChangeApplied, authority: "agent"},
		{name: "a change cannot go back to proposed", change: entities.ChangeRecord{ID: "CHG-001", Status: policies.ChangeApproved, Authority: "agent"}, status: policies.ChangeProposed, authority: "user", refusal: domainerrors.ArgumentInvalid},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			resolved, err := policies.ChangeControl{}.Resolve(testCase.change, testCase.status, testCase.authority, " decided ")
			if testCase.refusal != "" {
				if !domainerrors.Is(err, testCase.refusal) {
					t.Fatalf("expected %s, got %v", testCase.refusal, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected refusal: %v", err)
			}
			if resolved.Status != testCase.status || resolved.Resolution != "decided" {
				t.Fatalf("expected status %s with the resolution, got %+v", testCase.status, resolved)
			}
		})
	}
}

func TestChangeControlKeepsTheResolutionWhenApplied(t *testing.T) {
	approved := entities.ChangeRecord{ID: "CHG-001", Status: policies.ChangeApproved, Authority: "user", Resolution: "approved by the owner"}
	applied, err := policies.ChangeControl{}.Resolve(approved, policies.ChangeApplied, "agent", "")
	if err != nil {
		t.Fatalf("unexpected refusal: %v", err)
	}
	if applied.Resolution != "approved by the owner" {
		t.Fatalf("expected the resolution of the approval to stay, got %q", applied.Resolution)
	}
}

func TestChangeControlKnowsWhatReopensTheSpecification(t *testing.T) {
	control := policies.ChangeControl{}
	cases := []struct {
		name       string
		changeType string
		wanted     bool
	}{
		{name: "a plan change keeps the contract", changeType: policies.ChangePlan, wanted: false},
		{name: "a correction keeps the contract", changeType: policies.ChangeSpecificationCorrection, wanted: false},
		{name: "a scope change reopens it", changeType: policies.ChangeScope, wanted: true},
		{name: "a decision change reopens it", changeType: policies.ChangeDecision, wanted: true},
		{name: "a risk change reopens it", changeType: policies.ChangeRisk, wanted: true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			change := entities.ChangeRecord{ID: "CHG-001", Type: testCase.changeType, Status: policies.ChangeApproved}
			if control.ReopensSpecification(change, nil) != testCase.wanted {
				t.Fatalf("expected ReopensSpecification to be %t", testCase.wanted)
			}
		})
	}
	reserved := map[string]string{"authority.plan-change": "user"}
	if !control.ReopensSpecification(entities.ChangeRecord{Type: policies.ChangePlan}, reserved) {
		t.Fatalf("expected a plan change the policy reserves to the owner to reopen the specification")
	}
	if !control.Known(policies.ChangeScope) || control.Known("anything-else") {
		t.Fatalf("expected only the declared change types to be known")
	}
	if len(control.Types()) != 5 {
		t.Fatalf("expected five change types, got %v", control.Types())
	}
}
