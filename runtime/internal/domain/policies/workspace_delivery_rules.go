package policies

import (
	"fmt"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	DeliveryNotStarted       = "not-started"
	DeliveryImplemented      = "implemented"
	DeliveryVerified         = "verified"
	DeliveryReadyForReview   = "ready-for-review"
	DeliveryAwaitingChecks   = "awaiting-checks"
	DeliveryAwaitingApproval = "awaiting-approval"
	DeliveryMergeReady       = "merge-ready"
	DeliveryMerged           = "merged"
	DeliveryDeployed         = "deployed"
	DeliveryCompleted        = "completed"
	DeliveryRejected         = "rejected"
)

// workspaceDeliveryRank orders the delivery states along the way to completion.
var workspaceDeliveryRank = map[string]int{
	DeliveryNotStarted: 0, DeliveryImplemented: 1, DeliveryVerified: 2, DeliveryReadyForReview: 3, DeliveryAwaitingChecks: 4,
	DeliveryAwaitingApproval: 5, DeliveryMergeReady: 6, DeliveryMerged: 7, DeliveryDeployed: 8, DeliveryCompleted: 9,
}

// WorkspaceDeliveryRules decides the next state of a delivery from what the repository and
// the provider show. It never skips a state and never moves on a fact that was not observed.
type WorkspaceDeliveryRules struct{}

// Reached reports whether a delivery state satisfies the target of governance.
func (WorkspaceDeliveryRules) Reached(state string, target string) bool {
	reached, known := workspaceDeliveryRank[state]
	wanted, valid := workspaceDeliveryRank[target]
	return known && valid && reached >= wanted
}

// Next returns the state the delivery may move to now, or the reason it waits.
func (r WorkspaceDeliveryRules) Next(state string, observation entities.DeliveryObservation, requirements entities.DeliveryRequirements) entities.DeliveryStep {
	if r.Reached(state, requirements.Target) {
		return entities.DeliveryStep{Reason: "the delivery target " + requirements.Target + " is reached"}
	}
	steps := map[string]func(entities.DeliveryObservation, entities.DeliveryRequirements) entities.DeliveryStep{
		DeliveryVerified:         r.fromVerified,
		DeliveryReadyForReview:   r.fromReadyForReview,
		DeliveryAwaitingChecks:   r.fromAwaitingChecks,
		DeliveryAwaitingApproval: r.fromAwaitingApproval,
		DeliveryMergeReady:       r.fromMergeReady,
		DeliveryMerged:           r.fromMerged,
	}
	step, walkable := steps[state]
	if !walkable {
		return entities.DeliveryStep{Reason: "the delivery is " + state + "; the demand reaches verified through asdd demand advance"}
	}
	return step(observation, requirements)
}

func (r WorkspaceDeliveryRules) fromVerified(observation entities.DeliveryObservation, requirements entities.DeliveryRequirements) entities.DeliveryStep {
	if !observation.Committed {
		return entities.DeliveryStep{Reason: "the working tree has uncommitted changes; commit them before the delivery"}
	}
	if !observation.Pushed {
		return entities.DeliveryStep{Reason: observation.PushProblem}
	}
	if !requirements.PullRequestRequired {
		return entities.DeliveryStep{Target: DeliveryReadyForReview}
	}
	if waiting := r.changeRequestMissing(observation); waiting != "" {
		return entities.DeliveryStep{Reason: waiting}
	}
	return entities.DeliveryStep{Target: DeliveryReadyForReview}
}

func (r WorkspaceDeliveryRules) fromReadyForReview(observation entities.DeliveryObservation, requirements entities.DeliveryRequirements) entities.DeliveryStep {
	if !requirements.PullRequestRequired {
		return entities.DeliveryStep{Target: DeliveryAwaitingChecks}
	}
	if waiting := r.changeRequestMissing(observation); waiting != "" {
		return entities.DeliveryStep{Reason: waiting}
	}
	return entities.DeliveryStep{Target: DeliveryAwaitingChecks}
}

