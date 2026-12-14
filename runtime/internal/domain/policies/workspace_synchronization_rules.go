package policies

import (
	"fmt"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	SynchronizationFastForwardOnly = "fast-forward-only"
	SynchronizationManual          = "manual"

	BranchUpdateMerge  = "merge"
	BranchUpdateRebase = "rebase"
	BranchUpdateManual = "manual"
)

// WorkspaceSynchronizationRules decides how a local branch follows its remote branch and its base.
// No decision ever rewrites or discards a commit.
type WorkspaceSynchronizationRules struct{}

// Follow decides what happens to a branch compared with the remote branch it follows.
// The action fast-forwarded means the branch may be moved; every other action leaves it alone.
func (WorkspaceSynchronizationRules) Follow(tracking entities.BranchTracking, dirty bool, strategy string) entities.BranchSynchronization {
	result := entities.BranchSynchronization{Branch: tracking.Name, Action: entities.SynchronizationSkipped}
	if tracking.Upstream == "" {
		result.Detail = "it follows no remote branch"
		return result
	}
	if tracking.UpstreamGone {
		result.Action, result.Detail = entities.SynchronizationPreserved, "its remote branch "+tracking.Upstream+" is gone"
		return result
	}
	if tracking.Ahead == 0 && tracking.Behind == 0 {
		result.Action, result.Detail = entities.SynchronizationCurrent, "equal to "+tracking.Upstream
		return result
	}
	if tracking.Ahead > 0 && tracking.Behind > 0 {
		result.Action = entities.SynchronizationPreserved
		result.Detail = fmt.Sprintf("diverged from %s: %d ahead and %d behind", tracking.Upstream, tracking.Ahead, tracking.Behind)
		return result
	}
	if tracking.Ahead > 0 {
		result.Action = entities.SynchronizationPreserved
		result.Detail = fmt.Sprintf("%d local commits are not on %s", tracking.Ahead, tracking.Upstream)
		return result
	}
	if strategy == SynchronizationManual {
		result.Action = entities.SynchronizationBehind
		result.Detail = fmt.Sprintf("%d commits behind %s; governance leaves the update to the owner", tracking.Behind, tracking.Upstream)
		return result
	}
	if dirty {
		result.Detail = fmt.Sprintf("%d commits behind %s and its working tree has uncommitted changes", tracking.Behind, tracking.Upstream)
		return result
	}
	result.Action = entities.SynchronizationFastForwarded
	result.Detail = fmt.Sprintf("%d commits from %s", tracking.Behind, tracking.Upstream)
	return result
}

// UpdateMethod decides how the branch of a demand takes in its base: merge, rebase or manual.
// Commits that were already published are never rebased unless governance allows a force push.
func (WorkspaceSynchronizationRules) UpdateMethod(strategy string, publishedCommits int, forcePushAllowed bool) string {
	if strategy != BranchUpdateRebase {
		return strategy
	}
	if publishedCommits > 0 && !forcePushAllowed {
		return BranchUpdateMerge
	}
	return BranchUpdateRebase
}
