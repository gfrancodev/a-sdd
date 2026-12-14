package workspace

import (
	"context"
	"fmt"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/interfaces"
)

const mergedText = "the pull request is merged"

// DeliveryObserver looks at the repository and at the provider and says how far the change
// of a demand has travelled: committed, pushed, proposed, checked, reviewed, merged. A fact
// that cannot be observed is reported as missing, never assumed.
type DeliveryObserver struct {
	reader   interfaces.WorkingCopyReader
	provider interfaces.ChangeRequestProvider
	locator  *Locator
}

// NewDeliveryObserver creates the collaborator.
func NewDeliveryObserver(reader interfaces.WorkingCopyReader, provider interfaces.ChangeRequestProvider, locator *Locator) *DeliveryObserver {
	return &DeliveryObserver{reader: reader, provider: provider, locator: locator}
}

// Requirements returns what governance asks of a delivery.
func (o *DeliveryObserver) Requirements(governance entities.EffectiveGovernance) entities.DeliveryRequirements {
	rules := settings{governance}
	return entities.DeliveryRequirements{
		Target: rules.text(PolicyDeliveryTarget, ""), PullRequestRequired: rules.enabled(PolicyPullRequestRequired),
		RequiredApprovals: rules.number(PolicyRequiredApprovals, defaultRequiredApprovals),
	}
}

// Observe reads the working tree and the remote. The provider is asked only when governance
// delivers through pull requests.
func (o *DeliveryObserver) Observe(ctx context.Context, demandID string, governance entities.EffectiveGovernance) (entities.DeliveryObservation, error) {
	demand, _ := o.locator.Demand(ctx, demandID)
	directory := o.locator.Directory(demand)
	status, err := o.reader.Status(ctx, directory)
	if err != nil {
		return entities.DeliveryObservation{}, err
	}
	observation := entities.DeliveryObservation{Branch: status.Branch, Head: status.Head, Committed: !status.Dirty(), BaseBranch: o.locator.BaseBranch(demand, governance)}
	observation.Protected = o.locator.Protected(status.Branch, governance)
	observation.ChangeRequest = entities.ChangeRequest{Problem: "governance does not deliver through pull requests"}
	if status.Detached || status.Head == "" {
		observation.PushProblem = "the working tree is not on a branch with a commit"
		return observation, nil
	}
	remote, address, configured := o.reader.Remote(ctx)
	if !configured {
		observation.PushProblem = "the repository has no remote to publish the branch to"
		return observation, nil
	}
	observation.Pushed, observation.PushProblem = o.published(ctx, remote, status)
	if baseRevision, known := o.locator.BaseRevision(ctx, observation.BaseBranch); known && observation.Pushed {
		observation.Integrated, _ = o.reader.IsAncestor(ctx, status.Head, baseRevision)
	}
	rules := settings{governance}
	if rules.enabled(PolicyPullRequestRequired) {
		observation.ChangeRequest = o.provider.Status(ctx, entities.ChangeRequestQuery{Directory: directory, Branch: status.Branch, RemoteURL: address, RequiredOnly: rules.text(PolicyChecksWait, checksWaitRequired) == checksWaitRequired})
	}
	return observation, nil
}

// ChecksPassed tells whether the remote checks governance waits for passed on the head.
func (o *DeliveryObserver) ChecksPassed(observation entities.DeliveryObservation, requirements entities.DeliveryRequirements) (bool, string) {
	if !requirements.PullRequestRequired {
		return true, "governance does not deliver through pull requests, so no remote check is required"
	}
	request := observation.ChangeRequest
	if missing := o.unreadable(observation); missing != "" {
		return false, missing
	}
	if request.State == entities.ChangeRequestMerged {
		return true, mergedText
	}
	if request.HeadRevision != observation.Head {
		return false, "the pull request " + request.Number + " is at " + shortRevision(request.HeadRevision) + " and the branch at " + shortRevision(observation.Head) + ": its checks say nothing about this revision"
	}
	if request.Checks == entities.RemoteChecksPassed || request.Checks == entities.RemoteChecksNone {
		return true, request.ChecksDetail
	}
	return false, "the remote checks are " + request.Checks + ": " + request.ChecksDetail
}

// ReviewApproved tells whether the reviews governance requires approved the head.
func (o *DeliveryObserver) ReviewApproved(observation entities.DeliveryObservation, requirements entities.DeliveryRequirements) (bool, string) {
	if !requirements.PullRequestRequired || requirements.RequiredApprovals == 0 {
		return true, "governance requires no approving review"
	}
	request := observation.ChangeRequest
	if missing := o.unreadable(observation); missing != "" {
		return false, missing
	}
	if request.State == entities.ChangeRequestMerged {
		return true, mergedText
	}
	if request.Review == entities.ReviewChangesRequested {
		return false, "a reviewer requested changes on the pull request " + request.Number
	}
	if request.Approvals < requirements.RequiredApprovals {
		return false, fmt.Sprintf("the pull request %s has %d of %d required approvals", request.Number, request.Approvals, requirements.RequiredApprovals)
	}
	return true, fmt.Sprintf("%d approvals on the pull request %s", request.Approvals, request.Number)
}

func (o *DeliveryObserver) unreadable(observation entities.DeliveryObservation) string {
	request := observation.ChangeRequest
	if !request.Observable {
		return "the pull request could not be observed: " + request.Problem
	}
	if !request.Found {
		return "no pull request exists for the branch " + observation.Branch
	}
	if request.State == entities.ChangeRequestClosed {
		return "the pull request " + request.Number + " was closed without a merge"
	}
	return ""
}

// published asks the remote itself whether it has the branch at the local head.
func (o *DeliveryObserver) published(ctx context.Context, remote string, status entities.WorkingCopyStatus) (bool, string) {
	head, found, err := o.reader.RemoteBranchHead(ctx, remote, status.Branch)
	if err != nil {
		return false, "the remote " + remote + " could not be asked: " + err.Error()
	}
	if !found {
		return false, "the branch " + status.Branch + " is not on " + remote + ": push it after asdd hook run delivery.before-push"
	}
	if head != status.Head {
		return false, "the remote " + remote + " has " + status.Branch + " at " + shortRevision(head) + " and the local branch is at " + shortRevision(status.Head) + ": push the new commits"
	}
	return true, ""
}