func (r WorkspaceDeliveryRules) fromAwaitingChecks(observation entities.DeliveryObservation, requirements entities.DeliveryRequirements) entities.DeliveryStep {
	if waiting := r.checksWaiting(observation, requirements); waiting != "" {
		return entities.DeliveryStep{Reason: waiting}
	}
	if r.approved(observation, requirements) {
		return entities.DeliveryStep{Target: DeliveryMergeReady}
	}
	return entities.DeliveryStep{Target: DeliveryAwaitingApproval, Event: "pr.approval.pending"}
}

func (r WorkspaceDeliveryRules) fromAwaitingApproval(observation entities.DeliveryObservation, requirements entities.DeliveryRequirements) entities.DeliveryStep {
	if waiting := r.checksWaiting(observation, requirements); waiting != "" {
		return entities.DeliveryStep{Reason: waiting}
	}
	if !r.approved(observation, requirements) {
		return entities.DeliveryStep{Reason: fmt.Sprintf("the pull request has %d of %d required approvals", observation.ChangeRequest.Approvals, requirements.RequiredApprovals)}
	}
	return entities.DeliveryStep{Target: DeliveryMergeReady}
}

func (r WorkspaceDeliveryRules) fromMergeReady(observation entities.DeliveryObservation, requirements entities.DeliveryRequirements) entities.DeliveryStep {
	if r.merged(observation, requirements) {
		return entities.DeliveryStep{Target: DeliveryMerged}
	}
	return entities.DeliveryStep{Reason: "the change is not merged into " + observation.BaseBranch + " yet; the merge follows the hook pr.before-merge and the merge policy"}
}

func (WorkspaceDeliveryRules) fromMerged(entities.DeliveryObservation, entities.DeliveryRequirements) entities.DeliveryStep {
	return entities.DeliveryStep{Reason: "the deployment is not observed by the workspace; the release flow moves the delivery to deployed"}
}

func (WorkspaceDeliveryRules) changeRequestMissing(observation entities.DeliveryObservation) string {
	request := observation.ChangeRequest
	if !request.Observable {
		return "the pull request cannot be observed: " + request.Problem
	}
	if !request.Found {
		return "no pull request exists for the branch " + observation.Branch + "; open it after asdd hook run pr.before-create"
	}
	if request.State == entities.ChangeRequestClosed {
		return "the pull request " + request.Number + " was closed without a merge"
	}
	return ""
}

func (r WorkspaceDeliveryRules) checksWaiting(observation entities.DeliveryObservation, requirements entities.DeliveryRequirements) string {
	if !requirements.PullRequestRequired {
		return ""
	}
	if waiting := r.changeRequestMissing(observation); waiting != "" {
		return waiting
	}
	request := observation.ChangeRequest
	if request.State == entities.ChangeRequestMerged || request.Checks == entities.RemoteChecksPassed || request.Checks == entities.RemoteChecksNone {
		return ""
	}
	return "the remote checks are " + request.Checks + ": " + request.ChecksDetail
}

func (WorkspaceDeliveryRules) approved(observation entities.DeliveryObservation, requirements entities.DeliveryRequirements) bool {
	if !requirements.PullRequestRequired || requirements.RequiredApprovals == 0 {
		return true
	}
	request := observation.ChangeRequest
	if request.State == entities.ChangeRequestMerged {
		return true
	}
	return request.Review != entities.ReviewChangesRequested && request.Approvals >= requirements.RequiredApprovals
}

func (WorkspaceDeliveryRules) merged(observation entities.DeliveryObservation, requirements entities.DeliveryRequirements) bool {
	if requirements.PullRequestRequired {
		return observation.ChangeRequest.Observable && observation.ChangeRequest.State == entities.ChangeRequestMerged
	}
	return observation.Integrated
}
